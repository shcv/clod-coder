package hook

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// hookInput is the JSON structure Claude Code sends to hooks via stdin.
type hookInput struct {
	ToolName  string          `json:"tool_name"`
	ToolInput json.RawMessage `json:"tool_input"`
}

// taskMsg is the JSON structure sent to the game server.
type taskMsg struct {
	Type     string            `json:"type"`
	Tool     string            `json:"tool"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Run executes the hook logic: reads JSON from stdin, sends to the game, blocks until done.
func Run() {
	// Read JSON from stdin
	var input hookInput
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		// Can't parse input — allow tool call through
		os.Exit(0)
	}

	// Parse tool_input fields based on tool type
	var fields map[string]interface{}
	if err := json.Unmarshal(input.ToolInput, &fields); err != nil {
		os.Exit(0)
	}

	var content, filePath, desc string
	switch input.ToolName {
	case "Bash":
		content, _ = fields["command"].(string)
		desc, _ = fields["description"].(string)
	case "Write":
		content, _ = fields["content"].(string)
		filePath, _ = fields["file_path"].(string)
	case "Edit":
		content, _ = fields["new_string"].(string)
		filePath, _ = fields["file_path"].(string)
		desc, _ = fields["old_string"].(string)
	default:
		os.Exit(0)
	}

	if content == "" {
		os.Exit(0)
	}

	msg := taskMsg{
		Type:    "task",
		Tool:    input.ToolName,
		Content: content,
		Metadata: map[string]string{
			"file_path":   filePath,
			"description": desc,
		},
	}

	conn, err := connect()
	if err != nil {
		// Game not running — allow tool call through
		os.Exit(0)
	}
	defer conn.Close()

	data, err := json.Marshal(msg)
	if err != nil {
		os.Exit(0)
	}

	// Send JSON line
	data = append(data, '\n')
	if _, err := conn.Write(data); err != nil {
		os.Exit(0)
	}

	// Block until server closes connection (task completed)
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		// Drain any response; we don't use it
	}

	os.Exit(0)
}

// connect tries to reach the game server in priority order:
// 1. CLOD_CODER_ADDR env var (host:port or socket path)
// 2. Unix socket at $XDG_RUNTIME_DIR/clod-coder.sock
// 3. TCP 127.0.0.1:31337
func connect() (net.Conn, error) {
	if addr := os.Getenv("CLOD_CODER_ADDR"); addr != "" {
		return dial(addr)
	}

	// Try Unix socket
	sockPath := defaultSocket()
	if conn, err := net.Dial("unix", sockPath); err == nil {
		return conn, nil
	}

	// Fall back to TCP
	return net.Dial("tcp", "127.0.0.1:31337")
}

// dial connects to an address, auto-detecting unix vs tcp.
func dial(addr string) (net.Conn, error) {
	// If it contains a colon and doesn't start with /, treat as TCP
	if strings.Contains(addr, ":") && !strings.HasPrefix(addr, "/") {
		return net.Dial("tcp", addr)
	}
	// Otherwise treat as Unix socket path
	return net.Dial("unix", addr)
}

func defaultSocket() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "clod-coder.sock")
	}
	return fmt.Sprintf("/tmp/clod-coder-%s.sock", os.Getenv("USER"))
}
