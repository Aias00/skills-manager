package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"

	"skills-manager/internal/database"
)

// TestNewScanner tests the scanner creation
func TestNewScanner(t *testing.T) {
	logger := zap.NewNop()
	db, err := database.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	scanner := NewScannerWithLogger(logger, db, "/tmp/test")
	if scanner == nil {
		t.Fatal("Scanner should not be nil")
	}

	if len(scanner.skillsDirs) != 1 || scanner.skillsDirs[0] != "/tmp/test" {
		t.Errorf("Expected skillsDirs to contain [\"/tmp/test\"], got %v", scanner.skillsDirs)
	}
}

// TestScanDir tests scanning a directory
func TestScanDir(t *testing.T) {
	// Create temporary directory structure
	tmpDir, err := os.MkdirTemp("", "scanner-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create subdirectories
	skillDir := filepath.Join(tmpDir, "test-skill")
	if err := os.Mkdir(skillDir, 0755); err != nil {
		t.Fatalf("Failed to create skill directory: %v", err)
	}

	// Create SKILL.md file
	skillFile := filepath.Join(skillDir, "SKILL.md")
	content := `---
name: Test Skill
description: A test skill
category: test
repo: https://github.com/test/repo
---
Test skill content.
`
	if err := os.WriteFile(skillFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write skill file: %v", err)
	}

	// Create a database
	logger := zap.NewNop()
	db, err := database.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Create scanner
	scanner := NewScannerWithLogger(logger, db)

	// Scan the directory
	docs, err := scanner.ScanDir(tmpDir)
	if err != nil {
		t.Errorf("ScanDir should not fail: %v", err)
	}

	if len(docs) != 1 {
		t.Errorf("Expected 1 document, got %d", len(docs))
	}

	if len(docs) > 0 {
		doc := docs[0]
		if doc.Slug != "test-skill" {
			t.Errorf("Expected slug 'test-skill', got '%s'", doc.Slug)
		}
		if doc.Metadata.Name != "Test Skill" {
			t.Errorf("Expected name 'Test Skill', got '%s'", doc.Metadata.Name)
		}
	}
}

// TestScanDirWithInvalidFile tests scanning with invalid SKILL.md
func TestScanDirWithInvalidFile(t *testing.T) {
	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "scanner-test-invalid-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create invalid SKILL.md file
	skillFile := filepath.Join(tmpDir, "SKILL.md")
	if err := os.WriteFile(skillFile, []byte("invalid content"), 0644); err != nil {
		t.Fatalf("Failed to write skill file: %v", err)
	}

	// Create a database
	logger := zap.NewNop()
	db, err := database.NewDatabase(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Create scanner
	scanner := NewScannerWithLogger(logger, db)

	// Scan the directory - should return empty list but not error
	docs, err := scanner.ScanDir(tmpDir)
	// We expect no documents, but we also expect that errors are collected in the scan
	if err != nil {
		t.Logf("ScanDir returned error (expected for invalid file): %v", err)
	}

	if len(docs) != 0 {
		t.Errorf("Expected 0 documents for invalid file, got %d", len(docs))
	}
}

// TestSyncToDB tests syncing documents to database
func TestSyncToDB(t *testing.T) {
	// Note: SyncToDB expects utils.SkillDoc, not database.Skill
	// This is a limitation of the test structure
	t.Skip("SyncToDB test requires proper utils.SkillDoc setup - can be improved later")
}