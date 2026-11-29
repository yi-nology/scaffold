package conf

import (
	"fmt"
	"os"
	"time"

	"github.com/oekit/core/config"
)

// Config 服务配置。yaml 读文件，env 经 oekit ApplyEnvOverlay 覆盖（env 优先）。
type Config struct {
	Server   ServerConfig           `yaml:"server"`
	Database DatabaseConfig         `yaml:"database"`
	Redis    RedisConfig            `yaml:"redis"`
	Security SecurityConfig         `yaml:"security"`
	Log      LogConfig              `yaml:"log"`
	Template TemplateConfigSettings `yaml:"template"`
	App      AppMetaConfig          `yaml:"app"`
}

type ServerConfig struct {
	Host         string `yaml:"host" env:"HOST" default:"0.0.0.0"`
	Port         int    `yaml:"port" env:"PORT" default:"9090"`
	CacheDir     string `yaml:"cache_dir" env:"CACHE_DIR" default:"./cache"`
	Debug        bool   `yaml:"debug" env:"DEBUG" default:"false"`
	ReadTimeout  int    `yaml:"read_timeout" default:"30"`
	WriteTimeout int    `yaml:"write_timeout" default:"30"`
}

type DatabaseConfig struct {
	Enable          bool   `yaml:"enable" env:"DB_ENABLE" default:"false"`
	Driver          string `yaml:"driver" env:"DB_DRIVER" default:"sqlite"`
	Host            string `yaml:"host" env:"DB_HOST" default:"localhost"`
	Port            int    `yaml:"port" env:"DB_PORT" default:"3306"`
	User            string `yaml:"user" env:"DB_USER" default:"root"`
	Password        string `yaml:"password" env:"DB_PASSWORD"`
	DBName          string `yaml:"db_name" env:"DB_NAME" default:"./data/scaffold.db"`
	SSLMode         string `yaml:"ssl_mode" default:"disable"`
	MaxIdleConns    int    `yaml:"max_idle_conns" default:"10"`
	MaxOpenConns    int    `yaml:"max_open_conns" default:"100"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime" default:"3600"`
}

func (c *DatabaseConfig) DSN() string {
	switch c.Driver {
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.User, c.Password, c.Host, c.Port, c.DBName)
	case "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
	case "sqlite":
		return c.DBName
	default:
		return ""
	}
}

type RedisConfig struct {
	Enable   bool   `yaml:"enable" env:"REDIS_ENABLE" default:"false"`
	Host     string `yaml:"host" env:"REDIS_HOST" default:"localhost"`
	Port     int    `yaml:"port" env:"REDIS_PORT" default:"6379"`
	Password string `yaml:"password" env:"REDIS_PASSWORD"`
	DB       int    `yaml:"db" env:"REDIS_DB" default:"0"`
}

func (c *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

type SecurityConfig struct {
	AccessKey string `yaml:"access_key" env:"ACCESS_KEY"`
}

type LogConfig struct {
	Level      string `yaml:"level" env:"LOG_LEVEL" default:"info"`
	Filename   string `yaml:"filename"`
	MaxSize    int    `yaml:"max_size" default:"100"`
	MaxBackups int    `yaml:"max_backups" default:"3"`
	MaxAge     int    `yaml:"max_age" default:"7"`
	Compress   bool   `yaml:"compress" default:"true"`
}

type TemplateConfigSettings struct {
	StoragePath string   `yaml:"storage_path" default:"./templates"`
	ExtraPaths  []string `yaml:"extra_paths"`
	AllowedDirs []string `yaml:"allowed_dirs"`
}

type AppMetaConfig struct {
	Name    string `yaml:"name" default:"scaffold"`
	Version string `yaml:"version" default:"1.2.0"`
}

var GlobalConfig *Config

// Init 加载配置：默认值 → YAML 文件 → env overlay（12-factor）。
//
// 路径解析：显式参数 → CONFIG_PATH → configs/config.yaml → config.yaml。
func Init(configPaths ...string) error {
	cfg := defaultConfig()

	var paths []string
	paths = append(paths, configPaths...)
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		paths = append(paths, envPath)
	}
	paths = append(paths, "configs/config.yaml", "config.yaml")

	loaded := false
	for _, p := range paths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if err := config.LoadFile(p, cfg); err != nil {
			return fmt.Errorf("load config %s: %w", p, err)
		}
		loaded = true
		_ = loaded
		break
	}

	// env 覆盖 YAML（PORT/ACCESS_KEY/DB_*/...）
	if err := config.ApplyEnvOverlay(cfg); err != nil {
		return fmt.Errorf("apply env overlay: %w", err)
	}
	// 补齐仍为零值的 default 字段
	if err := config.FillDefaults(cfg); err != nil {
		return fmt.Errorf("fill defaults: %w", err)
	}

	GlobalConfig = cfg
	return nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "0.0.0.0", Port: 9090, CacheDir: "./cache",
			ReadTimeout: 30, WriteTimeout: 30,
		},
		Database: DatabaseConfig{
			Driver: "sqlite", Host: "localhost", Port: 3306, User: "root",
			DBName: "./data/scaffold.db", SSLMode: "disable",
			MaxIdleConns: 10, MaxOpenConns: 100, ConnMaxLifetime: 3600,
		},
		Redis: RedisConfig{Host: "localhost", Port: 6379},
		Log: LogConfig{
			Level: "info", MaxSize: 100, MaxBackups: 3, MaxAge: 7, Compress: true,
		},
		Template: TemplateConfigSettings{
			StoragePath: "./templates",
			ExtraPaths:  []string{"../cloudwego-template"},
			AllowedDirs: []string{"./templates", "../cloudwego-template"},
		},
		App: AppMetaConfig{Name: "scaffold", Version: "1.5.0"},
	}
}

// GetServerAddr returns the full server address string
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// HasAccessKey returns whether an access key is configured
func (c *Config) HasAccessKey() bool {
	return c.Security.AccessKey != ""
}

// ShutdownTimeout 关停预算（可选 env SHUTDOWN_TIMEOUT）。
func (c *Config) ShutdownTimeout() time.Duration {
	return config.ParseDuration(config.Get("SHUTDOWN_TIMEOUT"), 10*time.Second)
}
