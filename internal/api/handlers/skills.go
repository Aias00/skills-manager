package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"skills-manager/internal/database"
	"skills-manager/internal/scanner"
)

// SkillsHandler handles skills API requests
type SkillsHandler struct {
	db             *database.Database
	scanner        *scanner.Scanner
	logger         *zap.Logger
	refreshMutex   sync.Mutex       // Prevent concurrent refresh operations
	refreshTask    *RefreshTask     // Current or last refresh task
	refreshCancel  context.CancelFunc // Function to cancel ongoing refresh
	refreshLimiter map[string]time.Time // Last refresh timestamp by client IP
	statusLimiter  map[string]time.Time // Last status query timestamp by client IP
}

const refreshCooldown = 5 * time.Minute
const statusCooldown = 1 * time.Second
const limiterEntryTTL = 6 * time.Hour

var (
	errNoRefreshTask = errors.New("no task found")
	errTaskNotFound  = errors.New("task not found")
)

// RefreshTask represents a refresh operation task
type RefreshTask struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"` // running, completed, failed
	Message   string    `json:"message"`
	Count     int       `json:"count"`
	Error     string    `json:"error,omitempty"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at,omitempty"`
}

// NewSkillsHandler creates a new skills handler
func NewSkillsHandler(db *database.Database, scan *scanner.Scanner, logger *zap.Logger) *SkillsHandler {
	return &SkillsHandler{
		db:             db,
		scanner:        scan,
		logger:         logger,
		refreshLimiter: make(map[string]time.Time),
		statusLimiter:  make(map[string]time.Time),
	}
}

func clientIPFromRequest(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func allowByCooldown(limiter map[string]time.Time, ip string, now time.Time, cooldown time.Duration) (bool, time.Duration) {
	last, ok := limiter[ip]
	if !ok {
		limiter[ip] = now
		return true, 0
	}
	elapsed := now.Sub(last)
	if elapsed < cooldown {
		return false, cooldown - elapsed
	}
	limiter[ip] = now
	return true, 0
}

// cleanExpiredLimiter removes expired entries from the limiter map
func cleanExpiredLimiter(limiter map[string]time.Time, now time.Time, ttl time.Duration) {
	for ip, last := range limiter {
		if now.Sub(last) > ttl {
			delete(limiter, ip)
		}
	}
}

func writeTooManyRequests(w http.ResponseWriter, msg string, retryAfter time.Duration) {
	seconds := int(retryAfter.Seconds()) + 1
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	respondJSON(w, http.StatusTooManyRequests, map[string]interface{}{
		"error":       msg,
		"retry_after": seconds,
		"code":        "RATE_LIMITED",
	})
}

// validateSlug validates the format of a slug
func validateSlug(slug string) bool {
	if len(slug) == 0 || len(slug) > 100 {
		return false
	}
	// Allow alphanumeric, hyphens, underscores
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	for _, c := range slug {
		if !strings.ContainsRune(validChars, c) {
			return false
		}
	}
	return true
}

// ListSkills returns a list of all skills with pagination
func (h *SkillsHandler) ListSkills(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	page := 1
	pageSize := 50

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if sizeStr := r.URL.Query().Get("page_size"); sizeStr != "" {
		if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 && s <= 100 {
			pageSize = s
		}
	}

	offset := (page - 1) * pageSize

	// Parse agent_type filter
	agentType := r.URL.Query().Get("agent_type")
	if agentType != "" && !database.IsValidAgentType(agentType) {
		respondError(w, http.StatusBadRequest, "Invalid agent_type")
		return
	}

	var skills []*database.Skill
	var total int64
	var err error

	// Get paginated skills (filtered by agent_type if provided)
	if agentType != "" {
		skills, total, err = h.db.GetPaginatedSkillsByAgentType(agentType, pageSize, offset)
	} else {
		skills, total, err = h.db.GetPaginatedSkills(pageSize, offset)
	}

	if err != nil {
		h.logger.Error("failed to list skills", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to list skills")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data": skills,
		"pagination": map[string]interface{}{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetSkill returns a specific skill by slug
func (h *SkillsHandler) GetSkill(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	// Validate slug
	if !validateSlug(slug) {
		respondError(w, http.StatusBadRequest, "Invalid slug format")
		return
	}

	skill, err := h.db.GetSkillBySlug(slug)
	if err != nil {
		if err == database.ErrNotFound {
			respondError(w, http.StatusNotFound, "Skill not found")
			return
		}
		h.logger.Error("failed to get skill", zap.String("slug", slug), zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to get skill")
		return
	}

	respondJSON(w, http.StatusOK, skill)
}

// GetSkillVersions returns versions for a specific skill
func (h *SkillsHandler) GetSkillVersions(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	// Validate slug
	if !validateSlug(slug) {
		respondError(w, http.StatusBadRequest, "Invalid slug format")
		return
	}

	skill, err := h.db.GetSkillBySlug(slug)
	if err != nil {
		if err == database.ErrNotFound {
			respondError(w, http.StatusNotFound, "Skill not found")
			return
		}
		h.logger.Error("failed to get skill", zap.String("slug", slug), zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to get skill")
		return
	}

	versions, err := h.db.GetSkillVersions(skill.ID)
	if err != nil {
		h.logger.Error("failed to get skill versions", zap.Int64("skill_id", skill.ID), zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to get skill versions")
		return
	}

	respondJSON(w, http.StatusOK, versions)
}

// RefreshSkills scans and updates skills in the database
func (h *SkillsHandler) RefreshSkills(w http.ResponseWriter, r *http.Request) {
	clientIP := clientIPFromRequest(r)
	now := time.Now()

	h.refreshMutex.Lock()
	cleanExpiredLimiter(h.refreshLimiter, now, limiterEntryTTL)
	allowed, retryAfter := allowByCooldown(h.refreshLimiter, clientIP, now, refreshCooldown)
	h.refreshMutex.Unlock()
	if !allowed {
		writeTooManyRequests(w, "Refresh too frequent, please retry later", retryAfter)
		return
	}

	// Check if a refresh is already in progress
	var existingTask *RefreshTask
	var task *RefreshTask
	func() {
		h.refreshMutex.Lock()
		defer h.refreshMutex.Unlock()

		if h.refreshTask != nil && h.refreshTask.Status == "running" {
			existingTask = h.refreshTask
			return
		}

		// Atomically check-and-set task in one critical section.
		task = &RefreshTask{
			ID:        uuid.New().String(),
			Status:    "running",
			Message:   "Refresh started",
			StartedAt: time.Now(),
		}
		h.refreshTask = task
		h.refreshCancel = func() {}
	}()

	if existingTask != nil {
		respondJSON(w, http.StatusAccepted, map[string]interface{}{
			"task_id":    existingTask.ID,
			"status":     "already_running",
			"started_at": existingTask.StartedAt,
		})
		return
	}

	// Return task ID immediately
	respondJSON(w, http.StatusAccepted, map[string]interface{}{
		"task_id":  task.ID,
		"status":   "started",
		"message":  "Refresh task started. Poll /tasks/{task_id} for status.",
	})

	// Run refresh in background
	go func() {
		// Note: No explicit timeout here as cancellation is handled by mutex check
		// You could add: ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		// and check ctx.Done() throughout the refresh process
		defer func() {
			if h.refreshCancel != nil {
				h.refreshCancel()
			}
		}()

		// Override the error update with mutex-protected guard for h.refreshTask
		h.refreshMutex.Lock()
		if h.refreshTask == nil || h.refreshTask.ID != task.ID {
			h.refreshMutex.Unlock()
			return
		}
		h.refreshMutex.Unlock()

		docs, err := h.scanner.ScanAll()
		if err != nil {
			h.refreshMutex.Lock()
			if h.refreshTask != nil && h.refreshTask.ID == task.ID {
				h.refreshTask.Status = "failed"
				h.refreshTask.Message = "Failed to scan skills"
				h.refreshTask.Error = err.Error()
				h.refreshTask.EndedAt = time.Now()
			}
			h.refreshMutex.Unlock()
			h.logger.Error("failed to scan skills", zap.Error(err))
			return
		}

		if err := h.scanner.SyncToDB(docs); err != nil {
			h.refreshMutex.Lock()
			if h.refreshTask != nil && h.refreshTask.ID == task.ID {
				h.refreshTask.Status = "failed"
				h.refreshTask.Message = "Failed to sync skills to database"
				h.refreshTask.Error = err.Error()
				h.refreshTask.EndedAt = time.Now()
			}
			h.refreshMutex.Unlock()
			h.logger.Error("failed to sync skills to database", zap.Error(err))
			return
		}

		// Mark as completed
		h.refreshMutex.Lock()
		if h.refreshTask != nil && h.refreshTask.ID == task.ID {
			h.refreshTask.Status = "completed"
			h.refreshTask.Message = "Skills refreshed successfully"
			h.refreshTask.Count = len(docs)
			h.refreshTask.EndedAt = time.Now()
		}
		h.refreshMutex.Unlock()
	}()
}

// GetRefreshTaskStatus returns the status of a refresh task
func (h *SkillsHandler) GetRefreshTaskStatus(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "task_id")
	clientIP := clientIPFromRequest(r)
	now := time.Now()

	h.refreshMutex.Lock()
	cleanExpiredLimiter(h.statusLimiter, now, limiterEntryTTL)
	allowed, retryAfter := allowByCooldown(h.statusLimiter, clientIP, now, statusCooldown)
	h.refreshMutex.Unlock()
	if !allowed {
		writeTooManyRequests(w, "Status query too frequent, please retry later", retryAfter)
		return
	}

	task, err := h.getRefreshTaskStatus(taskID)
	if err != nil {
		switch {
		case errors.Is(err, errNoRefreshTask):
			respondError(w, http.StatusNotFound, "No task found")
		case errors.Is(err, errTaskNotFound):
			respondError(w, http.StatusNotFound, "Task not found")
		default:
			h.logger.Error("failed to get refresh task status", zap.String("task_id", taskID), zap.Error(err))
			respondError(w, http.StatusInternalServerError, "Failed to get refresh task status")
		}
		return
	}

	respondJSON(w, http.StatusOK, task)
}

func (h *SkillsHandler) getRefreshTaskStatus(taskID string) (*RefreshTask, error) {
	h.refreshMutex.Lock()
	defer h.refreshMutex.Unlock()

	task := h.refreshTask
	if task == nil {
		return nil, errNoRefreshTask
	}
	if task.ID != taskID {
		return nil, errTaskNotFound
	}

	taskCopy := &RefreshTask{
		ID:        task.ID,
		Status:    task.Status,
		Message:   task.Message,
		Count:     task.Count,
		Error:     task.Error,
		StartedAt: task.StartedAt,
		EndedAt:   task.EndedAt,
	}
	return taskCopy, nil
}

// SearchSkills searches skills by name, description, or category using SQL
func (h *SkillsHandler) SearchSkills(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	// Validate and sanitize query
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 1000 {
		respondError(w, http.StatusBadRequest, "Query parameter 'q' is required and must be <= 1000 chars")
		return
	}

	// Parse pagination parameters
	limit := 20
	offset := 0

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Parse agent_type filter
	agentType := r.URL.Query().Get("agent_type")
	if agentType != "" && !database.IsValidAgentType(agentType) {
		respondError(w, http.StatusBadRequest, "Invalid agent_type")
		return
	}

	// Search using SQL
	searchPattern := "%" + strings.ToLower(query) + "%"
	var skills []*database.Skill
	var total int64
	var err error

	if agentType != "" {
		skills, total, err = h.db.SearchSkillsByAgentType(agentType, searchPattern, limit, offset)
	} else {
		skills, total, err = h.db.SearchSkills(searchPattern, limit, offset)
	}

	if err != nil {
		h.logger.Error("failed to search skills", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to search skills")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data": skills,
		"search": map[string]interface{}{
			"query":  query,
			"limit":  limit,
			"offset": offset,
			"total":  total,
		},
	})
}

// GetStats returns statistics about skills
func (h *SkillsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	// Parse agent_type filter
	agentType := r.URL.Query().Get("agent_type")
	if agentType != "" && !database.IsValidAgentType(agentType) {
		respondError(w, http.StatusBadRequest, "Invalid agent_type")
		return
	}

	stats, err := h.db.GetStats(agentType)
	if err != nil {
		h.logger.Error("failed to get stats", zap.Error(err))
		respondError(w, http.StatusInternalServerError, "Failed to get stats")
		return
	}

	respondJSON(w, http.StatusOK, stats)
}

// Registration registers all skill routes
func (h *SkillsHandler) Registration(r chi.Router) {
	r.Route("/skills", func(r chi.Router) {
		r.Get("/", h.ListSkills)
		r.Get("/search", h.SearchSkills)
		r.Get("/stats", h.GetStats)
		r.Post("/refresh", h.RefreshSkills)

		r.Route("/{slug}", func(r chi.Router) {
			r.Get("/", h.GetSkill)
			r.Get("/versions", h.GetSkillVersions)
		})
	})

	// Task routes
	r.Route("/tasks", func(r chi.Router) {
		r.Get("/{task_id}", h.GetRefreshTaskStatus)
	})
}

// Helper functions

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
