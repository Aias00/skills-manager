package database

import (
	"testing"
	"time"
)

// TestNewDatabase tests database creation
func TestNewDatabase(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	if db == nil {
		t.Fatal("Database should not be nil")
	}
}

// TestUpsertSkill tests inserting and updating skills
func TestUpsertSkill(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Insert new skill
	skill := &Skill{
		Slug:        "test-skill",
		Name:        "Test Skill",
		Description: "A test skill",
		Category:    "test",
		Status:      "active",
	}

	err = db.UpsertSkill(skill)
	if err != nil {
		t.Fatalf("Failed to insert skill: %v", err)
	}

	if skill.ID == 0 {
		t.Error("Expected skill ID to be set")
	}

	// Update the same skill
	skill.Description = "Updated description"
	err = db.UpsertSkill(skill)
	if err != nil {
		t.Fatalf("Failed to update skill: %v", err)
	}

	// Verify update
	retrieved, err := db.GetSkillBySlug("test-skill")
	if err != nil {
		t.Fatalf("Failed to retrieve skill: %v", err)
	}

	if retrieved.Description != "Updated description" {
		t.Errorf("Expected description 'Updated description', got '%s'", retrieved.Description)
	}
}

// TestGetSkillBySlug tests retrieving skills by slug
func TestGetSkillBySlug(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Insert skill
	skill := &Skill{
		Slug:        "test-skill",
		Name:        "Test Skill",
		Description: "A test skill",
		Category:    "test",
	}
	err = db.UpsertSkill(skill)
	if err != nil {
		t.Fatalf("Failed to insert skill: %v", err)
	}

	// Retrieve skill
	retrieved, err := db.GetSkillBySlug("test-skill")
	if err != nil {
		t.Fatalf("Failed to retrieve skill: %v", err)
	}

	if retrieved.Name != "Test Skill" {
		t.Errorf("Expected name 'Test Skill', got '%s'", retrieved.Name)
	}

	// Test not found
	_, err = db.GetSkillBySlug("non-existent")
	if err != ErrNotFound {
		t.Errorf("Expected ErrNotFound for non-existent skill, got %v", err)
	}
}

// TestGetAllSkills tests retrieving all skills
func TestGetAllSkills(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Insert skills
	skills := []*Skill{
		{Slug: "skill-1", Name: "Skill 1", Description: "Description 1", Category: "test"},
		{Slug: "skill-2", Name: "Skill 2", Description: "Description 2", Category: "test"},
		{Slug: "skill-3", Name: "Skill 3", Description: "Description 3", Category: "test"},
	}

	for _, skill := range skills {
		err = db.UpsertSkill(skill)
		if err != nil {
			t.Fatalf("Failed to insert skill: %v", err)
		}
	}

	// Retrieve all
	all, err := db.GetAllSkills()
	if err != nil {
		t.Fatalf("Failed to get all skills: %v", err)
	}

	if len(all) != 3 {
		t.Errorf("Expected 3 skills, got %d", len(all))
	}
}

// TestGetPaginatedSkills tests pagination
func TestGetPaginatedSkills(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Insert 25 skills
	for i := 1; i <= 25; i++ {
		skill := &Skill{
			Slug:        "skill-" + string(rune('a'+(i-1)%26)),
			Name:        "Skill " + string(rune('A'+(i-1)%26)),
			Description: "Description",
			Category:    "test",
		}
		err = db.UpsertSkill(skill)
		if err != nil {
			t.Fatalf("Failed to insert skill: %v", err)
		}
	}

	// Test first page
	skills, total, err := db.GetPaginatedSkills(10, 0)
	if err != nil {
		t.Fatalf("Failed to get paginated skills: %v", err)
	}

	if total != 25 {
		t.Errorf("Expected total 25, got %d", total)
	}

	if len(skills) != 10 {
		t.Errorf("Expected 10 skills on first page, got %d", len(skills))
	}

	// Test second page
	skills, _, err = db.GetPaginatedSkills(10, 10)
	if err != nil {
		t.Fatalf("Failed to get second page: %v", err)
	}

	if len(skills) != 10 {
		t.Errorf("Expected 10 skills on second page, got %d", len(skills))
	}

	// Test third page
	skills, _, err = db.GetPaginatedSkills(10, 20)
	if err != nil {
		t.Fatalf("Failed to get third page: %v", err)
	}

	if len(skills) != 5 {
		t.Errorf("Expected 5 skills on third page, got %d", len(skills))
	}
}

// TestSearchSkills tests searching skills
func TestSearchSkills(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Insert skills
	skills := []*Skill{
		{Slug: "skill-1", Name: "Web Development", Description: "Building websites", Category: "dev"},
		{Slug: "skill-2", Name: "Mobile Apps", Description: "Creating mobile applications", Category: "dev"},
		{Slug: "skill-3", Name: "Data Analysis", Description: "Analyzing data patterns", Category: "data"},
		{Slug: "skill-4", Name: "Web Design", Description: "Designing web interfaces", Category: "design"},
	}

	for _, skill := range skills {
		err = db.UpsertSkill(skill)
		if err != nil {
			t.Fatalf("Failed to insert skill: %v", err)
		}
	}

	// Search for "web"
	results, total, err := db.SearchSkills("%web%", 10, 0)
	if err != nil {
		t.Fatalf("Failed to search skills: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected 2 results for 'web', got %d", total)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Verify results
	foundWebDev := false
	foundWebDesign := false
	for _, r := range results {
		if r.Name == "Web Development" {
			foundWebDev = true
		}
		if r.Name == "Web Design" {
			foundWebDesign = true
		}
	}

	if !foundWebDev || !foundWebDesign {
		t.Error("Expected to find 'Web Development' and 'Web Design'")
	}

	// Search with pagination
	results, total, err = db.SearchSkills("%dev%", 1, 0)
	if err != nil {
		t.Fatalf("Failed to search with pagination: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total 2 for 'dev', got %d", total)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result with limit=1, got %d", len(results))
	}
}

// TestSkillTimestamps tests that timestamps are set correctly
func TestSkillTimestamps(t *testing.T) {
	db, err := NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	now := time.Now().Truncate(time.Second)

	// Insert skill
	skill := &Skill{
		Slug:        "test-skill",
		Name:        "Test Skill",
		Description: "A test skill",
		Category:    "test",
	}

	err = db.UpsertSkill(skill)
	if err != nil {
		t.Fatalf("Failed to insert skill: %v", err)
	}

	// Check created_at is set
	if skill.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if skill.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	// Check time is recent
	if skill.CreatedAt.Before(now) || skill.CreatedAt.After(time.Now().Add(5*time.Second)) {
		t.Error("CreatedAt should be recent")
	}
}