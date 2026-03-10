//go:build integration
// +build integration

package integration

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"skills-manager/internal/database"
)

// setupTestDB creates a temporary database file and returns a Database instance with cleanup
func setupTestDB(t *testing.T) (*database.Database, func()) {
	t.Helper()

	// Create temporary database file
	tmpDir, err := os.MkdirTemp("", "skills-manager-test-*")
	require.NoError(t, err)

	dbPath := filepath.Join(tmpDir, "test.db")

	// Create database
	db, err := database.NewDatabase(dbPath)
	require.NoError(t, err)
	require.NotNil(t, db)

	// Cleanup function
	cleanup := func() {
		db.Close()
		err := os.RemoveAll(tmpDir)
		require.NoError(t, err)
	}

	return db, cleanup
}

// createTestSkill creates a test skill with default values
func createTestSkill(t *testing.T) *database.Skill {
	t.Helper()

	now := time.Now()
	return &database.Skill{
		Slug:        "test-skill",
		Name:        "Test Skill",
		Description: "A test skill for integration testing",
		Category:    "testing",
		Source:      "clawhub",
		SourceURL:   "https://github.com/test/test-skill",
		Platform:    "generic",
		AgentType:   "generic",
		InstallPath: "/tmp/test-skill",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// TestDatabaseInit tests that database initialization works correctly
func TestDatabaseInit(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Verify database is initialized by checking it's not nil
	require.NotNil(t, db)

	// Verify we can ping the database
	err := db.Ping()
	require.NoError(t, err)

	// Check that schema tables exist
	tables := []string{
		"skills",
		"skill_versions",
		"skill_usage",
		"skill_updates",
		"tags",
		"skill_tags",
		"schema_migrations",
	}

	for _, table := range tables {
		var exists int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&exists)
		require.NoErrorf(t, err, "failed to check table %s", table)
		assert.Equalf(t, 1, exists, "table %s should exist", table)
	}
}

// TestCreateSkill tests creating a new skill
func TestCreateSkill(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	skill := createTestSkill(t)

	err := db.UpsertSkill(skill)
	require.NoError(t, err)
	assert.Greater(t, skill.ID, int64(0))

	// Verify skill was inserted
	retrieved, err := db.GetSkillBySlug(skill.Slug)
	require.NoError(t, err)
	assert.Equal(t, skill.Name, retrieved.Name)
	assert.Equal(t, skill.Description, retrieved.Description)
	assert.Equal(t, skill.Category, retrieved.Category)
	assert.Equal(t, skill.Source, retrieved.Source)
	assert.Equal(t, skill.Platform, retrieved.Platform)
}

// TestGetSkillBySlug tests retrieving a skill by its slug
func TestGetSkillBySlug(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)

	// Test successful retrieval
	retrieved, err := db.GetSkillBySlug(skill.Slug)
	require.NoError(t, err)
	assert.Equal(t, skill.ID, retrieved.ID)
	assert.Equal(t, skill.Slug, retrieved.Slug)
	assert.Equal(t, skill.Name, retrieved.Name)

	// Test retrieval of non-existent skill
	_, err = db.GetSkillBySlug("non-existent-slug")
	assert.Error(t, err)
	assert.Equal(t, database.ErrNotFound, err)
}

// TestUpdateSkill tests updating an existing skill
func TestUpdateSkill(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)

	originalID := skill.ID
	originalCreatedAt := skill.CreatedAt

	// Wait a moment to ensure timestamp difference
	time.Sleep(10 * time.Millisecond)

	// Update skill
	skill.Name = "Updated Test Skill"
	skill.Description = "Updated description"
	skill.Category = "updated-category"
	skill.UpdatedAt = time.Now()

	err = db.UpsertSkill(skill)
	require.NoError(t, err)

	// Verify ID remains the same but data is updated
	assert.Equal(t, originalID, skill.ID)

	retrieved, err := db.GetSkillBySlug(skill.Slug)
	require.NoError(t, err)
	assert.Equal(t, "Updated Test Skill", retrieved.Name)
	assert.Equal(t, "Updated description", retrieved.Description)
	assert.Equal(t, "updated-category", retrieved.Category)
	assert.Equal(t, originalCreatedAt.Unix(), retrieved.CreatedAt.Unix())
}

// TestDeleteSkill tests soft deleting a skill (by setting status to deleted)
func TestDeleteSkill(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)

	skillID := skill.ID

	// Soft delete by setting status
	_, err = db.Exec("UPDATE skills SET status = ? WHERE id = ?", "deleted", skillID)
	require.NoError(t, err)

	// Verify skill is not found by GetSkillBySlug (which excludes deleted)
	_, err = db.GetSkillBySlug(skill.Slug)
	assert.Error(t, err)
	assert.Equal(t, database.ErrNotFound, err)
}

// TestGetPaginatedSkillsWithAgentType tests paginated retrieval filtered by agent type
func TestGetPaginatedSkillsWithAgentType(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test skills with different agent types
	skills := []*database.Skill{
		{
			Slug:        "claude-skill-1",
			Name:        "Claude Skill 1",
			Description: "A Claude agent skill",
			Category:    "integrations",
			Source:      "custom",
			Platform:    "claude",
			AgentType:   "claude",
			InstallPath: "/tmp/claude-1",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "claude-skill-2",
			Name:        "Claude Skill 2",
			Description: "Another Claude agent skill",
			Category:    "integrations",
			Source:      "custom",
			Platform:    "claude",
			AgentType:   "claude",
			InstallPath: "/tmp/claude-2",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "codex-skill-1",
			Name:        "Codex Skill 1",
			Description: "A Codex agent skill",
			Category:    "coding",
			Source:      "custom",
			Platform:    "codex",
			AgentType:   "codex",
			InstallPath: "/tmp/codex-1",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "generic-skill-1",
			Name:        "Generic Skill 1",
			Description: "A generic agent skill",
			Category:    "productivity",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/generic-1",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, skill := range skills {
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}

	// Test pagination for claude agent type
	claudeSkills, total, err := db.GetPaginatedSkillsByAgentType("claude", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, claudeSkills, 2)
	for _, skill := range claudeSkills {
		assert.Equal(t, "claude", skill.AgentType)
	}

	// Test pagination with limit
	limitedSkills, _, err := db.GetPaginatedSkillsByAgentType("claude", 1, 0)
	require.NoError(t, err)
	assert.Len(t, limitedSkills, 1)

	// Test pagination with offset
	offsetSkills, _, err := db.GetPaginatedSkillsByAgentType("claude", 1, 1)
	require.NoError(t, err)
	assert.Len(t, offsetSkills, 1)

	// Test for codex agent type
	codexSkills, total, err := db.GetPaginatedSkillsByAgentType("codex", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, codexSkills, 1)
	assert.Equal(t, "codex-skill-1", codexSkills[0].Slug)

	// Test for generic agent type
	genericSkills, total, err := db.GetPaginatedSkillsByAgentType("generic", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, genericSkills, 1)
}

// TestSearchSkillsByAgentType tests searching skills filtered by agent type
func TestSearchSkillsByAgentTypeDB(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test skills
	skills := []*database.Skill{
		{
			Slug:        "claude-completion",
			Name:        "Claude Completion",
			Description: "Claude API completion handler",
			Category:    "integrations",
			Source:      "custom",
			Platform:    "claude",
			AgentType:   "claude",
			InstallPath: "/tmp/claude-completion",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "claude-vision",
			Name:        "Claude Vision",
			Description: "Image analysis with Claude",
			Category:    "images",
			Source:      "custom",
			Platform:    "claude",
			AgentType:   "claude",
			InstallPath: "/tmp/claude-vision",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "generic-completion",
			Name:        "Generic Completion",
			Description: "Generic API completion handler",
			Category:    "integrations",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/generic-completion",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, skill := range skills {
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}

	// Search for "completion" in claude agent type
	pattern := "%completion%"
	results, total, err := db.SearchSkillsByAgentType("claude", pattern, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, results, 1)
	assert.Equal(t, "claude-completion", results[0].Slug)

	// Search for "vision" in claude agent type
	pattern = "%vision%"
	results, total, err = db.SearchSkillsByAgentType("claude", pattern, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, results, 1)
	assert.Equal(t, "claude-vision", results[0].Slug)

	// Search for "Claude" in claude agent type (case insensitive)
	pattern = "%claude%"
	results, total, err = db.SearchSkillsByAgentType("claude", pattern, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, results, 2)

	// Search with no matching results
	pattern = "%nonexistent%"
	results, total, err = db.SearchSkillsByAgentType("claude", pattern, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Len(t, results, 0)

	// Search in generic agent type
	pattern = "%completion%"
	results, total, err = db.SearchSkillsByAgentType("generic", pattern, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, results, 1)
	assert.Equal(t, "generic-completion", results[0].Slug)
}

// TestSkillVersions tests skill version management (create, read, delete)
func TestSkillVersions(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create a test skill
	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)
	skillID := skill.ID

	// Helper function to insert a skill version
	insertVersion := func(t *testing.T, skillID int64, version string, isActive bool) int64 {
		t.Helper()

		result, err := db.Exec(`
			INSERT INTO skill_versions (skill_id, version, version_type, skill_content, install_date, is_active)
			VALUES (?, ?, ?, ?, ?, ?)
		`, skillID, version, "semantic", "test content", time.Now(), isActive)
		require.NoError(t, err)

		id, err := result.LastInsertId()
		require.NoError(t, err)

		return id
	}

	// Insert multiple versions
	version1ID := insertVersion(t, skillID, "1.0.0", false)
	version2ID := insertVersion(t, skillID, "1.1.0", false)
	version3ID := insertVersion(t, skillID, "2.0.0", true)

	// Test reading versions
	versions, err := db.GetSkillVersions(skillID)
	require.NoError(t, err)
	assert.Greater(t, len(versions), 0)

	// Verify we have exactly 3 versions
	assert.Len(t, versions, 3)

	// Verify IDs match
	versionIDs := make([]int64, len(versions))
	for i, v := range versions {
		versionIDs[i] = v.ID
		assert.Equal(t, skillID, v.SkillID)
	}
	assert.Contains(t, versionIDs, version1ID)
	assert.Contains(t, versionIDs, version2ID)
	assert.Contains(t, versionIDs, version3ID)

	// Verify versions are ordered by install_date DESC (newest first)
	// The latest inserted version should be first
	assert.Equal(t, "2.0.0", versions[0].Version)
	assert.True(t, versions[0].IsActive)

	// Test deleting a version
	_, err = db.Exec("DELETE FROM skill_versions WHERE id = ?", version2ID)
	require.NoError(t, err)

	// Verify version count decreased
	versions, err = db.GetSkillVersions(skillID)
	require.NoError(t, err)
	assert.Len(t, versions, 2)

	// Verify the deleted version is gone
	versionIDs = make([]int64, len(versions))
	for i, v := range versions {
		versionIDs[i] = v.ID
	}
	assert.NotContains(t, versionIDs, version2ID)
	assert.Contains(t, versionIDs, version1ID)
	assert.Contains(t, versionIDs, version3ID)
}

// TestSkillUsage tests recording and retrieving skill usage records
func TestSkillUsage(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create a test skill
	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)
	skillID := skill.ID

	// Insert a test skill version
	versionID, err := db.Exec(`
		INSERT INTO skill_versions (skill_id, version, version_type, skill_content, install_date, is_active)
		VALUES (?, ?, ?, ?, ?, ?)
	`, skillID, "1.0.0", "semantic", "test content", time.Now(), true)
	require.NoError(t, err)
	versionIDValue, _ := versionID.LastInsertId()

	// Create usage records
	usageRecords := []*database.UsageRecord{
		{
			SkillID:       skillID,
			VersionID:     versionIDValue,
			AgentType:     "claude",
			Keywords:      "web search, api",
			QualityScore:  0.95,
			DurationMs:    150,
		},
		{
			SkillID:       skillID,
			VersionID:     versionIDValue,
			AgentType:     "claude",
			Keywords:      "data extraction",
			QualityScore:  0.88,
			DurationMs:    230,
		},
		{
			SkillID:       skillID,
			VersionID:     versionIDValue,
			AgentType:     "gemini",
			Keywords:      "image analysis",
			QualityScore:  0.92,
			DurationMs:    300,
		},
	}

	for _, record := range usageRecords {
		err := db.RecordUsage(record)
		require.NoError(t, err)
		assert.NotEmpty(t, record.Timestamp)
		assert.NotEmpty(t, record.SessionID)
	}

	// Verify usage records were inserted
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM skill_usage WHERE skill_id = ?", skillID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 3, count)

	// Test querying usage records
	rows, err := db.Query(`
		SELECT id, skill_id, version_id, session_id, agent_type, trigger_keywords,
		       timestamp, quality_score, error_message, duration_ms
		FROM skill_usage
		WHERE skill_id = ?
		ORDER BY timestamp DESC
	`, skillID)
	require.NoError(t, err)
	defer rows.Close()

	var retrievedRecords []*database.UsageRecord
	for rows.Next() {
		record := &database.UsageRecord{
			Context: []byte{},
		}
		err := rows.Scan(
			&record.ID,
			&record.SkillID,
			&record.VersionID,
			&record.SessionID,
			&record.AgentType,
			&record.Keywords,
			&record.Timestamp,
			&record.QualityScore,
			&record.ErrorMessage,
			&record.DurationMs,
		)
		require.NoError(t, err)
		retrievedRecords = append(retrievedRecords, record)
	}
	require.NoError(t, rows.Err())

	assert.Len(t, retrievedRecords, 3)

	// Verify records - ordered by timestamp DESC, so last inserted is first
	// The last inserted was gemini (index 2 in usageRecords)
	assert.Equal(t, skillID, retrievedRecords[0].SkillID)
	assert.Equal(t, "gemini", retrievedRecords[0].AgentType)
	assert.Equal(t, 0.92, retrievedRecords[0].QualityScore)

	// First two were claude
	assert.Equal(t, "claude", retrievedRecords[1].AgentType)
	assert.Equal(t, 0.88, retrievedRecords[1].QualityScore)
	assert.Equal(t, "claude", retrievedRecords[2].AgentType)
	assert.Equal(t, 0.95, retrievedRecords[2].QualityScore)

	// Test usage record with error message
	errorRecord := &database.UsageRecord{
		SkillID:       skillID,
		VersionID:     versionIDValue,
		AgentType:     "codex",
		Keywords:      "error test",
		QualityScore:  0.0,
		ErrorMessage:  "API timeout",
		DurationMs:    5000,
	}
	err = db.RecordUsage(errorRecord)
	require.NoError(t, err)

	// Verify error record
	var errMsg string
	err = db.QueryRow(
		"SELECT error_message FROM skill_usage WHERE error_message = ?",
		"API timeout",
	).Scan(&errMsg)
	require.NoError(t, err)
	assert.Equal(t, "API timeout", errMsg)
}

// TestGetAllSkills tests retrieving all skills
func TestGetAllSkills(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert multiple skills
	skills := []*database.Skill{
		{
			Slug:        "skill-one",
			Name:        "Skill One",
			Description: "First skill",
			Category:    "test",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/one",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "skill-two",
			Name:        "Skill Two",
			Description: "Second skill",
			Category:    "test",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/two",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "skill-deleted",
			Name:        "Deleted Skill",
			Description: "Should not appear",
			Category:    "test",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/deleted",
			Status:      "deleted",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, skill := range skills {
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}

	// Get all skills
	allSkills, err := db.GetAllSkills()
	require.NoError(t, err)

	// Should only get active skills (deleted excluded)
	assert.Len(t, allSkills, 2)

	slugs := make([]string, len(allSkills))
	for i, skill := range allSkills {
		slugs[i] = skill.Slug
	}

	assert.Contains(t, slugs, "skill-one")
	assert.Contains(t, slugs, "skill-two")
	assert.NotContains(t, slugs, "skill-deleted")
}

// TestGetPaginatedSkills tests basic pagination without agent type filter
func TestGetPaginatedSkills(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test skills
	for i := 1; i <= 5; i++ {
		skill := &database.Skill{
			Slug:        "skill-" + string(rune('0'+i)),
			Name:        "Skill " + string(rune('0'+i)),
			Description: "Description for skill " + string(rune('0'+i)),
			Category:    "test",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/" + string(rune('0'+i)),
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}

	// Test first page
	page1, total, err := db.GetPaginatedSkills(2, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, page1, 2)

	// Test second page
	page2, total, err := db.GetPaginatedSkills(2, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, page2, 2)

	// Test third page (partial)
	page3, total, err := db.GetPaginatedSkills(2, 4)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, page3, 1)

	// Test beyond data
	page4, total, err := db.GetPaginatedSkills(2, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, page4, 0)
}

// TestSearchSkills tests searching without agent type filter
func TestSearchSkillsDB(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test skills
	skills := []*database.Skill{
		{
			Slug:        "web-scraping",
			Name:        "Web Scraping",
			Description: "Scrape websites for data",
			Category:    "data",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/scraping",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "web-search",
			Name:        "Web Search",
			Description: "Search the web",
			Category:    "search",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/search",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "image-processing",
			Name:        "Image Processing",
			Description: "Process images",
			Category:    "images",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/images",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, skill := range skills {
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}

	// Search for "web"
	results, total, err := db.SearchSkills("%web%", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, results, 2)

	slugs := make([]string, len(results))
	for i, r := range results {
		slugs[i] = r.Slug
	}
	assert.Contains(t, slugs, "web-scraping")
	assert.Contains(t, slugs, "web-search")

	// Search for "image"
	results, total, err = db.SearchSkills("%image%", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, results, 1)

	// Search for "Process" (case insensitive, in description)
	results, total, err = db.SearchSkills("%process%", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, results, 1)

	// Search with no results
	results, total, err = db.SearchSkills("%nonexistent%", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(0), total)
	assert.Len(t, results, 0)
}

// TestDatabaseConnection tests database connection handling
func TestDatabaseConnection(t *testing.T) {
	db, cleanup := setupTestDB(t)

	// Test multiple operations in succession
	for i := 0; i < 10; i++ {
		skill := &database.Skill{
			Slug:        "conn-test-" + string(rune('0'+i)),
			Name:        "Connection Test " + string(rune('0'+i)),
			Description: "Test connection persistence",
			Category:    "test",
			Source:      "test",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/conn-test",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		err := db.UpsertSkill(skill)
		require.NoError(t, err)

		retrieved, err := db.GetSkillBySlug(skill.Slug)
		require.NoError(t, err)
		assert.Equal(t, skill.Name, retrieved.Name)
	}

	cleanup()
}

// TestSkillVersionConstraints tests unique constraint on skill versions
func TestSkillVersionConstraints(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create a test skill
	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)

	// Insert first version
	_, err = db.Exec(`
		INSERT INTO skill_versions (skill_id, version, version_type, skill_content, install_date, is_active)
		VALUES (?, ?, ?, ?, ?, ?)
	`, skill.ID, "1.0.0", "semantic", "content", time.Now(), true)
	require.NoError(t, err)

	// Try to insert duplicate version (should fail due to UNIQUE constraint)
	_, err = db.Exec(`
		INSERT INTO skill_versions (skill_id, version, version_type, skill_content, install_date, is_active)
		VALUES (?, ?, ?, ?, ?, ?)
	`, skill.ID, "1.0.0", "semantic", "different content", time.Now(), false)
	assert.Error(t, err)
}

// TestSkillUniqueSlug tests unique constraint on skill slugs
func TestSkillUniqueSlug(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	skill := createTestSkill(t)
	err := db.UpsertSkill(skill)
	require.NoError(t, err)

	// Create a new skill with the same slug (should update instead of insert)
	skill2 := &database.Skill{
		Slug:      skill.Slug, // Same slug
		Name:      "Different Name",
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = db.UpsertSkill(skill2)
	require.NoError(t, err)

	// Verify it updated the existing record instead of creating a new one
	retrieved, err := db.GetSkillBySlug(skill.Slug)
	require.NoError(t, err)
	assert.Equal(t, "Different Name", retrieved.Name)
	assert.Equal(t, skill.ID, retrieved.ID) // Same ID
}

// TestGetStats tests statistics gathering
func TestGetStats(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Insert test skills
	skills := []*database.Skill{
		{
			Slug:        "active-1",
			Name:        "Active 1",
			Category:    "category-a",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/a1",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "active-2",
			Name:        "Active 2",
			Category:    "category-a",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/a2",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "archived-1",
			Name:        "Archived 1",
			Category:    "category-b",
			Source:      "clawhub",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/tmp/arc1",
			Status:      "archived",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, skill := range skills {
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}

	// Get stats without agent type filter
	stats, err := db.GetStats("")
	require.NoError(t, err)

	assert.NotEmpty(t, stats)
	assert.Contains(t, stats, "total")
	assert.Contains(t, stats, "active")
	assert.Contains(t, stats, "categories")

	// Get stats for generic agent type
	stats, err = db.GetStats("generic")
	require.NoError(t, err)
	assert.Equal(t, "generic", stats["agent_type"])
}

// TestTransactionBehavior tests transaction behavior in operations
func TestTransactionBehavior(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Test that UpsertSkill uses transactions correctly
	// by starting a manual transaction and checking it's not affected
	tx, err := db.Begin()
	require.NoError(t, err)

	// Insert a skill in transaction
	skill := createTestSkill(t)
	err = UpsertSkillTx(tx, skill)
	require.NoError(t, err)

	// Skill should not be visible outside transaction yet
	_, err = db.GetSkillBySlug(skill.Slug)
	assert.Error(t, err)
	assert.Equal(t, database.ErrNotFound, err)

	// Commit transaction
	err = tx.Commit()
	require.NoError(t, err)

	// Now skill should be visible
	retrieved, err := db.GetSkillBySlug(skill.Slug)
	require.NoError(t, err)
	assert.Equal(t, skill.Name, retrieved.Name)

	// Test rollback
	tx, err = db.Begin()
	require.NoError(t, err)

	skill2 := &database.Skill{
		Slug:      "rollback-skill",
		Name:      "Will be rolled back",
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err = UpsertSkillTx(tx, skill2)
	require.NoError(t, err)

	// Rollback
	err = tx.Rollback()
	require.NoError(t, err)

	// Skill should not exist
	_, err = db.GetSkillBySlug("rollback-skill")
	assert.Error(t, err)
	assert.Equal(t, database.ErrNotFound, err)
}

// Helper: UpsertSkillTx exported for testing
func UpsertSkillTx(tx *sql.Tx, skill *database.Skill) error {
	// Check if skill exists
	var existingID int64
	var err error

	// Use the correct query with agent_type column
	err = tx.QueryRow("SELECT id FROM skills WHERE slug = ?", skill.Slug).Scan(&existingID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}

	if err == nil {
		// Update existing - include agent_type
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
			skill.SourceURL, skill.Platform, skill.AgentType, skill.InstallPath,
			skill.UpdatedAt, skill.Status, existingID)
		return err
	}

	// Insert new
	result, err := tx.Exec(`
		INSERT INTO skills (slug, name, description, category, source, source_url, platform, agent_type, install_path, created_at, updated_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, skill.Slug, skill.Name, skill.Description, skill.Category, skill.Source,
		skill.SourceURL, skill.Platform, skill.AgentType, skill.InstallPath, skill.CreatedAt, skill.UpdatedAt, skill.Status)
	if err != nil {
		return err
	}

	skill.ID, err = result.LastInsertId()
	return err
}