package router

import (
	"log/slog"
	"net/http"

	"ai-chat-server/internal/config"
	"ai-chat-server/internal/handler"
	"ai-chat-server/internal/middleware"
	jwtpkg "ai-chat-server/internal/pkg/jwt"
	"ai-chat-server/internal/pkg/response"
	"ai-chat-server/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Handlers struct {
	Auth         *handler.AuthHandler
	User         *handler.UserHandler
	Session      *handler.SessionHandler
	Chat         *handler.ChatHandler
	Agent        *handler.AgentHandler
	Admin        *handler.AdminHandler
	Analytics    *handler.AnalyticsHandler
	MCPLab       *handler.MCPLabHandler
	MCPDiscover  *handler.MCPDiscoverHandler
}

func New(
	cfg config.Config,
	logger *slog.Logger,
	cache *redis.Client,
	users *repository.UserRepository,
	tokens *jwtpkg.Manager,
	events middleware.EventRecorder,
	handlers Handlers,
) *gin.Engine {
	switch cfg.Server.Mode {
	case "release":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
	engine := gin.New()
	_ = engine.SetTrustedProxies(nil)
	engine.Use(middleware.Recovery(logger), middleware.AccessLogWithRecorder(events), middleware.CORS())
	engine.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "up"})
	})

	v1 := engine.Group("/api/v1")
	auth := v1.Group("/auth")
	{
		auth.POST("/email", handlers.Auth.EmailLogin)
		auth.POST("/sms/send", handlers.Auth.SendSMS)
		auth.POST("/sms/login", handlers.Auth.SMSLogin)
		auth.POST("/wechat", handlers.Auth.WeChatLogin)
	}

	protected := v1.Group("")
	protected.Use(middleware.Auth(users, tokens))
	{
		protected.GET("/user/profile", handlers.User.Profile)
		protected.PUT("/user/profile", handlers.User.UpdateProfile)

		protected.GET("/sessions", handlers.Session.List)
		protected.POST("/sessions", handlers.Session.Create)
		protected.PATCH("/sessions/:id", handlers.Session.Update)
		protected.DELETE("/sessions/:id", handlers.Session.Delete)
		protected.GET("/sessions/:id/messages", handlers.Session.Messages)

		protected.POST("/chat/completions", middleware.ChatRateLimit(cache, cfg.RateLimit.ChatPerMinute), handlers.Chat.Completions)
		protected.GET("/agents", handlers.Agent.List)
		protected.POST("/tools/mcp-dispatch", handlers.MCPLab.Dispatch)
		protected.POST("/tools/mcp-discover", handlers.MCPDiscover.Discover)
	}

	admin := protected.Group("/admin", middleware.AdminOnly())
	{
		admin.GET("/models", handlers.Admin.ListModels)
		admin.POST("/models", handlers.Admin.CreateModel)
		admin.PUT("/models/:id", handlers.Admin.UpdateModel)
		admin.DELETE("/models/:id", handlers.Admin.DeleteModel)

		admin.GET("/agents", handlers.Agent.AdminList)
		admin.POST("/agents", handlers.Agent.Create)
		admin.PUT("/agents/:id", handlers.Agent.Update)
		admin.DELETE("/agents/:id", handlers.Agent.Delete)

		admin.GET("/tools", handlers.Admin.ListTools)
		admin.POST("/tools", handlers.Admin.CreateTool)
		admin.PUT("/tools/:id", handlers.Admin.UpdateTool)
		admin.DELETE("/tools/:id", handlers.Admin.DeleteTool)

		admin.GET("/users", handlers.Admin.ListUsers)
		admin.POST("/users", handlers.Admin.CreateUser)
		admin.PATCH("/users/:id", handlers.Admin.UpdateUser)
		admin.PUT("/users/:id/password", handlers.Admin.UpdateUserPassword)
		admin.DELETE("/users/:id", handlers.Admin.DeleteUser)
		admin.GET("/stats", handlers.Admin.Stats)

		admin.GET("/overview", handlers.Analytics.GetOverview)
		admin.GET("/events", handlers.Analytics.GetEvents)
	}

	engine.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "接口不存在")
	})
	return engine
}
