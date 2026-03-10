-- Skills Manager - Database Schema
-- Version: 1.0
-- File: internal/database/schema.sql

-- Enable foreign keys
PRAGMA foreign_keys = ON;

-- Skills 主表
CREATE TABLE IF NOT EXISTS skills (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT,
    category TEXT,
    source TEXT NOT NULL,
    source_url TEXT,
    platform TEXT NOT NULL,
    install_path TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status TEXT DEFAULT 'active'
);

CREATE INDEX IF NOT EXISTS idx_skills_platform ON skills(platform);
CREATE INDEX IF NOT EXISTS idx_skills_status ON skills(status);
CREATE INDEX IF NOT EXISTS idx_skills_category ON skills(category);

-- Skills 版本表
CREATE TABLE IF NOT EXISTS skill_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    skill_id INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    version TEXT NOT NULL,
    version_type TEXT NOT NULL,
    yaml_frontmatter TEXT,
    skill_content TEXT,
    install_date DATETIME DEFAULT CURRENT_TIMESTAMP,
    is_active BOOLEAN DEFAULT 1,
    metadata TEXT,
    UNIQUE(skill_id, version, version_type)
);

CREATE INDEX IF NOT EXISTS idx_skill_versions_skill_id ON skill_versions(skill_id);
CREATE INDEX IF NOT EXISTS idx_skill_versions_is_active ON skill_versions(is_active);

-- Skills 使用记录表
CREATE TABLE IF NOT EXISTS skill_usage (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    skill_id INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    version_id INTEGER,
    session_id TEXT,
    agent_type TEXT,
    trigger_keywords TEXT,
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
    quality_score REAL,
    error_message TEXT,
    duration_ms INTEGER,
    context TEXT
);

CREATE INDEX IF NOT EXISTS idx_skill_usage_skill_id ON skill_usage(skill_id);
CREATE INDEX IF NOT EXISTS idx_skill_usage_timestamp ON skill_usage(timestamp DESC);

-- Skills 更新记录表
CREATE TABLE IF NOT EXISTS skill_updates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    skill_id INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    current_version TEXT,
    latest_version TEXT,
    update_url TEXT,
    detected_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    status TEXT DEFAULT 'pending'
);

CREATE INDEX IF NOT EXISTS idx_skill_updates_status ON skill_updates(status);

-- Tags 表
CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

-- Skills 标签关联表
CREATE TABLE IF NOT EXISTS skill_tags (
    skill_id INTEGER NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (skill_id, tag_id)
);

-- 全文搜索索引 (可选)
-- 注意：modernc.org/sqlite 可能不支持 stem tokenizer，使用 unicode61
CREATE VIRTUAL TABLE IF NOT EXISTS skills_fts USING fts5(
    slug, name, description, yaml_frontmatter,
    tokenize='unicode61'
);

-- 触发器自动同步 FTS 表
CREATE TRIGGER IF NOT EXISTS skills_fts_insert AFTER INSERT ON skills BEGIN
    INSERT INTO skills_fts(rowid, slug, name, description, yaml_frontmatter)
    VALUES (NEW.id, NEW.slug, NEW.name, NEW.description, '');
END;

CREATE TRIGGER IF NOT EXISTS skills_fts_delete AFTER DELETE ON skills BEGIN
    DELETE FROM skills_fts WHERE rowid = OLD.id;
END;

CREATE TRIGGER IF NOT EXISTS skills_fts_update AFTER UPDATE OF slug, name, description ON skills BEGIN
    DELETE FROM skills_fts WHERE rowid = OLD.id;
    INSERT INTO skills_fts(rowid, slug, name, description, yaml_frontmatter)
    VALUES (NEW.id, NEW.slug, NEW.name, NEW.description, '');
END;