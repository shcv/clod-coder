#!/usr/bin/env bash
# Install claude-coder hook into Claude Code settings
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
HOOK_SCRIPT="$SCRIPT_DIR/claude-coder-hook.sh"

# Ensure hook script is executable
chmod +x "$HOOK_SCRIPT"

# Determine which settings file to use
# Prefer project-local settings, fall back to user settings
if [ -d .claude ]; then
  SETTINGS_FILE=".claude/settings.local.json"
else
  SETTINGS_FILE="$HOME/.claude/settings.json"
fi

echo "Installing claude-coder hook..."
echo "  Hook script: $HOOK_SCRIPT"
echo "  Settings file: $SETTINGS_FILE"

# Create settings file if it doesn't exist
if [ ! -f "$SETTINGS_FILE" ]; then
  mkdir -p "$(dirname "$SETTINGS_FILE")"
  echo '{}' > "$SETTINGS_FILE"
fi

# Add the hook configuration using jq
HOOK_CONFIG=$(jq -n \
  --arg cmd "$HOOK_SCRIPT" \
  '{
    matcher: "Bash|Write|Edit",
    hooks: [{
      type: "command",
      command: $cmd,
      timeout: 600
    }]
  }')

# Merge into existing settings
jq --argjson hook "$HOOK_CONFIG" '
  .hooks //= {} |
  .hooks.PreToolUse //= [] |
  # Remove any existing claude-coder hooks
  .hooks.PreToolUse = [.hooks.PreToolUse[] | select(.hooks[0].command | contains("claude-coder") | not)] |
  # Add our hook
  .hooks.PreToolUse += [$hook]
' "$SETTINGS_FILE" > "${SETTINGS_FILE}.tmp" && mv "${SETTINGS_FILE}.tmp" "$SETTINGS_FILE"

echo "Hook installed successfully."
echo ""
echo "To use:"
echo "  1. Start claude-coder in cool-retro-term (or any terminal)"
echo "  2. Run Claude Code in another terminal"
echo "  3. Claude Code's writes and commands will appear in the game"
echo ""
echo "To uninstall, run: $0 --uninstall"

if [ "${1:-}" = "--uninstall" ]; then
  jq '
    .hooks.PreToolUse = [.hooks.PreToolUse[]? | select(.hooks[0].command | contains("claude-coder") | not)]
  ' "$SETTINGS_FILE" > "${SETTINGS_FILE}.tmp" && mv "${SETTINGS_FILE}.tmp" "$SETTINGS_FILE"
  echo "Hook uninstalled."
fi
