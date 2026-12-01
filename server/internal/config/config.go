package config

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	MySQL     MySQLConfig     `mapstructure:"mysql"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	LLM       LLMConfig       `mapstructure:"llm"`
	SMS       SMSConfig       `mapstructure:"sms"`
	Admin     AdminConfig     `mapstructure:"admin"`
	WeChat    WeChatConfig    `mapstructure:"wechat"`
	RateLimit RateLimitConfig `mapstructure:"rateLimit"`
	Log       LogConfig       `mapstructure:"log"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type MySQLConfig struct {
	DSN             string        `mapstructure:"dsn"`
	MaxOpenConns    int           `mapstructure:"maxOpenConns"`
	MaxIdleConns    int           `mapstructure:"maxIdleConns"`
	ConnMaxLifetime time.Duration `mapstructure:"connMaxLifetime"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret        string        `mapstructure:"secret"`
	Expire        time.Duration `mapstructure:"expire"`
	RefreshExpire time.Duration `mapstructure:"refreshExpire"`
}

type LLMConfig struct {
	Timeout       time.Duration `mapstructure:"timeout"`
	ContextWindow int           `mapstructure:"contextWindow"`
	Singleflight  bool          `mapstructure:"singleflight"`
}

type SMSConfig struct {
	DebugCode string `mapstructure:"debugCode"`
	Provider  string `mapstructure:"provider"`
}

type AdminConfig struct {
	Phones          []string `mapstructure:"phones"`
	Email           string   `mapstructure:"email"`
	InitialPassword string   `mapstructure:"initialPassword"`
}

type WeChatConfig struct {
	AppID  string `mapstructure:"appid"`
	Secret string `mapstructure:"secret"`
	Mock   bool   `mapstructure:"mock"`
}

type RateLimitConfig struct {
	ChatPerMinute int `mapstructure:"chatPerMinute"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetEnvPrefix("AI_CHAT")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.AllowEmptyEnv(true)
	if err := v.BindEnv("admin.email", "ADMIN_EMAIL"); err != nil {
		return nil, fmt.Errorf("bind ADMIN_EMAIL: %w", err)
	}
	if err := v.BindEnv("admin.initialPassword", "ADMIN_INITIAL_PASSWORD"); err != nil {
		return nil, fmt.Errorf("bind ADMIN_INITIAL_PASSWORD: %w", err)
	}
	setDefaults(v)
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.mode", "debug")
	v.SetDefault("mysql.dsn", "root:root@tcp(127.0.0.1:3306)/ai_chat?charset=utf8mb4&parseTime=True&loc=Local")
	v.SetDefault("mysql.maxOpenConns", 100)
	v.SetDefault("mysql.maxIdleConns", 20)
	v.SetDefault("mysql.connMaxLifetime", time.Hour)
	v.SetDefault("redis.addr", "127.0.0.1:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("jwt.secret", "local-development-secret-change-in-production")
	v.SetDefault("jwt.expire", 24*time.Hour)
	v.SetDefault("jwt.refreshExpire", 7*24*time.Hour)
	v.SetDefault("llm.timeout", 120*time.Second)
	v.SetDefault("llm.contextWindow", 20)
	v.SetDefault("llm.singleflight", true)
	v.SetDefault("sms.debugCode", "123456")
	v.SetDefault("sms.provider", "log")
	v.SetDefault("admin.phones", []string{"13800138000"})
	v.SetDefault("wechat.appid", "")
	v.SetDefault("wechat.secret", "")
	v.SetDefault("wechat.mock", true)
	v.SetDefault("rateLimit.chatPerMinute", 20)
	v.SetDefault("log.level", "info")
}

func (c *Config) validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server.port")
	}
	if c.MySQL.DSN == "" || c.Redis.Addr == "" || c.JWT.Secret == "" {
		return fmt.Errorf("mysql.dsn, redis.addr and jwt.secret are required")
	}
	if c.JWT.Expire <= 0 || c.JWT.RefreshExpire <= 0 {
		return fmt.Errorf("jwt expiration must be positive")
	}
	if c.LLM.Timeout <= 0 || c.LLM.ContextWindow <= 0 {
		return fmt.Errorf("llm timeout and contextWindow must be positive")
	}
	if c.RateLimit.ChatPerMinute <= 0 {
		return fmt.Errorf("rateLimit.chatPerMinute must be positive")
	}
	if c.MySQL.MaxOpenConns <= 0 || c.MySQL.MaxIdleConns < 0 {
		return fmt.Errorf("invalid mysql connection pool settings")
	}
	c.Admin.Email = strings.ToLower(strings.TrimSpace(c.Admin.Email))
	if c.Admin.Email == "" {
		return fmt.Errorf("ADMIN_EMAIL is required")
	}
	if !validAdminEmail(c.Admin.Email) {
		return fmt.Errorf("ADMIN_EMAIL is invalid")
	}
	if c.Admin.InitialPassword == "" {
		return fmt.Errorf("ADMIN_INITIAL_PASSWORD is required")
	}
	if len(c.Admin.InitialPassword) < 8 || len(c.Admin.InitialPassword) > 72 {
		return fmt.Errorf("ADMIN_INITIAL_PASSWORD must be 8-72 bytes")
	}
	return nil
}

func validAdminEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return false
	}
	at := strings.LastIndexByte(email, '@')
	return at > 0 && at <= 64 && at < len(email)-1
}
