package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"ai-chat-server/internal/config"
	"ai-chat-server/internal/model"
	jwtpkg "ai-chat-server/internal/pkg/jwt"
	"ai-chat-server/internal/repository"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func newUserTestFixture(t *testing.T) (*AuthService, *repository.UserRepository, *gorm.DB, *jwtpkg.Manager) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", model.NewID())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err = db.AutoMigrate(&model.User{}, &model.Session{}, &model.Message{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	users := repository.NewUserRepository(db)
	tokens := jwtpkg.NewManager("unit-test-secret", time.Hour, 24*time.Hour)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	auth := NewAuthService(users, nil, tokens, config.Config{}, logger)
	return auth, users, db, tokens
}

func TestNormalizeEmailAndPasswordBytes(t *testing.T) {
	email, err := normalizeEmail("  User@Example.COM  ")
	if err != nil {
		t.Fatalf("normalize valid email: %v", err)
	}
	if email != "user@example.com" {
		t.Fatalf("unexpected normalized email: %s", email)
	}
	invalidEmails := []string{"", "not-an-email", "user@", "@example.com", "Name <user@example.com>", strings.Repeat("a", 65) + "@example.com"}
	for _, input := range invalidEmails {
		if _, err = normalizeEmail(input); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("normalizeEmail(%q) error = %v, want ErrInvalidParameter", input, err)
		}
	}

	validPasswords := []string{strings.Repeat("a", 8), strings.Repeat("a", 72), strings.Repeat("界", 24)}
	for _, password := range validPasswords {
		if err = validatePassword(password); err != nil {
			t.Errorf("validate valid %d-byte password: %v", len(password), err)
		}
	}
	invalidPasswords := []string{strings.Repeat("a", 7), strings.Repeat("a", 73), strings.Repeat("界", 25)}
	for _, password := range invalidPasswords {
		if err = validatePassword(password); !errors.Is(err, ErrInvalidParameter) {
			t.Errorf("validate invalid %d-byte password error = %v", len(password), err)
		}
	}
}

func TestEmailLoginRegistersAuthenticatesAndRejectsDisabledUser(t *testing.T) {
	auth, users, _, tokens := newUserTestFixture(t)
	ctx := context.Background()
	const password = "unit-test-password"

	registered, err := auth.EmailLogin(ctx, "  NewUser@Example.COM ", password)
	if err != nil {
		t.Fatalf("auto register: %v", err)
	}
	if registered.User.Email == nil || *registered.User.Email != "newuser@example.com" {
		t.Fatalf("registered email was not normalized: %+v", registered.User.Email)
	}
	if registered.User.Role != model.RoleUser || registered.User.Status != model.UserStatusEnabled {
		t.Fatalf("unexpected registered user role/status: %+v", registered.User)
	}
	if registered.User.PasswordHash == "" || registered.User.PasswordHash == password {
		t.Fatal("password was not securely hashed")
	}
	claims, err := tokens.ParseAccess(registered.Token)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}
	if claims.TokenVersion != 1 || claims.TokenVersion != registered.User.TokenVersion {
		t.Fatalf("unexpected token version: claims=%d user=%d", claims.TokenVersion, registered.User.TokenVersion)
	}
	serialized, err := json.Marshal(registered.User)
	if err != nil {
		t.Fatalf("serialize user: %v", err)
	}
	if strings.Contains(string(serialized), "passwordHash") || strings.Contains(string(serialized), "tokenVersion") {
		t.Fatalf("sensitive/internal fields leaked: %s", serialized)
	}

	loggedIn, err := auth.EmailLogin(ctx, "NEWUSER@example.com", password)
	if err != nil {
		t.Fatalf("login with normalized email: %v", err)
	}
	if loggedIn.User.ID != registered.User.ID {
		t.Fatal("normalized login created a duplicate user")
	}
	if _, err = auth.EmailLogin(ctx, "newuser@example.com", "wrong-password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("wrong password error = %v, want ErrUnauthorized", err)
	}

	disabled := model.UserStatusDisabled
	if err = users.UpdateRoleStatus(ctx, registered.User.ID, nil, &disabled); err != nil {
		t.Fatalf("disable user: %v", err)
	}
	if _, err = auth.EmailLogin(ctx, "newuser@example.com", password); !errors.Is(err, ErrForbidden) {
		t.Fatalf("disabled login error = %v, want ErrForbidden", err)
	}
}

func TestEnsureInitialAdminIsIdempotentAndDoesNotResetPassword(t *testing.T) {
	_, users, _, _ := newUserTestFixture(t)
	ctx := context.Background()
	const initialPassword = "initial-unit-password"
	if err := EnsureInitialAdmin(ctx, users, " Admin@Example.COM ", initialPassword); err != nil {
		t.Fatalf("initialize administrator: %v", err)
	}
	admin, err := users.GetByEmail(ctx, "admin@example.com")
	if err != nil {
		t.Fatalf("get initialized administrator: %v", err)
	}
	if admin.Role != model.RoleAdmin || admin.Status != model.UserStatusEnabled {
		t.Fatalf("unexpected administrator role/status: %+v", admin)
	}
	if err = bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(initialPassword)); err != nil {
		t.Fatalf("initial password hash does not match: %v", err)
	}

	replacementHash, err := hashPassword("changed-unit-password")
	if err != nil {
		t.Fatalf("hash replacement password: %v", err)
	}
	if err = users.UpdatePassword(ctx, admin.ID, replacementHash); err != nil {
		t.Fatalf("change administrator password: %v", err)
	}
	changed, err := users.GetByID(ctx, admin.ID)
	if err != nil {
		t.Fatalf("reload administrator: %v", err)
	}
	if err = EnsureInitialAdmin(ctx, users, "ADMIN@example.com", "another-initial-password"); err != nil {
		t.Fatalf("repeat administrator initialization: %v", err)
	}
	reloaded, err := users.GetByID(ctx, admin.ID)
	if err != nil {
		t.Fatalf("reload administrator after repeat initialization: %v", err)
	}
	if reloaded.PasswordHash != replacementHash || reloaded.TokenVersion != changed.TokenVersion {
		t.Fatal("repeat initialization reset the administrator credentials")
	}
	count, err := users.Count(ctx)
	if err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 1 {
		t.Fatalf("repeat initialization created %d users, want 1", count)
	}
}
