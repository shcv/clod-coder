package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"

	"github.com/shcv/claude-coder/internal/queue"
)

// incomingTask is the JSON structure sent by the hook script.
type incomingTask struct {
	Type     string            `json:"type"`
	Tool     string            `json:"tool"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Server listens on a Unix socket for incoming tasks from the hook.
type Server struct {
	socketPath string
	listener   net.Listener
	queue      *queue.Queue
	onTask     func() // callback when a task is enqueued
}

// New creates a new socket server.
func New(socketPath string, q *queue.Queue, onTask func()) *Server {
	return &Server{
		socketPath: socketPath,
		queue:      q,
		onTask:     onTask,
	}
}

// Start begins listening on the socket. Call in a goroutine.
func (s *Server) Start() error {
	// Remove stale socket
	os.Remove(s.socketPath)

	ln, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.socketPath, err)
	}
	s.listener = ln

	go s.acceptLoop()
	return nil
}

// Stop closes the listener and removes the socket file.
func (s *Server) Stop() {
	if s.listener != nil {
		s.listener.Close()
	}
	os.Remove(s.socketPath)
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return // listener closed
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	scanner := bufio.NewScanner(conn)
	// Read the first line as JSON
	if !scanner.Scan() {
		conn.Close()
		return
	}

	var incoming incomingTask
	if err := json.Unmarshal(scanner.Bytes(), &incoming); err != nil {
		conn.Close()
		return
	}

	// Create task with the connection held open
	task := queue.NewTask(incoming.Tool, incoming.Content, incoming.Metadata, conn)
	s.queue.Push(task)

	// Notify the game that a new task is available
	if s.onTask != nil {
		s.onTask()
	}

	// Connection stays open - it will be closed when task.Complete() is called
}
