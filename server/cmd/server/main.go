package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ai-chat-server/internal/config"
	"ai-chat-server/internal/handler"
	"ai-chat-server/internal/model"
	jwtpkg "ai-chat-server/internal/pkg/jwt"
	"ai-chat-server/internal/pkg/llm"
	"ai-chat-server/internal/repository"
	"ai-chat-server/internal/router"
	"ai-chat-server/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config/config.yaml"
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	logger := newLogger(cfg.Log.Level)
	slog.SetDefault(logger)

	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return fmt.Errorf("connect mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get mysql connection pool: %w", err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.MySQL.ConnMaxLifetime)
	if err = sqlDB.Ping(); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}
	if err = db.AutoMigrate(
		&model.User{},
		&model.ModelConfig{},
		&model.ToolPlugin{},
		&model.Agent{},
		&model.Session{},
		&model.Message{},
		&model.RequestEvent{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	users := repository.NewUserRepository(db)
	adminCtx, adminCancel := context.WithTimeout(context.Background(), 10*time.Second)
	err = service.EnsureInitialAdmin(adminCtx, users, cfg.Admin.Email, cfg.Admin.InitialPassword)
	adminCancel()
	if err != nil {
		return fmt.Errorf("initialize administrator: %w", err)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer redisClient.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err = redisClient.Ping(ctx).Err(); err != nil {
		cancel()
		return fmt.Errorf("ping redis: %w", err)
	}
	cancel()

	sessions := repository.NewSessionRepository(db)
	messages := repository.NewMessageRepository(db)
	agents := repository.NewAgentRepository(db)
	models := repository.NewModelRepository(db)
	tools := repository.NewToolRepository(db)
	events := repository.NewEventRepository(db)
	if err = repository.SeedDemo(context.Background(), models, agents, os.Getenv("DEEPSEEK_API_KEY")); err != nil {
		return err
	}

	tokenManager := jwtpkg.NewManager(cfg.JWT.Secret, cfg.JWT.Expire, cfg.JWT.RefreshExpire)
	llmClient := llm.NewClient(cfg.LLM.Timeout)
	authService := service.NewAuthService(users, redisClient, tokenManager, *cfg, logger)
	userService := service.NewUserService(users)
	agentService := service.NewAgentService(agents, models, tools, redisClient, logger)
	sessionService := service.NewSessionService(sessions, messages, agents)
	adminService := service.NewAdminService(users, sessions, messages, models, tools, agentService)
	chatService := service.NewChatService(sessions, messages, agentService, llmClient, cfg.LLM.ContextWindow, cfg.LLM.Singleflight, logger)
	chatService.SetToolRuntime(service.NewToolRuntime(tools))
	chatService.SetToolRepo(tools)
	chatService.SetEventRecorder(events)
	analyticsService := service.NewAnalyticsService(events)

	handlers := router.Handlers{
		Auth:      handler.NewAuthHandler(authService),
		User:      handler.NewUserHandler(userService),
		Session:   handler.NewSessionHandler(sessionService),
		Chat:      handler.NewChatHandler(chatService, logger),
		Agent:     handler.NewAgentHandler(agentService),
		Admin:     handler.NewAdminHandler(adminService),
		Analytics: handler.NewAnalyticsHandler(analyticsService),
		MCPLab:    handler.NewMCPLabHandler(chatService, logger),
		MCPDiscover: handler.NewMCPDiscoverHandler(chatService, logger),
	}
	engine := router.New(*cfg, logger, redisClient, users, tokenManager, events, handlers)
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      0,
		IdleTimeout:       120 * time.Second,
	}

	errorChannel := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", server.Addr)
		errorChannel <- server.ListenAndServe()
	}()
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalChannel)

	select {
	case err = <-errorChannel:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve http: %w", err)
		}
		return nil
	case received := <-signalChannel:
		logger.Info("shutdown signal received", "signal", received.String())
	}
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err = server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return nil
}

func newLogger(levelName string) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(levelName)); err != nil {
		level = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
}
