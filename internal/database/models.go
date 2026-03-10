package database

import "time"

// AgentType represents the type of AI agent
type AgentType string

const (
	// AgentTypeCodex represents OpenAI's Codex agent
	AgentTypeCodex AgentType = "codex"
	// AgentTypeClaude represents Anthropic's Claude agent
	AgentTypeClaude AgentType = "claude"
	// AgentTypeGemini represents Google's Gemini agent
	AgentTypeGemini AgentType = "gemini"
	// AgentTypeGeneric represents a generic agent
	AgentTypeGeneric AgentType = "generic"
	// AgentTypeUnknown represents an unknown agent type
	AgentTypeUnknown AgentType = "unknown"
)

// IsValidAgentType checks if an agent type is valid
func IsValidAgentType(agentType string) bool {
	switch AgentType(agentType) {
	case AgentTypeCodex, AgentTypeClaude, AgentTypeGemini, AgentTypeGeneric:
		return true
	default:
		return false
	}
}

// ParseAgentType parses a string to AgentType, returns AgentTypeUnknown if invalid
func ParseAgentType(agentType string) AgentType {
	at := AgentType(agentType)
	if IsValidAgentType(string(at)) {
		return at
	}
	return AgentTypeUnknown
}

// AgentTypeConfig represents configuration for an agent type
type AgentTypeConfig struct {
	Name     string  `json:"name" db:"name"`
	Enabled  bool    `json:"enabled" db:"enabled"`
	Priority int     `json:"priority" db:"priority"`
}

// Skill represents a skill in the skills table
type Skill struct {
	ID          int64     `json:"id" db:"id"`
	Slug        string    `json:"slug" db:"slug"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Category    string    `json:"category" db:"category"`
	Source      string    `json:"source" db:"source"`
	SourceURL   string    `json:"source_url" db:"source_url"`
	Platform    string    `json:"platform" db:"platform"`
	AgentType   string    `json:"agent_type" db:"agent_type"` // codex/claude/gemini/generic
	InstallPath string    `json:"install_path" db:"install_path"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	Status      string    `json:"status" db:"status"` // active/archived/deleted
}

// SkillVersion represents a version of a skill in the skill_versions table
type SkillVersion struct {
	ID          int64     `json:"id" db:"id"`
	SkillID     int64     `json:"skill_id" db:"skill_id"`
	Version     string    `json:"version" db:"version"`
	VersionType string    `json:"version_type" db:"version_type"` // semantic/git/file/datetime
	Frontmatter []byte    `json:"yaml_frontmatter" db:"yaml_frontmatter"` // JSON
	Content     string    `json:"skill_content" db:"skill_content"`
	InstallDate time.Time `json:"install_date" db:"install_date"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	Metadata    []byte    `json:"metadata" db:"metadata"` // JSON
}

// UsageRecord represents a usage record in the skill_usage table
type UsageRecord struct {
	ID            int64     `json:"id" db:"id"`
	SkillID       int64     `json:"skill_id" db:"skill_id"`
	VersionID     int64     `json:"version_id" db:"version_id"`
	SessionID     string    `json:"session_id" db:"session_id"`
	AgentType     string    `json:"agent_type" db:"agent_type"`
	Keywords      string    `json:"trigger_keywords" db:"trigger_keywords"`
	Timestamp     time.Time `json:"timestamp" db:"timestamp"`
	QualityScore  float64   `json:"quality_score" db:"quality_score"`
	ErrorMessage  string    `json:"error_message" db:"error_message"`
	DurationMs    int       `json:"duration_ms" db:"duration_ms"`
	Context       []byte    `json:"context" db:"context"` // JSON
}

// UpdateRecord represents an update record in the skill_updates table
type UpdateRecord struct {
	ID           int64     `json:"id" db:"id"`
	SkillID      int64     `json:"skill_id" db:"skill_id"`
	CurrentVer   string    `json:"current_version" db:"current_version"`
	LatestVer    string    `json:"latest_version" db:"latest_version"`
	UpdateURL    string    `json:"update_url" db:"update_url"`
	DetectedAt   time.Time `json:"detected_at" db:"detected_at"`
	Status       string    `json:"status" db:"status"` // pending/installed/skipped
}

// Tag represents a tag in the tags table
type Tag struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}