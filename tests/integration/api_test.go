//go:build integration
// +build integration

package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"skills-manager/internal/api"
	"skills-manager/internal/config"
	"skills-manager/internal/database"
	"skills-manager/internal/scanner"
)

// setupTestServer creates a test server with in-memory database
func setupTestServer(t *testing.T) (*httptest.Server, *database.Database, func()) {
	t.Helper()

	logger, err := zap.NewDevelopment()
	require.NoError(t, err)

	// Create in-memory database
	db, err := database.NewDatabase(":memory:")
	require.NoError(t, err)

	// Insert test data
	insertTestSkills(t, db)

	// Create scanner
	scan := scanner.NewScanner(db)

	// Create config
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host: "localhost",
			Port: 0, // Random port
			Mode: "test",
		},
		Database: config.DatabaseConfig{
			Path: ":memory:",
		},
		Logging: config.LoggingConfig{
			Level:  "debug",
			Format: "text",
			Output: "stdout",
		},
		CORS: config.CORSConfig{
			AllowedOrigins: []string{"*"},
		},
	}

	// Create router
	router := api.NewRouter(cfg, logger, db, scan)

	// Create test server
	testServer := httptest.NewServer(router)

	// Cleanup function
	cleanup := func() {
		testServer.Close()
		db.Close()
		logger.Sync()
	}

	return testServer, db, cleanup
}

// insertTestSkills inserts test skills into the database
func insertTestSkills(t *testing.T, db *database.Database) {
	t.Helper()

	skills := []*database.Skill{
		{
			Slug:        "web-search",
			Name:        "Web Search",
			Description: "Web search via Tavily and Exa APIs",
			Category:    "productivity",
			Source:      "clawhub",
			SourceURL:   "https://github.com/openclaw/web-search",
			Platform:    "generic",
			AgentType:   "generic",
			InstallPath: "/opt/homebrew/lib/node_modules/openclaw/skills/web-search",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "claude-completion",
			Name:        "Claude Completion",
			Description: "Claude API integration",
			Category:    "integrations",
			Source:      "custom",
			Platform:    "claude",
			AgentType:   "claude",
			InstallPath: "~/.agents/skills/claude-completion",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			Slug:        "gemini-image",
			Name:        "Gemini Image Generation",
			Description: "Generate images using Gemini API",
			Category:    "images",
			Source:      "custom",
			Platform:    "gemini",
			AgentType:   "gemini",
			InstallPath: "~/.agents/skills/gemini-image",
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, skill := range skills {
		err := db.UpsertSkill(skill)
		require.NoError(t, err)
	}
}

// makeRequest is a helper to make HTTP requests
func makeRequest(t *testing.T, server *httptest.Server, method, path string, body io.Reader) *http.Response {
	t.Helper()

	req, err := http.NewRequest(method, server.URL+path, body)
	require.NoError(t, err)

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err)

	return resp
}

// parseJSON is a helper to parse JSON response
func parseJSON(t *testing.T, body io.Reader, v interface{}) {
	t.Helper()

	data, err := io.ReadAll(body)
	require.NoError(t, err)

	err = json.Unmarshal(data, v)
	require.NoError(t, err)
}

// TestHealthCheck tests the health check endpoint
func TestHealthCheck(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/health", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	parseJSON(t, resp.Body, &result)

	assert.Equal(t, "ok", result["status"])
	assert.Equal(t, "skills-manager", result["service"])
}

// TestListSkills tests listing all skills
func TestListSkills(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/api/v1/skills", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	parseJSON(t, resp.Body, &result)

	// Check data exists
	data, ok := result["data"].([]interface{})
	assert.True(t, ok)
	assert.Greater(t, len(data), 0)

	// Check pagination info
	pagination, ok := result["pagination"].(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, float64(1), pagination["page"])
	assert.Equal(t, float64(50), pagination["page_size"])
}

// TestListSkillsWithPagination tests pagination
func TestListSkillsWithPagination(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/api/v1/skills?page=1&page_size=1", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	parseJSON(t, resp.Body, &result)

	data, ok := result["data"].([]interface{})
	assert.True(t, ok)
	assert.Equal(t, 1, len(data))

	pagination, ok := result["pagination"].(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, float64(1), pagination["page"])
	assert.Equal(t, float64(1), pagination["page_size"])
}

// TestListSkillsByAgentType tests filtering by agent type
func TestListSkillsByAgentType(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Test filtering by "claude" agent type
	resp := makeRequest(t, server, "GET", "/api/v1/skills?agent_type=claude", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	parseJSON(t, resp.Body, &result)

	data, ok := result["data"].([]interface{})
	assert.True(t, ok)

	// Verify all returned skills are for claude agent
	for _, item := range data {
		skill, ok := item.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "claude", skill["agent_type"])
	}
}

// TestGetSkill tests getting a specific skill
func TestGetSkill(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/api/v1/skills/web-search", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var skill map[string]interface{}
	parseJSON(t, resp.Body, &skill)

	assert.Equal(t, "web-search", skill["slug"])
	assert.Equal(t, "Web Search", skill["name"])
	assert.Contains(t, skill["description"], "Web search")
}

// TestGetSkillNotFound tests getting a non-existent skill
func TestGetSkillNotFound(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/api/v1/skills/non-existent", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

// TestSearchSkills tests searching skills
func TestSearchSkills(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/api/v1/skills/search?q=search", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	parseJSON(t, resp.Body, &result)

	data, ok := result["data"].([]interface{})
	assert.True(t, ok)
	assert.Greater(t, len(data), 0)

	searchInfo, ok := result["search"].(map[string]interface{})
	assert.True(t, ok)
	assert.Equal(t, "search", searchInfo["query"])
}

// TestSearchSkillsByAgentType tests searching skills by agent type
func TestSearchSkillsByAgentType(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Search for "claude" skills with keyword "API"
	resp := makeRequest(t, server, "GET", "/api/v1/skills/search?q=API&agent_type=claude", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	parseJSON(t, resp.Body, &result)

	data, ok := result["data"].([]interface{})
	assert.True(t, ok)

	// Verify all results are for claude agent
	for _, item := range data {
		skill, ok := item.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "claude", skill["agent_type"])
	}
}

// TestSearchSkillsValidation tests query parameter validation
func TestSearchSkillsValidation(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Test missing query parameter
	resp := makeRequest(t, server, "GET", "/api/v1/skills/search", nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Test empty query
	resp = makeRequest(t, server, "GET", "/api/v1/skills/search?q=", nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// TestStats tests the statistics endpoint
func TestStats(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/api/v1/skills/stats", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var stats map[string]interface{}
	parseJSON(t, resp.Body, &stats)

	// Check required fields
	_, hasTotal := stats["total"]
	_, hasActive := stats["active"]
	_, hasCategories := stats["categories"]

	assert.True(t, hasTotal)
	assert.True(t, hasActive)
	assert.True(t, hasCategories)
}

// TestStatsByAgentType tests statistics filtered by agent type
func TestStatsByAgentType(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Test filtering by "claude" agent type
	resp := makeRequest(t, server, "GET", "/api/v1/skills/stats?agent_type=claude", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var stats map[string]interface{}
	parseJSON(t, resp.Body, &stats)

	assert.Equal(t, "claude", stats["agent_type"])
}

// TestGetSkillVersions tests getting skill versions
func TestGetSkillVersions(t *testing.T) {
	server, db, cleanup := setupTestServer(t)
	defer cleanup()

	// First get a skill ID
	skill, err := db.GetSkillBySlug("web-search")
	require.NoError(t, err)

	// Insert a test version
	version := &database.SkillVersion{
		SkillID:     skill.ID,
		Version:     "1.0.0",
		VersionType: "semantic",
		Content:     "Test content",
		InstallDate: time.Now(),
		IsActive:    true,
	}
	err = db.UpsertSkillVersion(version)
	require.NoError(t, err)

	// Get versions
	resp := makeRequest(t, server, "GET", "/api/v1/skills/web-search/versions", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var versions []interface{}
	parseJSON(t, resp.Body, &versions)

	assert.Greater(t, len(versions), 0)
}

// TestRefreshSkillAsync tests async refresh flow:
// 1) POST /api/v1/skills/refresh to get task_id
// 2) Poll GET /api/v1/tasks/{task_id} until terminal state
// 3) Verify final status and result
func TestRefreshSkillAsync(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "POST", "/api/v1/skills/refresh", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusAccepted, resp.StatusCode)

	var start map[string]interface{}
	parseJSON(t, resp.Body, &start)

	taskID, ok := start["task_id"].(string)
	require.True(t, ok, "response should contain task_id")
	require.NotEmpty(t, taskID, "task_id should not be empty")
	assert.Equal(t, "started", start["status"])

	var task map[string]interface{}
	deadline := time.Now().Add(30 * time.Second)

	for {
		require.True(t, time.Now().Before(deadline), "timeout waiting for refresh task to complete")

		statusResp := makeRequest(t, server, "GET", "/api/v1/tasks/"+taskID, nil)
		if statusResp.StatusCode == http.StatusTooManyRequests {
			// Respect task-status rate limit (1 req/sec)
			var limited map[string]interface{}
			parseJSON(t, statusResp.Body, &limited)
			statusResp.Body.Close()
			time.Sleep(1100 * time.Millisecond)
			continue
		}

		require.Equal(t, http.StatusOK, statusResp.StatusCode)
		parseJSON(t, statusResp.Body, &task)
		statusResp.Body.Close()

		status, ok := task["status"].(string)
		require.True(t, ok, "task status should be string")
		if status == "completed" || status == "failed" {
			break
		}

		time.Sleep(1100 * time.Millisecond)
	}

	assert.Equal(t, taskID, task["id"])
	assert.NotEmpty(t, task["started_at"])
	assert.NotEmpty(t, task["ended_at"])

	finalStatus, _ := task["status"].(string)
	if finalStatus == "completed" {
		assert.Equal(t, "Skills refreshed successfully", task["message"])
		_, hasCount := task["count"]
		assert.True(t, hasCount)
	} else {
		assert.Equal(t, "failed", finalStatus)
		assert.NotEmpty(t, task["error"])
	}
}

// TestInvalidSlug tests invalid slug validation
func TestInvalidSlug(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Test slug with invalid characters
	resp := makeRequest(t, server, "GET", "/api/v1/skills/invalid slug", nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Test slug exceeding max length
	longSlug := strings.Repeat("a", 101)
	resp = makeRequest(t, server, "GET", "/api/v1/skills/"+longSlug, nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// TestMetricsEndpoint tests the Prometheus metrics endpoint
func TestMetricsEndpoint(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	resp := makeRequest(t, server, "GET", "/metrics", nil)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	// Verify metrics format
	bodyStr := string(body)
	assert.Contains(t, bodyStr, "# HELP")
	assert.Contains(t, bodyStr, "# TYPE")
}

// TestCORSTests tests CORS headers
func TestCORSTests(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	req, err := http.NewRequest("OPTIONS", server.URL+"/api/v1/skills", nil)
	require.NoError(t, err)

	req.Header.Set("Origin", "http://localhost:3000")

	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Check CORS headers
	accessControlAllowOrigin := resp.Header.Get("Access-Control-Allow-Origin")
	assert.NotEmpty(t, accessControlAllowOrigin)
}

// TestInvalidAgentType validates invalid agent_type parameter
func TestInvalidAgentType(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Test with invalid agent_type
	resp := makeRequest(t, server, "GET", "/api/v1/skills?agent_type=invalid", nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// TestConcurrentRequests tests concurrent requests
func TestConcurrentRequests(t *testing.T) {
	server, _, cleanup := setupTestServer(t)
	defer cleanup()

	// Number of concurrent requests
	concurrency := 50

	// Channel to collect errors
	errChan := make(chan error, concurrency)

	// Launch concurrent requests
	for i := 0; i < concurrency; i++ {
		go func() {
			resp := makeRequest(t, server, "GET", "/api/v1/skills", nil)
			if resp.StatusCode != http.StatusOK {
				errChan <- fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}
			resp.Body.Close()
			errChan <- nil
		}()
	}

	// Wait for all requests to complete
	for i := 0; i < concurrency; i++ {
		err := <-errChan
		assert.NoError(t, err)
	}
}