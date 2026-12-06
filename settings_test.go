package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolateSettings keeps tests away from the user's preferences.
func isolateSettings(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", directory)
	return directory
}

func TestSettingsDefaults(t *testing.T) {
	isolateSettings(t)
	m := readMergedSettingsMap()
	if m["editor.fontSize"] != 13.5 {
		t.Errorf("expected editor.fontSize 13.5, got %v", m["editor.fontSize"])
	}
	if m["workbench.colorTheme"] != "github-dark" {
		t.Errorf("expected workbench.colorTheme github-dark, got %v", m["workbench.colorTheme"])
	}
	if m["editor.wordWrap"] != "on" {
		t.Errorf("expected editor.wordWrap on, got %v", m["editor.wordWrap"])
	}
	if m["editor.cursorStyle"] != "line" {
		t.Errorf("expected editor.cursorStyle line, got %v", m["editor.cursorStyle"])
	}
	if m["explorer.compactFolders"] != true {
		t.Errorf("expected explorer.compactFolders true, got %v", m["explorer.compactFolders"])
	}
	if m["search.smartCase"] != true {
		t.Errorf("expected search.smartCase true, got %v", m["search.smartCase"])
	}
	if m["lsp.enabled"] != true {
		t.Errorf("expected lsp.enabled true, got %v", m["lsp.enabled"])
	}
	if m["server.basePath"] != "/" {
		t.Errorf("expected server.basePath /, got %v", m["server.basePath"])
	}
}

func TestSettingsPreserveExistingValues(t *testing.T) {
	cfg := isolateSettings(t)

	// Save editor and custom preferences before changing a separate setting.
	err := updateSettingsMap(map[string]any{
		"editor.fontSize":      16.0,
		"workbench.colorTheme": "gruvbox-dark",
		"custom.property":      "hello",
	})
	if err != nil {
		t.Fatalf("updateSettingsMap failed: %v", err)
	}

	if err := updateSettingsMap(map[string]any{"editor.tabSize": 2}); err != nil {
		t.Fatal(err)
	}

	// Updating another preference preserves existing editor and custom settings
	m := readMergedSettingsMap()
	if m["editor.fontSize"] != 16.0 {
		t.Errorf("editor.fontSize was overwritten: got %v, want 16", m["editor.fontSize"])
	}
	if m["workbench.colorTheme"] != "gruvbox-dark" {
		t.Errorf("workbench.colorTheme was overwritten: got %v, want gruvbox-dark", m["workbench.colorTheme"])
	}
	if m["custom.property"] != "hello" {
		t.Errorf("custom.property was lost: got %v, want hello", m["custom.property"])
	}

	// Verify the values also remain in the settings file on disk.
	data, err := os.ReadFile(filepath.Join(cfg, "px0", "settings.json"))
	if err != nil {
		t.Fatalf("failed to read settings file: %v", err)
	}
	var diskMap map[string]any
	if err := json.Unmarshal(data, &diskMap); err != nil {
		t.Fatalf("corrupt settings JSON: %v", err)
	}
	if diskMap["editor.fontSize"] != 16.0 {
		t.Errorf("diskMap missing editor.fontSize: %v", diskMap)
	}
}

func TestSettingsAPIEndpoints(t *testing.T) {
	isolateSettings(t)
	root := t.TempDir()
	index := NewIndex(root)
	index.Build()
	srv := NewServer(index, nil)
	t.Cleanup(func() { srv.gitWatcher.Stop() })

	// 1. GET /api/settings
	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/settings failed: code %d, body: %s", rec.Code, rec.Body.String())
	}
	var getResp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("invalid GET json response: %v", err)
	}
	if _, ok := getResp["schema"]; !ok {
		t.Errorf("missing schema in GET /api/settings response")
	}

	// 2. POST /api/settings with key/value updates
	payload := map[string]any{
		"editor.tabSize":              2,
		"diffEditor.renderSideBySide": false,
	}
	b, _ := json.Marshal(payload)
	postReq := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(b))
	postReq.Host = "127.0.0.1:7777"
	postReq.Header.Set("Origin", "http://127.0.0.1:7777")
	postReq.Header.Set("Content-Type", "application/json")
	postRec := httptest.NewRecorder()
	srv.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings failed: code %d, body: %s", postRec.Code, postRec.Body.String())
	}

	// 3. Verify changes persisted
	m := readMergedSettingsMap()
	if m["editor.tabSize"] != float64(2) && m["editor.tabSize"] != 2 {
		t.Errorf("expected editor.tabSize 2, got %v", m["editor.tabSize"])
	}
	if m["diffEditor.renderSideBySide"] != false {
		t.Errorf("expected diffEditor.renderSideBySide false, got %v", m["diffEditor.renderSideBySide"])
	}

	// 4. POST /api/settings with raw JSON
	rawPayload := map[string]any{
		"raw": "{\n  \"editor.fontSize\": 15,\n  \"workbench.colorTheme\": \"nord\"\n}\n",
	}
	rb, _ := json.Marshal(rawPayload)
	rawReq := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(rb))
	rawReq.Host = "127.0.0.1:7777"
	rawReq.Header.Set("Origin", "http://127.0.0.1:7777")
	rawReq.Header.Set("Content-Type", "application/json")
	rawRec := httptest.NewRecorder()
	srv.ServeHTTP(rawRec, rawReq)
	if rawRec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings raw failed: code %d, body: %s", rawRec.Code, rawRec.Body.String())
	}

	m2 := readMergedSettingsMap()
	if m2["editor.fontSize"] != float64(15) && m2["editor.fontSize"] != 15 {
		t.Errorf("expected editor.fontSize 15 from raw, got %v", m2["editor.fontSize"])
	}
	if m2["workbench.colorTheme"] != "nord" {
		t.Errorf("expected workbench.colorTheme nord from raw, got %v", m2["workbench.colorTheme"])
	}
}

func TestSettingsBasePath(t *testing.T) {
	isolateSettings(t)

	// Defaults to nil in readSettings()
	s := readSettings()
	if s.ServerBasePath != nil {
		t.Errorf("expected default ServerBasePath to be nil, got %v", *s.ServerBasePath)
	}

	// Update via settings map
	err := updateSettingsMap(map[string]any{
		"server.basePath": "/rev-123/",
	})
	if err != nil {
		t.Fatalf("updateSettingsMap failed: %v", err)
	}

	s = readSettings()
	if s.ServerBasePath == nil || *s.ServerBasePath != "/rev-123/" {
		t.Errorf("expected ServerBasePath /rev-123/, got %v", s.ServerBasePath)
	}

	m := readMergedSettingsMap()
	if m["server.basePath"] != "/rev-123/" {
		t.Errorf("expected merged server.basePath /rev-123/, got %v", m["server.basePath"])
	}

	// Fallback when keyed as basePath
	err = updateSettingsMap(map[string]any{
		"basePath": "/rev-456/",
	})
	if err != nil {
		t.Fatalf("updateSettingsMap failed: %v", err)
	}

	s = readSettings()
	if s.ServerBasePath == nil || *s.ServerBasePath != "/rev-456/" {
		t.Errorf("expected ServerBasePath /rev-456/ from fallback, got %v", s.ServerBasePath)
	}
}

// Preferences from an older installation must not expose removed controls or
// survive the next save; unrelated custom preferences must remain intact.
func TestSettingsDiscardRetiredIntegrations(t *testing.T) {
	isolateSettings(t)
	legacy := `{"agent":"claude","models":{"claude":"sonnet"},"agent.harness":"claude","agent.timeoutSeconds":120,"git.commitMessageInstruction":"Write a message","editor.fontSize":16,"custom.property":"keep"}`
	if err := os.MkdirAll(filepath.Dir(settingsPath()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath(), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	assertRetiredSettingsAbsent := func(t *testing.T) {
		t.Helper()
		for key := range readMergedSettingsMap() {
			if key == "agent" || key == "models" || strings.HasPrefix(key, "agent.") || key == "git.commitMessageInstruction" {
				t.Errorf("removed preference still exposed: %s", key)
			}
		}
		if strings.Contains(readRawSettingsJSON(), "agent") || strings.Contains(readRawSettingsJSON(), "commitMessageInstruction") {
			t.Error("raw settings still expose removed preferences")
		}
		if readMergedSettingsMap()["custom.property"] != "keep" {
			t.Error("unrelated preference was lost")
		}
	}
	assertRetiredSettingsAbsent(t)
	for name, save := range map[string]func() error{
		"merge": func() error { return updateSettingsMap(map[string]any{"editor.tabSize": 2, "agent.harness": "codex"}) },
		"raw":   func() error { return saveRawSettingsJSON([]byte(legacy)) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := save(); err != nil {
				t.Fatal(err)
			}
			assertRetiredSettingsAbsent(t)
			data, err := os.ReadFile(settingsPath())
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), "agent") || strings.Contains(string(data), "commitMessageInstruction") {
				t.Error("save retained removed preferences on disk")
			}
		})
	}
}

// Removed endpoints must be unreachable, including when px0 is served under
// a reverse-proxy prefix. Remaining metadata must describe only live features.
func TestRemovedIntegrationEndpoints(t *testing.T) {
	isolateSettings(t)
	index := NewIndex(t.TempDir())
	index.Build()
	server := NewServer(index, nil)
	t.Cleanup(func() { server.gitWatcher.Stop() })
	for _, basePath := range []string{"/", "/review/"} {
		server.SetBasePath(basePath)
		for _, endpoint := range []string{"agent/harnesses", "agent/select", "agent/edit", "agent/batch", "agent/job", "agent/cancel", "git/commit-message"} {
			for _, method := range []string{http.MethodGet, http.MethodPost} {
				response := httptest.NewRecorder()
				server.ServeHTTP(response, httptest.NewRequest(method, basePath+"api/"+endpoint, nil))
				if response.Code != http.StatusNotFound {
					t.Errorf("%s %s: got %d, want 404", method, basePath+endpoint, response.Code)
				}
			}
		}
		response := httptest.NewRecorder()
		server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, basePath+"api/meta", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("metadata: got %d", response.Code)
		}
		var metadata map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &metadata); err != nil {
			t.Fatal(err)
		}
		for key := range metadata {
			if strings.HasPrefix(key, "agent") {
				t.Errorf("metadata still exposes removed feature: %s", key)
			}
		}
	}
}
