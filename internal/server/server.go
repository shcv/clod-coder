package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"

	"github.com/shcv/claude-coder/internal/queue"
)

// incomingTask is the JSON structure sent by the hook.
type incomingTask struct {
	Type     string            `json:"type"`
	Tool     string            `json:"tool"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Server listens on a Unix socket and TCP for incoming tasks from the hook.
type Server struct {
	socketPath string
	addr       string
	unixLn     net.Listener
	tcpLn      net.Listener
	queue      *queue.Queue
	onTask     func() // callback when a task is enqueued
	Addr       string // actual TCP listen address after Start()
}

// New creates a new server.
func New(socketPath, addr string, q *queue.Queue, onTask func()) *Server {
	return &Server{
		socketPath: socketPath,
		addr:       addr,
		queue:      q,
		onTask:     onTask,
	}
}

// Start begins listening on both Unix socket and TCP. Call in a goroutine.
func (s *Server) Start() error {
	// Unix socket
	os.Remove(s.socketPath)
	unixLn, err := net.Listen("unix", s.socketPath)
	if err != nil {
		return fmt.Errorf("listen unix %s: %w", s.socketPath, err)
	}
	s.unixLn = unixLn

	// TCP
	tcpLn, err := net.Listen("tcp", s.addr)
	if err != nil {
		s.unixLn.Close()
		os.Remove(s.socketPath)
		return fmt.Errorf("listen tcp %s: %w", s.addr, err)
	}
	s.tcpLn = tcpLn
	s.Addr = tcpLn.Addr().String()

	go s.acceptLoop(s.unixLn)
	go s.acceptLoop(s.tcpLn)
	return nil
}

// Stop closes both listeners and removes the socket file.
func (s *Server) Stop() {
	if s.unixLn != nil {
		s.unixLn.Close()
	}
	if s.tcpLn != nil {
		s.tcpLn.Close()
	}
	os.Remove(s.socketPath)
}

func (s *Server) acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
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
