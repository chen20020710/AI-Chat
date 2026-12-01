package middleware

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-chat-server/internal/model"
	"github.com/gin-gonic/gin"
)

type accessLogRecorderStub struct {
	events []model.RequestEvent
	err    error
}

func (f *accessLogRecorderStub) Record(ctx context.Context, event *model.RequestEvent) error {
	f.events = append(f.events, *event)
	return f.err
}

func TestAccessLogWithRecorderRecordsOnlyAuthenticatedAPIRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer slog.SetDefault(previousLogger)
	recorder := &accessLogRecorderStub{}
	router := gin.New()
	router.Use(AccessLogWithRecorder(recorder))
	router.PATCH("/api/v1/sessions/:id", func(c *gin.Context) {
		c.Set(UserIDKey, "user-1")
		c.Status(http.StatusNoContent)
	})
	router.GET("/api/v1/agents", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	router.GET("/healthz", func(c *gin.Context) {
		c.Set(UserIDKey, "user-1")
		c.Status(http.StatusOK)
	})

	request := httptest.NewRequest(http.MethodPatch, "/api/v1/sessions/raw-id?token=not-recorded", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("unexpected response status: %d", response.Code)
	}
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/agents", nil))
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if len(recorder.events) != 1 {
		t.Fatalf("expected one authenticated API event, got %d", len(recorder.events))
	}
	event := recorder.events[0]
	if event.Kind != model.EventKindHTTP || event.UserID == nil || *event.UserID != "user-1" {
		t.Fatalf("unexpected event identity: %+v", event)
	}
	if event.Route != "/api/v1/sessions/:id" || event.Module != "session" || event.Action != "update" {
		t.Fatalf("unexpected route metadata: %+v", event)
	}
	if event.StatusCode != http.StatusNoContent || event.Method != http.MethodPatch {
		t.Fatalf("unexpected response metadata: %+v", event)
	}
}

func TestAccessLogWithRecorderFailureDoesNotChangeResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	defer slog.SetDefault(previousLogger)
	recorder := &accessLogRecorderStub{err: errors.New("recorder unavailable")}
	router := gin.New()
	router.Use(AccessLogWithRecorder(recorder))
	router.POST("/api/v1/chat/completions", func(c *gin.Context) {
		c.Set(UserIDKey, "user-1")
		c.Status(http.StatusCreated)
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/chat/completions", nil))
	if response.Code != http.StatusCreated {
		t.Fatalf("recorder failure changed response status: %d", response.Code)
	}
	if len(recorder.events) != 1 || recorder.events[0].Action != "completion" {
		t.Fatalf("unexpected chat event: %+v", recorder.events)
	}
}
