package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// SkillMetadata represents the parsed metadata from SKILL.md
type SkillMetadata struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Version     string   `yaml:"version"`
	Category    string   `yaml:"category"`
	Tags        []string `yaml:"tags"`
	Author      string   `yaml:"author"`
	Repo        string   `yaml:"repo"`
	License     string   `yaml:"license"`
}

// SkillDoc represents the parsed SKILL.md document
type SkillDoc struct {
	Metadata   SkillMetadata
	Content    string
	FilePath   string
	InstallDir string
	Slug       string
}

// ParseSkillFile parses a SKILL.md file and extracts metadata and content
func ParseSkillFile(filePath string) (*SkillDoc, error) {
	// Read the file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read skill file: %w", err)
	}

	// Split content into frontmatter and body
	parts := strings.SplitN(string(content), "---", 3)
	if len(parts) < 3 {
		// No frontmatter, treat entire content as body
		return &SkillDoc{
			Content:  string(content),
			FilePath: filePath,
		}, nil
	}

	// Parse YAML frontmatter
	var metadata SkillMetadata
	if err := yaml.Unmarshal([]byte(parts[1]), &metadata); err != nil {
		// Invalid frontmatter, treat as plain content
		return &SkillDoc{
			Content:  string(content),
			FilePath: filePath,
		}, nil
	}

	// Derive slug from name if not set
	slug := strings.ToLower(strings.ReplaceAll(metadata.Name, " ", "-"))
	if slug == "" {
		// Use directory name as fallback
		slug = filepath.Base(filepath.Dir(filePath))
	}

	return &SkillDoc{
		Metadata:   metadata,
		Content:    strings.TrimSpace(parts[2]),
		FilePath:   filePath,
		InstallDir: filepath.Dir(filePath),
		Slug:       slug,
	}, nil
}

// ParseSkillFromDir attempts to find and parse SKILL.md from a directory
func ParseSkillFromDir(dirPath string) (*SkillDoc, error) {
	skillFile := filepath.Join(dirPath, "SKILL.md")
	if _, err := os.Stat(skillFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("SKILL.md not found in %s", dirPath)
	}

	doc, err := ParseSkillFile(skillFile)
	if err != nil {
		return nil, err
	}

	// Ensure install dir is set
	doc.InstallDir = dirPath

	return doc, nil
}

// GetLastModified returns the last modification time of the skill file
func GetLastModified(filePath string) (time.Time, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return time.Time{}, err
	}
	return fileInfo.ModTime(), nil
}

// IsSkillDir checks if a directory contains a valid skill (has SKILL.md)
func IsSkillDir(dirPath string) bool {
	skillFile := filepath.Join(dirPath, "SKILL.md")
	info, err := os.Stat(skillFile)
	return err == nil && !info.IsDir()
}

// ValidateSkillName validates a skill name for safe usage
func ValidateSkillName(name string) bool {
	if name == "" {
		return false
	}
	// Allow alphanumeric, hyphens, underscores, and spaces
	validChars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_ "
	for _, c := range name {
		if !strings.ContainsRune(validChars, c) {
			return false
		}
	}
	return true
}