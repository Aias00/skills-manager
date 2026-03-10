-- Migration: Add agent_type field to skills table
-- Version: 002
-- Date: 2024-03-02

-- NOTE: agent_type is intentionally added by this migration.
-- Do not define skills.agent_type in schema.sql to avoid duplicate-column conflicts on fresh DB init.

-- Add agent_type column to skills table
ALTER TABLE skills ADD COLUMN agent_type TEXT DEFAULT 'generic' CHECK (agent_type IN ('codex', 'claude', 'gemini', 'generic'));

-- Create index on agent_type for filtering
CREATE INDEX IF NOT EXISTS idx_skills_agent_type ON skills(agent_type);

-- Update existing skills to have 'generic' as agent_type
UPDATE skills SET agent_type = 'generic' WHERE agent_type IS NULL;