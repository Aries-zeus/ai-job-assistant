package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config 全局配置结构 (SSOT)
type Config struct {
	DB     DBConfig
	Redis  RedisConfig
	Server ServerConfig
	Agent  AgentConfig
	Upload UploadConfig
}

// DBConfig PostgreSQL 配置
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

// ServerConfig 服务端配置
type ServerConfig struct {
	Port string
	Env  string
}

// AgentConfig Python Agent 配置
type AgentConfig struct {
	Host string
	Port string
}

// UploadConfig 文件上传配置
type UploadConfig struct {
	Dir       string
	MaxSizeMB string
}

// Load 从 .env 和环境变量加载配置
func Load() *Config {
	// 尝试加载 .env，不存在也不报错（Docker 场景通过 env_file 注入）
	if err := godotenv.Load(); err != nil {
		log.Println("[配置] 未找到 .env 文件，使用环境变量")
	}

	return &Config{
		DB: DBConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "agent"),
			Password: getEnv("POSTGRES_PASSWORD", "agent_secret"),
			Name:     getEnv("POSTGRES_DB", "ai_job_assistant"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Agent: AgentConfig{
			Host: getEnv("AGENT_HOST", "localhost"),
			Port: getEnv("AGENT_PORT", "8000"),
		},
		Upload: UploadConfig{
			Dir:       getEnv("UPLOAD_DIR", "./uploads"),
			MaxSizeMB: getEnv("MAX_UPLOAD_SIZE_MB", "10"),
		},
	}
}

// getEnv 读取环境变量，不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
