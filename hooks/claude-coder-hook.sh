#!/usr/bin/env bash
# Claude Code hook script for claude-coder
# Intercepts Write, Edit, and Bash tool calls and sends them to the game.
# The game must be running and listening on the socket.
# If the game is not running, the tool call proceeds normally.

set -euo pipefail

INPUT=$(cat)
TOOL_NAME=$(echo "$INPUT" | jq -r '.tool_name')

# Extract content based on tool type
case "$TOOL_NAME" in
  Bash)
    CONTENT=$(echo "$INPUT" | jq -r '.tool_input.command // empty')
    FILE_PATH=""
    DESC=$(echo "$INPUT" | jq -r '.tool_input.description // empty')
    ;;
  Write)
    CONTENT=$(echo "$INPUT" | jq -r '.tool_input.content // empty')
    FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')
    DESC=""
    ;;
  Edit)
    CONTENT=$(echo "$INPUT" | jq -r '.tool_input.new_string // empty')
    FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')
    DESC=$(echo "$INPUT" | jq -r '.tool_input.old_string // empty')
    ;;
  *)
    # Unknown tool, allow through
    exit 0
    ;;
esac

# Skip empty content
if [ -z "$CONTENT" ]; then
  exit 0
fi

# Determine socket path
SOCK="${XDG_RUNTIME_DIR:-/tmp}/claude-coder.sock"

# If game not running, allow through silently
if [ ! -S "$SOCK" ]; then
  exit 0
fi

# Build the JSON message
METADATA=$(jq -n \
  --arg fp "$FILE_PATH" \
  --arg desc "$DESC" \
  '{file_path: $fp, description: $desc}')

MSG=$(jq -n \
  --arg type "task" \
  --arg tool "$TOOL_NAME" \
  --arg content "$CONTENT" \
  --argjson metadata "$METADATA" \
  '{type: $type, tool: $tool, content: $content, metadata: $metadata}')

# Send task to game and wait for completion
# socat connects to the socket, sends the message, and blocks until the server
# closes the connection (which happens when the player completes the task)
if command -v socat >/dev/null 2>&1; then
  echo "$MSG" | socat -t600 - UNIX-CONNECT:"$SOCK" >/dev/null 2>&1 || true
else
  # Fallback: use bash's /dev/tcp-like approach via a small Go helper
  # or just allow through if socat isn't available
  echo "Warning: socat not found, claude-coder hook requires socat" >&2
  exit 0
fi

exit 0
