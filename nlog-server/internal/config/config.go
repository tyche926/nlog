// Package config 负责加载应用配置。
// 配置来源优先级：环境变量 > .env 文件 > 默认值（Viper AutomaticEnv）。
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	AppPort  string
	AppEnv   string // development / production
	LogLevel string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	JWTSecret        string
	JWTAccessExpire  time.Duration
	JWTRefreshExpire time.Duration

	CORSOrigins []string

	ExportDir           string        // 导出文件落盘目录
	ExportSyncThreshold int           // 同步导出阈值，超过则创建异步任务
	ExportMaxCount      int           // 单次批量导出上限
	ExportExpireHours   int           // 导出文件下载有效期（小时）
	ChromeBin           string        // PDF 导出依赖的无头浏览器路径
}

// Load 加载配置。显式传入 envFilePath 为空时尝试读取工作目录下的 .env。
func Load(envFilePath string) (*Config, error) {
	if envFilePath != "" {
		_ = godotenv.Load(envFilePath)
	} else {
		_ = godotenv.Load()
	}

	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	c := &Config{
		AppPort:  v.GetString("app.port"),
		AppEnv:   v.GetString("app.env"),
		LogLevel: v.GetString("app.log_level"),

		DBHost:     v.GetString("db.host"),
		DBPort:     v.GetString("db.port"),
		DBUser:     v.GetString("db.user"),
		DBPassword: v.GetString("db.password"),
		DBName:     v.GetString("db.name"),

		RedisHost:     v.GetString("redis.host"),
		RedisPort:     v.GetString("redis.port"),
		RedisPassword: v.GetString("redis.password"),

		JWTSecret:        v.GetString("jwt.secret"),
		JWTAccessExpire:  v.GetDuration("jwt.access_expire"),
		JWTRefreshExpire: v.GetDuration("jwt.refresh_expire"),

		CORSOrigins: splitAndTrim(v.GetString("cors.origins")),

		ExportDir:           v.GetString("export.dir"),
		ExportSyncThreshold: v.GetInt("export.sync_threshold"),
		ExportMaxCount:      v.GetInt("export.max_count"),
		ExportExpireHours:   v.GetInt("export.expire_hours"),
		ChromeBin:           v.GetString("export.chrome_bin"),
	}

	if c.JWTSecret == "" || c.JWTSecret == "your-jwt-secret-key-change-in-production" {
		if c.IsProd() {
			return nil, fmt.Errorf("生产环境必须配置 JWT_SECRET")
		}
	}
	return c, nil
}

// DSN 返回 MySQL 连接串。
func (c *Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

// RedisAddr 返回 Redis 地址 host:port。
func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

func (c *Config) IsProd() bool { return c.AppEnv == "production" }

func setDefaults(v *viper.Viper) {
	v.SetDefault("app.port", "8080")
	v.SetDefault("app.env", "development")
	v.SetDefault("app.log_level", "info")

	v.SetDefault("db.host", "127.0.0.1")
	v.SetDefault("db.port", "3306")
	v.SetDefault("db.user", "nlog_user")
	v.SetDefault("db.password", "Nlog@2026")
	v.SetDefault("db.name", "nlog")

	v.SetDefault("redis.host", "127.0.0.1")
	v.SetDefault("redis.port", "6379")
	v.SetDefault("redis.password", "")

	v.SetDefault("jwt.secret", "")
	v.SetDefault("jwt.access_expire", "15m")
	v.SetDefault("jwt.refresh_expire", "168h")

	v.SetDefault("cors.origins", "*")

	v.SetDefault("export.dir", "/data/exports")
	v.SetDefault("export.sync_threshold", 50)
	v.SetDefault("export.max_count", 5000)
	v.SetDefault("export.expire_hours", 24)
	v.SetDefault("export.chrome_bin", "")
}

func splitAndTrim(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
