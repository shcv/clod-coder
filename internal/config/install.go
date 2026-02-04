package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// InstallHook installs the claude-coder hook into ~/.claude/settings.json.
// hookScriptPath is the absolute path to claude-coder-hook.sh.
func InstallHook(hookScriptPath string) error {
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

	// Remove any existing claude-coder hooks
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
			if containsStr(cmd, "claude-coder") {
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
				"command": hookScriptPath,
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

// UninstallHook removes claude-coder hooks from ~/.claude/settings.json.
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
			if containsStr(cmd, "claude-coder") {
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

// FindHookScript finds the claude-coder-hook.sh script path.
// It checks relative to the running binary first, then cwd.
func FindHookScript() string {
	// Relative to binary
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "hooks", "claude-coder-hook.sh")
		if fileExists(p) {
			return p
		}
		// Might be installed alongside binary
		p = filepath.Join(filepath.Dir(exe), "claude-coder-hook.sh")
		if fileExists(p) {
			return p
		}
	}

	// Relative to cwd
	if cwd, err := os.Getwd(); err == nil {
		p := filepath.Join(cwd, "hooks", "claude-coder-hook.sh")
		if fileExists(p) {
			return p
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
