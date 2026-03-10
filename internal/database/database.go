package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a record is not found
var ErrNotFound = errors.New("record not found")

// Database wraps the DB connection and provides high-level methods
type Database struct {
	*DB
}

// NewDatabase creates a new Database wrapper
func NewDatabase(dbPath string) (*Database, error) {
	db, err := New(dbPath)
	if err != nil {
		return nil, err
	}
	return &Database{DB: db}, nil
}

// Migrate initializes the database schema
func (db *Database) Migrate() error {
	// Schema is already initialized in DB.New(), this is a no-op
	// but kept for API compatibility
	return nil
}

// UpsertSkill inserts or updates a skill
func (db *Database) UpsertSkill(skill *Skill) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	err = UpsertSkillTx(tx, skill)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// UpsertSkillTx inserts or updates a skill within an existing transaction
func UpsertSkillTx(tx *sql.Tx, skill *Skill) error {
	// Check if skill exists
	var existingID int64
	err := tx.QueryRow("SELECT id FROM skills WHERE slug = ?", skill.Slug).Scan(&existingID)
	if err == nil {
		// Update existing
		_, err = tx.Exec(`
			UPDATE skills SET
				name = ?,
				description = ?,
				category = ?,
				source = ?,
				source_url = ?,
				platform = ?,
				agent_type = ?,
				install_path = ?,
				updated_at = ?,
				status = ?
			WHERE id = ?
		`, skill.Name, skill.Description, skill.Category, skill.Source,
			skill.SourceURL, skill.Platform, skill.AgentType, skill.InstallPath, skill.UpdatedAt, skill.Status, existingID)
		return err
	} else if err != sql.ErrNoRows {
		return fmt.Errorf("failed to check existing skill: %w", err)
	}

	// Insert new
	now := time.Now()
	if skill.CreatedAt.IsZero() {
		skill.CreatedAt = now
	}
	if skill.UpdatedAt.IsZero() {
		skill.UpdatedAt = now
	}
	if skill.Status == "" {
		skill.Status = "active"
	}

	result, err := tx.Exec(`
		INSERT INTO skills (slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, skill.Slug, skill.Name, skill.Description, skill.Category, skill.Source,
		skill.SourceURL, skill.Platform, skill.AgentType, skill.InstallPath, skill.CreatedAt, skill.UpdatedAt, skill.Status)
	if err != nil {
		return fmt.Errorf("failed to insert skill: %w", err)
	}

	skill.ID, err = result.LastInsertId()
	return err
}

// GetAllSkills returns all skills
func (db *Database) GetAllSkills() ([]*Skill, error) {
	rows, err := db.Query("SELECT id, slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status FROM skills WHERE status != ? ORDER BY name", "deleted")
	if err != nil {
		return nil, fmt.Errorf("failed to query skills: %w", err)
	}
	defer rows.Close()

	var skills []*Skill
	for rows.Next() {
		skill := &Skill{}
		err := rows.Scan(&skill.ID, &skill.Slug, &skill.Name, &skill.Description,
			&skill.Category, &skill.Source, &skill.SourceURL, &skill.Platform,
			&skill.AgentType, &skill.InstallPath, &skill.CreatedAt, &skill.UpdatedAt, &skill.Status)
		if err != nil {
			return nil, fmt.Errorf("failed to scan skill: %w", err)
		}
		skills = append(skills, skill)
	}

	return skills, nil
}

// GetPaginatedSkills returns skills with pagination
func (db *Database) GetPaginatedSkills(limit, offset int) ([]*Skill, int64, error) {
	// Get total count
	var total int64
	err := db.QueryRow("SELECT COUNT(*) FROM skills WHERE status != ?", "deleted").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count skills: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status
		FROM skills
		WHERE status != ?
		ORDER BY name
		LIMIT ? OFFSET ?
	`
	rows, err := db.Query(query, "deleted", limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query paginated skills: %w", err)
	}
	defer rows.Close()

	var skills []*Skill
	for rows.Next() {
		skill := &Skill{}
		err := rows.Scan(&skill.ID, &skill.Slug, &skill.Name, &skill.Description,
			&skill.Category, &skill.Source, &skill.SourceURL, &skill.Platform,
			&skill.AgentType, &skill.InstallPath, &skill.CreatedAt, &skill.UpdatedAt, &skill.Status)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan skill: %w", err)
		}
		skills = append(skills, skill)
	}

	return skills, total, nil
}

// SearchSkills searches skills by name, description, or category
func (db *Database) SearchSkills(pattern string, limit, offset int) ([]*Skill, int64, error) {
	// Get total count for search results
	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM skills
		WHERE (
			LOWER(name) LIKE ?
			OR LOWER(description) LIKE ?
			OR LOWER(category) LIKE ?
		)
		AND status != ?
	`
	err := db.QueryRow(countQuery, pattern, pattern, pattern, "deleted").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count search results: %w", err)
	}

	// Get paginated search results
	query := `
		SELECT id, slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status
		FROM skills
		WHERE (
			LOWER(name) LIKE ?
			OR LOWER(description) LIKE ?
			OR LOWER(category) LIKE ?
		)
		AND status != ?
		ORDER BY name
		LIMIT ? OFFSET ?
	`
	rows, err := db.Query(query, pattern, pattern, pattern, "deleted", limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search skills: %w", err)
	}
	defer rows.Close()

	var skills []*Skill
	for rows.Next() {
		skill := &Skill{}
		err := rows.Scan(&skill.ID, &skill.Slug, &skill.Name, &skill.Description,
			&skill.Category, &skill.Source, &skill.SourceURL, &skill.Platform,
			&skill.AgentType, &skill.InstallPath, &skill.CreatedAt, &skill.UpdatedAt, &skill.Status)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan skill: %w", err)
		}
		skills = append(skills, skill)
	}

	return skills, total, nil
}

// GetSkillBySlug returns a skill by its slug
func (db *Database) GetSkillBySlug(slug string) (*Skill, error) {
	skill := &Skill{}
	err := db.QueryRow(`
		SELECT id, slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status
		FROM skills WHERE slug = ? AND status != ?
	`, slug, "deleted").Scan(&skill.ID, &skill.Slug, &skill.Name, &skill.Description,
		&skill.Category, &skill.Source, &skill.SourceURL, &skill.Platform,
		&skill.AgentType, &skill.InstallPath, &skill.CreatedAt, &skill.UpdatedAt, &skill.Status)

	if err != nil {
		return nil, ErrNotFound
	}

	return skill, nil
}

// GetSkillVersions returns all versions for a skill
func (db *Database) GetSkillVersions(skillID int64) ([]*SkillVersion, error) {
	rows, err := db.Query(`
		SELECT id, skill_id, version, version_type, yaml_frontmatter, skill_content, install_date, is_active, metadata
		FROM skill_versions WHERE skill_id = ? ORDER BY install_date DESC
	`, skillID)
	if err != nil {
		return nil, fmt.Errorf("failed to query skill versions: %w", err)
	}
	defer rows.Close()

	var versions []*SkillVersion
	for rows.Next() {
		ver := &SkillVersion{}
		err := rows.Scan(&ver.ID, &ver.SkillID, &ver.Version, &ver.VersionType,
			&ver.Frontmatter, &ver.Content, &ver.InstallDate, &ver.IsActive, &ver.Metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to scan skill version: %w", err)
		}
		versions = append(versions, ver)
	}

	return versions, nil
}

// RecordUsage records a skill usage event
func (db *Database) RecordUsage(record *UsageRecord) error {
	if record.Timestamp.IsZero() {
		record.Timestamp = time.Now()
	}
	if record.SessionID == "" {
		record.SessionID = uuid.New().String()
	}

	_, err := db.Exec(`
		INSERT INTO skill_usage (skill_id, version_id, session_id, agent_type, trigger_keywords, timestamp, quality_score, error_message, duration_ms, context)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, record.SkillID, record.VersionID, record.SessionID, record.AgentType,
		record.Keywords, record.Timestamp, record.QualityScore, record.ErrorMessage, record.DurationMs, record.Context)

	return err
}

// RecordUpdate records a detected skill update
func (db *Database) RecordUpdate(record *UpdateRecord) error {
	if record.DetectedAt.IsZero() {
		record.DetectedAt = time.Now()
	}
	if record.Status == "" {
		record.Status = "pending"
	}

	_, err := db.Exec(`
		INSERT INTO skill_updates (skill_id, current_version, latest_version, update_url, detected_at, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`, record.SkillID, record.CurrentVer, record.LatestVer, record.UpdateURL, record.DetectedAt, record.Status)

	return err
}

// GetPaginatedSkillsByAgentType returns skills with pagination filtered by agent type
func (db *Database) GetPaginatedSkillsByAgentType(agentType string, limit, offset int) ([]*Skill, int64, error) {
	// Get total count
	var total int64
	err := db.QueryRow("SELECT COUNT(*) FROM skills WHERE agent_type = ? AND status != ?", agentType, "deleted").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count skills by agent type: %w", err)
	}

	// Get paginated results
	query := `
		SELECT id, slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status
		FROM skills
		WHERE agent_type = ? AND status != ?
		ORDER BY name
		LIMIT ? OFFSET ?
	`
	rows, err := db.Query(query, agentType, "deleted", limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query skills by agent type: %w", err)
	}
	defer rows.Close()

	var skills []*Skill
	for rows.Next() {
		skill := &Skill{}
		err := rows.Scan(&skill.ID, &skill.Slug, &skill.Name, &skill.Description,
			&skill.Category, &skill.Source, &skill.SourceURL, &skill.Platform,
			&skill.AgentType, &skill.InstallPath, &skill.CreatedAt, &skill.UpdatedAt, &skill.Status)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan skill: %w", err)
		}
		skills = append(skills, skill)
	}

	return skills, total, nil
}

// SearchSkillsByAgentType searches skills by keyword filtered by agent type
func (db *Database) SearchSkillsByAgentType(agentType, pattern string, limit, offset int) ([]*Skill, int64, error) {
	// Get total count for search results
	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM skills
		WHERE agent_type = ? AND (
			LOWER(name) LIKE ?
			OR LOWER(description) LIKE ?
			OR LOWER(category) LIKE ?
		)
		AND status != ?
	`
	err := db.QueryRow(countQuery, agentType, pattern, pattern, pattern, "deleted").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count search results by agent type: %w", err)
	}

	// Get paginated search results
	query := `
		SELECT id, slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status
		FROM skills
		WHERE agent_type = ? AND (
			LOWER(name) LIKE ?
			OR LOWER(description) LIKE ?
			OR LOWER(category) LIKE ?
		)
		AND status != ?
		ORDER BY name
		LIMIT ? OFFSET ?
	`
	rows, err := db.Query(query, agentType, pattern, pattern, pattern, "deleted", limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to search skills by agent type: %w", err)
	}
	defer rows.Close()

	var skills []*Skill
	for rows.Next() {
		skill := &Skill{}
		err := rows.Scan(&skill.ID, &skill.Slug, &skill.Name, &skill.Description,
			&skill.Category, &skill.Source, &skill.SourceURL, &skill.Platform,
			&skill.AgentType, &skill.InstallPath, &skill.CreatedAt, &skill.UpdatedAt, &skill.Status)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan skill: %w", err)
		}
		skills = append(skills, skill)
	}

	return skills, total, nil
}

// GetStats returns statistics about skills optionally filtered by agent type
func (db *Database) GetStats(agentType string) (map[string]interface{}, error) {
	baseWhere := " WHERE status != ?"
	baseArgs := []interface{}{"deleted"}
	if agentType != "" {
		baseWhere += " AND agent_type = ?"
		baseArgs = append(baseArgs, agentType)
	}

	// 1) Total count
	var total int64
	totalQuery := "SELECT COUNT(*) FROM skills" + baseWhere
	if err := db.QueryRow(totalQuery, baseArgs...).Scan(&total); err != nil {
		return nil, fmt.Errorf("failed to query total stats: %w", err)
	}

	// 2) Status breakdown
	statusMap := make(map[string]int)
	statusQuery := "SELECT status, COUNT(*) FROM skills" + baseWhere + " GROUP BY status"
	statusRows, err := db.Query(statusQuery, baseArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query status stats: %w", err)
	}
	defer statusRows.Close()

	for statusRows.Next() {
		var status string
		var count int64
		if err := statusRows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("failed to scan status stats: %w", err)
		}
		statusMap[status] = int(count)
	}
	if err := statusRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate status stats: %w", err)
	}

	// 3) Category breakdown
	categoryMap := make(map[string]int)
	categoryQuery := "SELECT category, COUNT(*) FROM skills" + baseWhere + " AND category != '' GROUP BY category"
	categoryRows, err := db.Query(categoryQuery, baseArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query category stats: %w", err)
	}
	defer categoryRows.Close()

	for categoryRows.Next() {
		var category string
		var count int64
		if err := categoryRows.Scan(&category, &count); err != nil {
			return nil, fmt.Errorf("failed to scan category stats: %w", err)
		}
		categoryMap[category] = int(count)
	}
	if err := categoryRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate category stats: %w", err)
	}

	// 4) Agent type breakdown
	agentTypeMap := make(map[string]int)
	agentTypeQuery := "SELECT agent_type, COUNT(*) FROM skills" + baseWhere + " AND agent_type != '' GROUP BY agent_type"
	agentTypeRows, err := db.Query(agentTypeQuery, baseArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query agent_type stats: %w", err)
	}
	defer agentTypeRows.Close()

	for agentTypeRows.Next() {
		var dbAgentType string
		var count int64
		if err := agentTypeRows.Scan(&dbAgentType, &count); err != nil {
			return nil, fmt.Errorf("failed to scan agent_type stats: %w", err)
		}
		agentTypeMap[dbAgentType] = int(count)
	}
	if err := agentTypeRows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate agent_type stats: %w", err)
	}

	return map[string]interface{}{
		"total":          total,
		"active":         statusMap["active"],
		"archived":       statusMap["archived"],
		"statuses":       statusMap,
		"categories":     categoryMap,
		"agent_types":    agentTypeMap,
		"agent_type":     agentType,
		"category_count": len(categoryMap),
	}, nil
}

// UpsertSkillVersion inserts or updates a skill version
func (db *Database) UpsertSkillVersion(version *SkillVersion) error {
	// ON CONFLICT(skill_id, version, version_type) ensures uniqueness across all three fields
	// This prevents duplicate records when the same skill has different version types (e.g., "v1.0" as both "release" and "dev")
	query := `
		INSERT INTO skill_versions (skill_id, version, version_type, yaml_frontmatter, skill_content, install_date, is_active, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(skill_id, version, version_type) DO UPDATE SET
			version_type = excluded.version_type,
			yaml_frontmatter = excluded.yaml_frontmatter,
			skill_content = excluded.skill_content,
			install_date = excluded.install_date,
			is_active = excluded.is_active,
			metadata = excluded.metadata
	`
	_, err := db.Exec(query,
		version.SkillID,
		version.Version,
		version.VersionType,
		version.Frontmatter,
		version.Content,
		version.InstallDate,
		version.IsActive,
		version.Metadata,
	)
	return err
}

// AddSkillUsage records a skill usage event
func (db *Database) AddSkillUsage(usage *UsageRecord) error {
	query := `
		INSERT INTO skill_usage (skill_id, version_id, session_id, agent_type, trigger_keywords, timestamp, quality_score, error_message, duration_ms, context)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := db.Exec(query,
		usage.SkillID,
		usage.VersionID,
		usage.SessionID,
		usage.AgentType,
		usage.Keywords,
		usage.Timestamp,
		usage.QualityScore,
		usage.ErrorMessage,
		usage.DurationMs,
		usage.Context,
	)
	return err
}