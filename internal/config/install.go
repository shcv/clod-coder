package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// InstallHook installs the clod-coder hook into ~/.claude/settings.json.
// hookBinaryPath is the absolute path to the clod-coder-hook binary.
func InstallHook(hookBinaryPath string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("cannot determine home directory: %w", err)
	}

	settingsPath := filepath.Join(home, ".claude", "settings.json")

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
		return fmt.Errorf("cannot create settings directory: %w", err)
	}

	// Read existing settings or start fresh
	settings := make(map[string]interface{})
	data, err := os.ReadFile(settingsPath)
	if err == nil {
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("cannot parse %s: %w", settingsPath, err)
		}
	}

	// Ensure hooks.PreToolUse exists
	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		hooks = make(map[string]interface{})
	}

	preToolUse, ok := hooks["PreToolUse"].([]interface{})
	if !ok {
		preToolUse = []interface{}{}
	}

	// Remove any existing clod-coder hooks
	var filtered []interface{}
	for _, entry := range preToolUse {
		entryMap, ok := entry.(map[string]interface{})
		if !ok {
			filtered = append(filtered, entry)
			continue
		}
		hooksList, ok := entryMap["hooks"].([]interface{})
		if !ok {
			filtered = append(filtered, entry)
			continue
		}
		isCCHook := false
		for _, h := range hooksList {
			hMap, ok := h.(map[string]interface{})
			if !ok {
				continue
			}
			cmd, _ := hMap["command"].(string)
			if containsStr(cmd, "clod-coder") || containsStr(cmd, "claude-coder") {
				isCCHook = true
				break
			}
		}
		if !isCCHook {
			filtered = append(filtered, entry)
		}
	}

	// Build our hook entry
	hookEntry := map[string]interface{}{
		"matcher": "Bash|Write|Edit",
		"hooks": []interface{}{
			map[string]interface{}{
				"type":    "command",
				"command": hookBinaryPath,
				"timeout": 600,
			},
		},
	}

	filtered = append(filtered, hookEntry)
	hooks["PreToolUse"] = filtered
	settings["hooks"] = hooks

	// Write back with pretty formatting
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal settings: %w", err)
	}

	if err := os.WriteFile(settingsPath, append(out, '\n'), 0644); err != nil {
		return fmt.Errorf("cannot write %s: %w", settingsPath, err)
	}

	return nil
}

// UninstallHook removes clod-coder hooks from ~/.claude/settings.json.
func UninstallHook() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("cannot determine home directory: %w", err)
	}

	settingsPath := filepath.Join(home, ".claude", "settings.json")

	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return nil // nothing to uninstall
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("cannot parse %s: %w", settingsPath, err)
	}

	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		return nil
	}

	preToolUse, ok := hooks["PreToolUse"].([]interface{})
	if !ok {
		return nil
	}

	var filtered []interface{}
	for _, entry := range preToolUse {
		entryMap, ok := entry.(map[string]interface{})
		if !ok {
			filtered = append(filtered, entry)
			continue
		}
		hooksList, ok := entryMap["hooks"].([]interface{})
		if !ok {
			filtered = append(filtered, entry)
			continue
		}
		isCCHook := false
		for _, h := range hooksList {
			hMap, ok := h.(map[string]interface{})
			if !ok {
				continue
			}
			cmd, _ := hMap["command"].(string)
			if containsStr(cmd, "clod-coder") || containsStr(cmd, "claude-coder") {
				isCCHook = true
				break
			}
		}
		if !isCCHook {
			filtered = append(filtered, entry)
		}
	}

	hooks["PreToolUse"] = filtered
	settings["hooks"] = hooks

	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal settings: %w", err)
	}

	return os.WriteFile(settingsPath, append(out, '\n'), 0644)
}

// FindHookBinary finds the clod-coder-hook binary.
// It checks next to the running binary, then in PATH.
func FindHookBinary() string {
	// Next to the main binary
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "clod-coder-hook")
		if fileExists(p) {
			return p
		}
	}

	// In PATH
	if p, err := exec.LookPath("clod-coder-hook"); err == nil {
		return p
	}

	// Next to cwd (dev builds)
	if cwd, err := os.Getwd(); err == nil {
		p := filepath.Join(cwd, "clod-coder-hook")
		if fileExists(p) {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}

	return ""
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && searchStr(s, substr)
}

func searchStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
