package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-chat-server/internal/middleware"
	"ai-chat-server/internal/model"
	"ai-chat-server/internal/repository"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type testRequestEvent struct {
	ID       uint `gorm:"primaryKey"`
	UserID   *string
	UserName *string
}

func (testRequestEvent) TableName() string {
	return "request_events"
}

func newAdminTestService(t *testing.T) (*AdminService, *AuthService, *repository.UserRepository, *gorm.DB) {
	t.Helper()
	auth, users, db, _ := newUserTestFixture(t)
	admin := NewAdminService(
		users,
		repository.NewSessionRepository(db),
		repository.NewMessageRepository(db),
		nil,
		nil,
		nil,
	)
	return admin, auth, users, db
}

func createTestUser(t *testing.T, users *repository.UserRepository, email, role string, status int) *model.User {
	t.Helper()
	user := &model.User{Nickname: email, Email: &email, Role: role, Status: status}
	if err := users.Create(context.Background(), user); err != nil {
		t.Fatalf("create test user %s: %v", email, err)
	}
	return user
}

func TestAdminUpdateUserAllowsOtherAdminsButProtectsSelf(t *testing.T) {
	admin, _, users, _ := newAdminTestService(t)
	ctx := context.Background()
	actor := createTestUser(t, users, "actor@example.com", model.RoleAdmin, model.UserStatusEnabled)
	other := createTestUser(t, users, "other@example.com", model.RoleAdmin, model.UserStatusEnabled)
	disabled := model.UserStatusDisabled
	enabled := model.UserStatusEnabled
	userRole := model.RoleUser

	if _, err := admin.UpdateUser(ctx, actor.ID, actor.ID, nil, &disabled); !errors.Is(err, ErrForbidden) {
		t.Fatalf("self disable error = %v, want ErrForbidden", err)
	}
	if _, err := admin.UpdateUser(ctx, actor.ID, actor.ID, &userRole, nil); !errors.Is(err, ErrForbidden) {
		t.Fatalf("self demotion error = %v, want ErrForbidden", err)
	}
	if _, err := admin.UpdateUser(ctx, actor.ID, other.ID, nil, &disabled); err != nil {
		t.Fatalf("disable another administrator: %v", err)
	}
	if _, err := admin.UpdateUser(ctx, actor.ID, other.ID, &userRole, &enabled); err != nil {
		t.Fatalf("demote another administrator: %v", err)
	}
	updated, err := users.GetByID(ctx, other.ID)
	if err != nil {
		t.Fatalf("reload managed administrator: %v", err)
	}
	if updated.Role != model.RoleUser || updated.Status != model.UserStatusEnabled {
		t.Fatalf("administrator update not applied: %+v", updated)
	}
}

func TestAdminLastEnabledAdminAndSelfDeleteProtection(t *testing.T) {
	admin, _, users, _ := newAdminTestService(t)
	ctx := context.Background()
	actor := createTestUser(t, users, "disabled-actor@example.com", model.RoleAdmin, model.UserStatusEnabled)
	lastAdmin := createTestUser(t, users, "last-admin@example.com", model.RoleAdmin, model.UserStatusEnabled)
	disabled := model.UserStatusDisabled
	if err := users.UpdateRoleStatus(ctx, actor.ID, nil, &disabled); err != nil {
		t.Fatalf("disable actor: %v", err)
	}
	userRole := model.RoleUser

	if _, err := admin.UpdateUser(ctx, actor.ID, lastAdmin.ID, nil, &disabled); !errors.Is(err, ErrConflict) {
		t.Fatalf("disable last administrator error = %v, want ErrConflict", err)
	}
	if _, err := admin.UpdateUser(ctx, actor.ID, lastAdmin.ID, &userRole, nil); !errors.Is(err, ErrConflict) {
		t.Fatalf("demote last administrator error = %v, want ErrConflict", err)
	}
	if err := admin.DeleteUser(ctx, actor.ID, lastAdmin.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("delete last administrator error = %v, want ErrConflict", err)
	}
	if err := admin.DeleteUser(ctx, actor.ID, actor.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("self delete error = %v, want ErrForbidden", err)
	}
	if err := admin.DeleteUser(ctx, actor.ID, "missing-user-id"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete missing user error = %v, want ErrNotFound", err)
	}
	if _, err := users.GetByID(ctx, lastAdmin.ID); err != nil {
		t.Fatalf("last administrator was modified or deleted: %v", err)
	}
}

func TestAdminPasswordChangeInvalidatesOldToken(t *testing.T) {
	admin, auth, users, _ := newAdminTestService(t)
	actor := createTestUser(t, users, "password-actor@example.com", model.RoleAdmin, model.UserStatusEnabled)
	registered, err := auth.EmailLogin(context.Background(), "password-target@example.com", "old-unit-password")
	if err != nil {
		t.Fatalf("register password target: %v", err)
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/protected", middleware.Auth(users, auth.jwt), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	requestWithToken := func(token string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/protected", nil)
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		return response
	}
	if response := requestWithToken(registered.Token); response.Code != http.StatusNoContent {
		t.Fatalf("valid old token status = %d, want %d", response.Code, http.StatusNoContent)
	}

	updated, err := admin.UpdateUserPassword(context.Background(), actor.ID, registered.User.ID, "new-unit-password")
	if err != nil {
		t.Fatalf("update user password: %v", err)
	}
	if updated.TokenVersion != registered.User.TokenVersion+1 {
		t.Fatalf("token version = %d, want %d", updated.TokenVersion, registered.User.TokenVersion+1)
	}
	if response := requestWithToken(registered.Token); response.Code != http.StatusUnauthorized {
		t.Fatalf("old token status after password change = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if _, err = auth.EmailLogin(context.Background(), "password-target@example.com", "old-unit-password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("old password login error = %v, want ErrUnauthorized", err)
	}
	newLogin, err := auth.EmailLogin(context.Background(), "password-target@example.com", "new-unit-password")
	if err != nil {
		t.Fatalf("new password login: %v", err)
	}
	if response := requestWithToken(newLogin.Token); response.Code != http.StatusNoContent {
		t.Fatalf("new token status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

func TestAdminDeleteUserCascadesAndAnonymizesEvents(t *testing.T) {
	admin, _, users, db := newAdminTestService(t)
	ctx := context.Background()
	if err := db.AutoMigrate(&testRequestEvent{}); err != nil {
		t.Fatalf("migrate test events: %v", err)
	}
	actor := createTestUser(t, users, "delete-actor@example.com", model.RoleAdmin, model.UserStatusEnabled)
	target := createTestUser(t, users, "delete-target@example.com", model.RoleUser, model.UserStatusEnabled)
	other := createTestUser(t, users, "delete-other@example.com", model.RoleUser, model.UserStatusEnabled)
	sessions := repository.NewSessionRepository(db)
	messages := repository.NewMessageRepository(db)
	createSessionWithMessage := func(userID, title string) *model.Session {
		t.Helper()
		session := &model.Session{Title: title, AgentID: "test-agent", UserID: userID}
		if err := sessions.Create(ctx, session); err != nil {
			t.Fatalf("create session: %v", err)
		}
		message := &model.Message{SessionID: session.ID, Role: model.MessageRoleUser, Content: "test", Status: model.MessageStatusDone}
		if err := messages.Create(ctx, message); err != nil {
			t.Fatalf("create message: %v", err)
		}
		return session
	}
	targetSessionOne := createSessionWithMessage(target.ID, "target one")
	targetSessionTwo := createSessionWithMessage(target.ID, "target two")
	otherSession := createSessionWithMessage(other.ID, "other")
	targetID, targetName := target.ID, target.Nickname
	otherID, otherName := other.ID, other.Nickname
	targetEvent := &testRequestEvent{UserID: &targetID, UserName: &targetName}
	otherEvent := &testRequestEvent{UserID: &otherID, UserName: &otherName}
	if err := db.Create(targetEvent).Error; err != nil {
		t.Fatalf("create target event: %v", err)
	}
	if err := db.Create(otherEvent).Error; err != nil {
		t.Fatalf("create other event: %v", err)
	}
	admin.SetEventAnonymizer(func(_ context.Context, tx *gorm.DB, userID string) error {
		return tx.Exec("UPDATE request_events SET user_id = NULL, user_name = NULL WHERE user_id = ?", userID).Error
	})

	if err := admin.DeleteUser(ctx, actor.ID, target.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := users.GetByID(ctx, target.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("deleted user lookup error = %v, want gorm.ErrRecordNotFound", err)
	}
	var messageCount int64
	if err := db.Model(&model.Message{}).Where("session_id IN ?", []string{targetSessionOne.ID, targetSessionTwo.ID}).Count(&messageCount).Error; err != nil {
		t.Fatalf("count target messages: %v", err)
	}
	if messageCount != 0 {
		t.Fatalf("target messages remaining = %d, want 0", messageCount)
	}
	var sessionCount int64
	if err := db.Model(&model.Session{}).Where("user_id = ?", target.ID).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count target sessions: %v", err)
	}
	if sessionCount != 0 {
		t.Fatalf("target sessions remaining = %d, want 0", sessionCount)
	}
	if err := db.Model(&model.Message{}).Where("session_id = ?", otherSession.ID).Count(&messageCount).Error; err != nil {
		t.Fatalf("count other messages: %v", err)
	}
	if messageCount != 1 {
		t.Fatalf("other user's messages = %d, want 1", messageCount)
	}
	var anonymized testRequestEvent
	if err := db.First(&anonymized, targetEvent.ID).Error; err != nil {
		t.Fatalf("reload anonymized event: %v", err)
	}
	if anonymized.UserID != nil || anonymized.UserName != nil {
		t.Fatalf("event was not anonymized: %+v", anonymized)
	}
	var untouched testRequestEvent
	if err := db.First(&untouched, otherEvent.ID).Error; err != nil {
		t.Fatalf("reload other event: %v", err)
	}
	if untouched.UserID == nil || *untouched.UserID != other.ID || untouched.UserName == nil || *untouched.UserName != other.Nickname {
		t.Fatalf("other user's event was changed: %+v", untouched)
	}
}

func TestAdminDeleteUserRollsBackWhenAnonymizationFails(t *testing.T) {
	admin, _, users, db := newAdminTestService(t)
	ctx := context.Background()
	actor := createTestUser(t, users, "rollback-actor@example.com", model.RoleAdmin, model.UserStatusEnabled)
	target := createTestUser(t, users, "rollback-target@example.com", model.RoleUser, model.UserStatusEnabled)
	session := &model.Session{Title: "rollback", AgentID: "test-agent", UserID: target.ID}
	if err := repository.NewSessionRepository(db).Create(ctx, session); err != nil {
		t.Fatalf("create rollback session: %v", err)
	}
	admin.SetEventAnonymizer(func(context.Context, *gorm.DB, string) error {
		return errors.New("test anonymization failure")
	})
	if err := admin.DeleteUser(ctx, actor.ID, target.ID); err == nil {
		t.Fatal("delete succeeded despite anonymization failure")
	}
	if _, err := users.GetByID(ctx, target.ID); err != nil {
		t.Fatalf("user deletion was not rolled back: %v", err)
	}
	var sessionCount int64
	if err := db.Model(&model.Session{}).Where("user_id = ?", target.ID).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count rollback sessions: %v", err)
	}
	if sessionCount != 1 {
		t.Fatalf("session deletion was not rolled back, count = %d", sessionCount)
	}
}

func TestAdminListUsersSearchesEmail(t *testing.T) {
	admin, _, users, _ := newAdminTestService(t)
	target := createTestUser(t, users, "search-target@example.com", model.RoleUser, model.UserStatusEnabled)
	createTestUser(t, users, "unrelated@example.com", model.RoleUser, model.UserStatusEnabled)
	list, total, err := admin.ListUsers(context.Background(), "search-target@example.com", 1, 20)
	if err != nil {
		t.Fatalf("search users by email: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].ID != target.ID {
		t.Fatalf("unexpected email search result: total=%d list=%+v", total, list)
	}
}
