package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// SessionStatus indicates whether an agent run is active in a session.
type SessionStatus string

const (
	SessionIdle    SessionStatus = "IDLE"
	SessionRunning SessionStatus = "RUNNING"
)

// Session represents a conversation session bound to an app workspace.
type Session struct {
	ID          string        `json:"id"`
	AppID       string        `json:"appId"`
	ModelID     string        `json:"modelId"`
	Title       string        `json:"title,omitempty"`
	Status      SessionStatus `json:"status"`
	ActiveRunID string        `json:"activeRunId,omitempty"`
	CreatedAt   time.Time     `json:"createdAt"`
	UpdatedAt   time.Time     `json:"updatedAt"`
}

// CreateSessionRequest creates a new agent session for an app.
type CreateSessionRequest struct {
	AppID   string `json:"appId"`
	ModelID string `json:"modelId,omitempty"`
	Title   string `json:"title,omitempty"`
}

// MessageRole identifies the sender of a session message.
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleTool      MessageRole = "tool"
	RoleSystem    MessageRole = "system"
)

// Message represents a single persisted entry in a session history.
type Message struct {
	ID        string      `json:"id"`
	SessionID string      `json:"sessionId"`
	Role      MessageRole `json:"role"`
	Content   string      `json:"content"`
	ToolCalls []ToolCall  `json:"toolCalls,omitempty"`
	Usage     *TokenUsage `json:"usage,omitempty"`
	CreatedAt time.Time   `json:"createdAt"`
}

// SendMessageRequest submits a user prompt and optional run overrides.
type SendMessageRequest struct {
	Content  string `json:"content"`
	ModelID  string `json:"modelId,omitempty"`
	MaxSteps int    `json:"maxSteps,omitempty"`
}

// CancelRunResponse reports the result of a run cancellation request.
type CancelRunResponse struct {
	SessionID string `json:"sessionId"`
	RunID     string `json:"runId"`
	Status    string `json:"status"`
}

// ToolCall records an invoked tool and its outcome or error.
type ToolCall struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	Args   map[string]any `json:"args"`
	Result map[string]any `json:"result,omitempty"`
	Error  string         `json:"error,omitempty"`
}

// TokenUsage reports token consumption for a message or agent run.
type TokenUsage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
	TotalTokens  int `json:"totalTokens,omitempty"`
}

// SSEEventType enumerates Server-Sent Event types emitted by appit-kernel.
type SSEEventType string

const (
	EventRunStarted SSEEventType = "run_started"
	EventDelta      SSEEventType = "delta"
	EventToolCall   SSEEventType = "tool_call"
	EventToolResult SSEEventType = "tool_result"
	EventDiff       SSEEventType = "diff"
	EventSnapshot   SSEEventType = "snapshot"
	EventDone       SSEEventType = "done"
	EventError      SSEEventType = "error"
)

// SSEEvent is the JSON envelope carried in each Server-Sent Event frame.
type SSEEvent struct {
	Event SSEEventType   `json:"event"`
	RunID string         `json:"runId"`
	Seq   int            `json:"seq,omitempty"`
	Data  map[string]any `json:"data"`
}

// EncodeSSE writes one SSEEvent formatted as an SSE frame to w.
func EncodeSSE(w io.Writer, ev SSEEvent) error {
	payload, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal sse event: %w", err)
	}
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Event, payload)
	return err
}

// DecodeSSE reads and decodes the next SSEEvent frame from r, skipping comment lines.
func DecodeSSE(r *bufio.Reader) (SSEEvent, error) {
	var evType string
	var data []string
	for {
		line, err := r.ReadString('\n')
		if err != nil && err != io.EOF {
			return SSEEvent{}, err
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if v, ok := strings.CutPrefix(trimmed, "event:"); ok {
			evType = strings.TrimSpace(v)
		} else if v, ok := strings.CutPrefix(trimmed, "data:"); ok {
			data = append(data, strings.TrimPrefix(v, " "))
		}
		if len(data) > 0 && (trimmed == "" || err == io.EOF) {
			var ev SSEEvent
			if jerr := json.Unmarshal([]byte(strings.Join(data, "\n")), &ev); jerr != nil {
				return SSEEvent{}, fmt.Errorf("decode sse payload: %w", jerr)
			}
			if ev.Event == "" && evType != "" {
				ev.Event = SSEEventType(evType)
			}
			return ev, nil
		}
		if err == io.EOF {
			return SSEEvent{}, io.EOF
		}
	}
}
