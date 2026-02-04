package queue

import (
	"net"
	"sync"

	"github.com/google/uuid"
)

// Task represents a tool call intercepted from Claude Code.
type Task struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Tool     string            `json:"tool"`
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata,omitempty"`
	conn     net.Conn          // held open until task completes
}

// Complete signals the hook that this task is done by closing the connection.
func (t *Task) Complete() {
	if t.conn != nil {
		// Write done response before closing
		t.conn.Write([]byte(`{"type":"done","task_id":"` + t.ID + `"}` + "\n"))
		t.conn.Close()
		t.conn = nil
	}
}

// Queue is a thread-safe FIFO queue of tasks.
type Queue struct {
	mu    sync.Mutex
	tasks []*Task
}

func New() *Queue {
	return &Queue{}
}

// Push adds a task to the end of the queue.
func (q *Queue) Push(t *Task) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	q.tasks = append(q.tasks, t)
}

// Pop removes and returns the first task, or nil if empty.
func (q *Queue) Pop() *Task {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.tasks) == 0 {
		return nil
	}
	t := q.tasks[0]
	q.tasks = q.tasks[1:]
	return t
}

// Len returns the number of queued tasks.
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.tasks)
}

// NewTask creates a task with an associated connection.
func NewTask(tool, content string, metadata map[string]string, conn net.Conn) *Task {
	return &Task{
		ID:       uuid.New().String(),
		Type:     "task",
		Tool:     tool,
		Content:  content,
		Metadata: metadata,
		conn:     conn,
	}
}
