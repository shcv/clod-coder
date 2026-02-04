package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SetupStatus holds the result of checking prerequisites.
type SetupStatus struct {
	SocketDirExists bool
	HookInstalled   bool
	SocatAvailable  bool
	JqAvailable     bool
}

// AllGood returns true if all checks pass.
func (s SetupStatus) AllGood() bool {
	return s.SocketDirExists && s.HookInstalled && s.SocatAvailable && s.JqAvailable
}

// DetectSetup checks all prerequisites for claude-coder.
func DetectSetup(socketPath string) SetupStatus {
	s := SetupStatus{}

	// Check socket directory exists
	s.SocketDirExists = dirExists(filepath.Dir(socketPath))

	// Check if hook is installed in any settings file
	s.HookInstalled = hookInstalled()

	// Check socat
	_, err := exec.LookPath("socat")
	s.SocatAvailable = err == nil

	// Check jq
	_, err = exec.LookPath("jq")
	s.JqAvailable = err == nil

	return s
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// hookInstalled checks if a claude-coder hook entry exists in any Claude settings file.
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

// checkSettingsFile checks a single settings JSON file for a claude-coder hook.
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
			if ok && strings.Contains(cmd, "claude-coder") {
				return true
			}
		}
	}

	return false
}
