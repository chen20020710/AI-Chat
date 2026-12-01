package sse

import (
	"encoding/json"
	"fmt"
	"net/http"

	"ai-chat-server/internal/model"
)

type Event struct {
	Type       string                  `json:"type"`
	Content    string                  `json:"content,omitempty"`
	MessageID  string                  `json:"messageId,omitempty"`
	Message    string                  `json:"message,omitempty"`
	V          int                     `json:"v,omitempty"`
	RunID      string                  `json:"runId,omitempty"`
	Seq        uint64                  `json:"seq,omitempty"`
	OutputMode string                  `json:"outputMode,omitempty"`
	Complexity string                  `json:"complexity,omitempty"`
	Decision   string                  `json:"decision,omitempty"`
	Step       *model.ExecutionStep    `json:"step,omitempty"`
	Execution  *model.ExecutionSummary `json:"execution,omitempty"`
}

type Writer struct {
	writer  http.ResponseWriter
	flusher http.Flusher
}

func NewWriter(writer http.ResponseWriter) (*Writer, error) {
	flusher, ok := writer.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("response writer does not support flushing")
	}
	header := writer.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	return &Writer{writer: writer, flusher: flusher}, nil
}

func (w *Writer) Write(event Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal sse event: %w", err)
	}
	if _, err = fmt.Fprintf(w.writer, "data: %s\n\n", payload); err != nil {
		return err
	}
	w.flusher.Flush()
	return nil
}
