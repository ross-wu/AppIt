package protocol

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSessionDTOsJSONRoundTrip(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	roundTrip(t, Session{ID: "ses_1", AppID: "app_1", ModelID: "gemini-2.5-pro", Title: "Demo", Status: SessionIdle, CreatedAt: now, UpdatedAt: now})
	roundTrip(t, CreateSessionRequest{AppID: "app_1", ModelID: "gemini-2.5-pro", Title: "Demo"})
	roundTrip(t, Message{
		ID: "msg_1", SessionID: "ses_1", Role: RoleAssistant, Content: "Updated", CreatedAt: now,
		ToolCalls: []ToolCall{{ID: "tc_1", Name: "write_file", Args: map[string]any{"path": "index.html"}, Result: map[string]any{"ok": true}}},
		Usage:     &TokenUsage{InputTokens: 10, OutputTokens: 20, TotalTokens: 30},
	})
	roundTrip(t, SendMessageRequest{Content: "Add a dark toggle", ModelID: "gemini-2.5-pro", MaxSteps: 8})
	roundTrip(t, CancelRunResponse{SessionID: "ses_1", RunID: "run_1", Status: "cancelling"})
	roundTrip(t, SSEEvent{Event: EventDelta, RunID: "run_1", Seq: 1, Data: map[string]any{"text": "hi"}})
}

func TestSSEEncodeDecode(t *testing.T) {
	want := []SSEEvent{
		{Event: EventRunStarted, RunID: "run_1", Seq: 0, Data: map[string]any{"model": "gemini-2.5-pro"}},
		{Event: EventDelta, RunID: "run_1", Seq: 1, Data: map[string]any{"text": "hello"}},
		{Event: EventDone, RunID: "run_1", Seq: 2, Data: map[string]any{"status": "ok"}},
	}
	var buf bytes.Buffer
	buf.WriteString(": keepalive\n\n")
	for _, ev := range want {
		if err := EncodeSSE(&buf, ev); err != nil {
			t.Fatalf("EncodeSSE: %v", err)
		}
	}
	r := bufio.NewReader(&buf)
	for i, w := range want {
		if got, err := DecodeSSE(r); err != nil || !reflect.DeepEqual(got, w) {
			t.Fatalf("event[%d] got=%+v err=%v want=%+v", i, got, err, w)
		}
	}
	if _, err := DecodeSSE(r); !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
	if _, err := DecodeSSE(bufio.NewReader(strings.NewReader("event: delta\ndata: {bad}\n\n"))); err == nil {
		t.Fatal("expected error for malformed SSE JSON")
	}
}
