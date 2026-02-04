package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// SetupStatus holds the result of checking prerequisites.
type SetupStatus struct {
	SocketDirExists bool
	HookInstalled   bool
	HookBinaryFound bool
}

// AllGood returns true if all checks pass.
func (s SetupStatus) AllGood() bool {
	return s.SocketDirExists && s.HookInstalled && s.HookBinaryFound
}

// DetectSetup checks all prerequisites for clod-coder.
func DetectSetup(socketPath string) SetupStatus {
	s := SetupStatus{}

	// Check socket directory exists
	s.SocketDirExists = dirExists(filepath.Dir(socketPath))

	// Check if hook is installed in any settings file
	s.HookInstalled = hookInstalled()

	// Hook binary is always available (built into the main binary)
	s.HookBinaryFound = FindHookBinary() != ""

	return s
}

// SetupDone returns true if the setup wizard has been completed previously.
func SetupDone() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(home, ".config", "clod-coder", "setup-done"))
	return err == nil
}

// MarkSetupDone writes a marker file so the wizard won't show again.
func MarkSetupDone() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".config", "clod-coder")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "setup-done"), []byte("done\n"), 0644)
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// hookInstalled checks if a clod-coder hook entry exists in any Claude settings file.
func hookInstalled() bool {
	// Check user-level settings
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	if checkSettingsFile(filepath.Join(home, ".claude", "settings.json")) {
		return true
	}

	// Check project-level settings in cwd
	cwd, err := os.Getwd()
	if err != nil {
		return false
	}
	if checkSettingsFile(filepath.Join(cwd, ".claude", "settings.json")) {
		return true
	}
	if checkSettingsFile(filepath.Join(cwd, ".claude", "settings.local.json")) {
		return true
	}

	return false
}

// checkSettingsFile checks a single settings JSON file for a clod-coder hook.
func checkSettingsFile(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		return false
	}

	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		return false
	}

	preToolUse, ok := hooks["PreToolUse"].([]interface{})
	if !ok {
		return false
	}

	for _, entry := range preToolUse {
		entryMap, ok := entry.(map[string]interface{})
		if !ok {
			continue
		}
		hooksList, ok := entryMap["hooks"].([]interface{})
		if !ok {
			continue
		}
		for _, h := range hooksList {
			hMap, ok := h.(map[string]interface{})
			if !ok {
				continue
			}
			cmd, ok := hMap["command"].(string)
			if ok && (strings.Contains(cmd, "clod-coder") || strings.Contains(cmd, "claude-coder")) {
				return true
			}
		}
	}

	return false
}
