package repository

import (
	"context"
	"errors"
	"testing"

	"ai-chat-server/internal/model"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func newSessionDeleteTestRepository(t *testing.T) (*SessionRepository, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.Session{}, &model.Message{}, &model.RequestEvent{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return NewSessionRepository(db), db
}

func createSessionDeleteFixture(t *testing.T, db *gorm.DB, sessionID, userID string) {
	t.Helper()
	session := model.Session{ID: sessionID, AgentID: "agent-1", UserID: userID, Title: "待删除"}
	if err := db.Create(&session).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	message := model.Message{
		ID: "message-" + sessionID, SessionID: sessionID,
		Role: model.MessageRoleUser, Content: "保留检查",
	}
	if err := db.Create(&message).Error; err != nil {
		t.Fatalf("create message: %v", err)
	}
	event := model.RequestEvent{
		ID: "event-" + sessionID, SessionID: sessionID,
		Kind: model.EventKindLLM, Action: "completion", StatusCode: 200,
	}
	if err := db.Create(&event).Error; err != nil {
		t.Fatalf("create request event: %v", err)
	}
}

func TestSessionDeleteWithMessagesChecksOwnerBeforeDeleting(t *testing.T) {
	t.Run("owner deletes session and messages but preserves request events", func(t *testing.T) {
		repository, db := newSessionDeleteTestRepository(t)
		createSessionDeleteFixture(t, db, "session-owned", "user-owner")
		createSessionDeleteFixture(t, db, "session-other", "user-other")

		if err := repository.DeleteWithMessages(context.Background(), "session-owned", "user-owner"); err != nil {
			t.Fatalf("delete owned session: %v", err)
		}
		var sessionCount, messageCount, eventCount int64
		if err := db.Model(&model.Session{}).Where("id = ?", "session-owned").Count(&sessionCount).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&model.Message{}).Where("session_id = ?", "session-owned").Count(&messageCount).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&model.RequestEvent{}).Where("session_id = ?", "session-owned").Count(&eventCount).Error; err != nil {
			t.Fatal(err)
		}
		if sessionCount != 0 || messageCount != 0 || eventCount != 1 {
			t.Fatalf("unexpected owned delete counts: sessions=%d messages=%d events=%d", sessionCount, messageCount, eventCount)
		}
		var otherMessages int64
		if err := db.Model(&model.Message{}).Where("session_id = ?", "session-other").Count(&otherMessages).Error; err != nil {
			t.Fatal(err)
		}
		if otherMessages != 1 {
			t.Fatalf("unrelated session messages were deleted: %d", otherMessages)
		}
	})

	t.Run("non owner deletes nothing", func(t *testing.T) {
		repository, db := newSessionDeleteTestRepository(t)
		createSessionDeleteFixture(t, db, "session-owned", "user-owner")

		err := repository.DeleteWithMessages(context.Background(), "session-owned", "user-other")
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("non-owner delete error = %v, want record not found", err)
		}
		var sessionCount, messageCount, eventCount int64
		if err := db.Model(&model.Session{}).Where("id = ?", "session-owned").Count(&sessionCount).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&model.Message{}).Where("session_id = ?", "session-owned").Count(&messageCount).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&model.RequestEvent{}).Where("session_id = ?", "session-owned").Count(&eventCount).Error; err != nil {
			t.Fatal(err)
		}
		if sessionCount != 1 || messageCount != 1 || eventCount != 1 {
			t.Fatalf("non-owner delete changed data: sessions=%d messages=%d events=%d", sessionCount, messageCount, eventCount)
		}
	})
}

func TestSessionDeleteWithMessagesRollsBackWhenSessionDeleteFails(t *testing.T) {
	repository, db := newSessionDeleteTestRepository(t)
	createSessionDeleteFixture(t, db, "session-owned", "user-owner")
	if err := db.Exec(`CREATE TRIGGER reject_session_delete BEFORE DELETE ON sessions
		WHEN OLD.id = 'session-owned' BEGIN SELECT RAISE(FAIL, 'forced delete failure'); END`).Error; err != nil {
		t.Fatalf("create rollback trigger: %v", err)
	}

	if err := repository.DeleteWithMessages(context.Background(), "session-owned", "user-owner"); err == nil {
		t.Fatal("expected forced session delete failure")
	}
	var sessionCount, messageCount, eventCount int64
	if err := db.Model(&model.Session{}).Where("id = ?", "session-owned").Count(&sessionCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.Message{}).Where("session_id = ?", "session-owned").Count(&messageCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.RequestEvent{}).Where("session_id = ?", "session-owned").Count(&eventCount).Error; err != nil {
		t.Fatal(err)
	}
	if sessionCount != 1 || messageCount != 1 || eventCount != 1 {
		t.Fatalf("transaction did not roll back: sessions=%d messages=%d events=%d", sessionCount, messageCount, eventCount)
	}
}
