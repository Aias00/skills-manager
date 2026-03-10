package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.uber.org/zap"

	"skills-manager/internal/database"
	"skills-manager/internal/utils"
)

// Scanner scans and manages skills in the skills directory
type Scanner struct {
	skillsDirs []string
	db         *database.Database
	logger     *zap.Logger
}

// ExpandPaths expands "~" prefixes and normalizes paths to absolute paths.
func ExpandPaths(paths []string) []string {
	expanded := make([]string, 0, len(paths))
	homeDir, homeErr := os.UserHomeDir()

	for _, p := range paths {
		path := p
		if homeErr == nil {
			if path == "~" {
				path = homeDir
			} else if strings.HasPrefix(path, "~/") {
				path = filepath.Join(homeDir, path[2:])
			}
		}

		if absPath, err := filepath.Abs(path); err == nil {
			path = absPath
		}

		expanded = append(expanded, path)
	}

	return expanded
}

// NewScanner creates a new skill scanner
func NewScanner(db *database.Database, skillsDirs ...string) *Scanner {
	return &Scanner{
		skillsDirs: ExpandPaths(skillsDirs),
		db:         db,
		logger:     zap.NewNop(), // Default no-op logger, can be configured later
	}
}

// NewScannerWithLogger creates a new skill scanner with a logger
func NewScannerWithLogger(logger *zap.Logger, db *database.Database, skillsDirs ...string) *Scanner {
	return &Scanner{
		skillsDirs: ExpandPaths(skillsDirs),
		db:         db,
		logger:     logger,
	}
}

// ScanAll scans all configured skills directories using a worker pool with semaphore
func (s *Scanner) ScanAll() ([]*utils.SkillDoc, error) {
	// Use worker pool with semaphore to limit concurrency
	maxConcurrent := 10
	sem := make(chan struct{}, maxConcurrent)
	var allDocs []*utils.SkillDoc
	var mu sync.Mutex
	var wg sync.WaitGroup
	errChan := make(chan error, len(s.skillsDirs))

	for _, dir := range s.skillsDirs {
		wg.Add(1)
		go func(skillDir string) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire semaphore
			defer func() { <-sem }() // Release semaphore

			docs, err := s.ScanDir(skillDir)
			if err != nil {
				// Non-blocking send to error channel
				select {
				case errChan <- fmt.Errorf("failed to scan %s: %w", skillDir, err):
				default:
					// Channel full, drop this error
				}
				return
			}

			mu.Lock()
			allDocs = append(allDocs, docs...)
			mu.Unlock()
		}(dir)
	}

	wg.Wait()
	close(errChan) // Close AFTER all goroutines done

	// Collect errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return allDocs, fmt.Errorf("scanning completed with %d errors (first: %w)", len(errors), errors[0])
	}

	return allDocs, nil
}

// ScanDir scans a single skills directory with error tolerance
func (s *Scanner) ScanDir(dirPath string) ([]*utils.SkillDoc, error) {
	var docs []*utils.SkillDoc
	var scanErrors []error

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Log error but continue traversal
			s.logger.Warn("Access error during walk",
				zap.String("path", path),
				zap.Error(err),
			)
			scanErrors = append(scanErrors, fmt.Errorf("access error at %s: %w", path, err))
			if info == nil {
				return nil // Skip if we can't get file info
			}
		}

		// Skip hidden directories and non-directories
		if info.IsDir() {
			// Skip hidden directories and common skip dirs
			base := filepath.Base(path)
			if strings.HasPrefix(base, ".") || base == "node_modules" || base == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		// Look for SKILL.md files
		if info.Name() == "SKILL.md" {
			doc, err := utils.ParseSkillFile(path)
			if err != nil {
				s.logger.Warn("Failed to parse skill file",
					zap.String("path", path),
					zap.Error(err),
				)
				return nil // Continue scanning
			}

			// Determine source directory
			skillDir := filepath.Dir(path)
			doc.InstallDir = skillDir

			docs = append(docs, doc)
		}

		return nil
	})

	// Return errors but also return any successfully scanned docs
	if err != nil || len(scanErrors) > 0 {
		// Combine errors
		allErrors := scanErrors
		if err != nil {
			allErrors = append(allErrors, err)
		}
		return docs, fmt.Errorf("scan completed with %d errors (first: %w)", len(allErrors), allErrors[0])
	}

	return docs, nil
}

// ScanSkill scans a specific skill directory
func (s *Scanner) ScanSkill(skillPath string) (*utils.SkillDoc, error) {
	doc, err := utils.ParseSkillFromDir(skillPath)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

// SyncToDB syncs scanned skills to the database using transactions
func (s *Scanner) SyncToDB(docs []*utils.SkillDoc) error {
	if docs == nil {
		return fmt.Errorf("cannot sync nil documents")
	}

	// Begin a transaction for the entire sync operation
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	successCount := 0
	failureCount := 0

	for _, doc := range docs {
		// Convert to database model
		skill := &database.Skill{
			Slug:        doc.Slug,
			Name:        doc.Metadata.Name,
			Description: doc.Metadata.Description,
			Category:    doc.Metadata.Category,
			Source:      doc.Metadata.Repo,
			InstallPath: doc.InstallDir,
			Platform:    "local",
		}

		// Get last modified time
		modTime, err := utils.GetLastModified(doc.FilePath)
		if err == nil {
			skill.UpdatedAt = modTime
		}

		// Insert or update in database using transaction
		if err := database.UpsertSkillTx(tx, skill); err != nil {
			s.logger.Warn("Failed to sync skill to database",
				zap.String("slug", doc.Slug),
				zap.Error(err),
			)
			failureCount++
			continue
		}

		successCount++
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	s.logger.Info("Skills sync completed",
		zap.Int("success", successCount),
		zap.Int("failures", failureCount),
	)

	return nil
}

// GetSkills returns all scanned skills
func (s *Scanner) GetSkills() ([]*database.Skill, error) {
	return s.db.GetAllSkills()
}

// GetSkillBySlug returns a skill by its slug
func (s *Scanner) GetSkillBySlug(slug string) (*database.Skill, error) {
	return s.db.GetSkillBySlug(slug)
}

// GetSkillNames returns a list of all skill names
func (s *Scanner) GetSkillNames() ([]string, error) {
	skills, err := s.GetSkills()
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(skills))
	for _, skill := range skills {
		names = append(names, skill.Name)
	}

	return names, nil
}