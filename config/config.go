package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App struct {
		Env        string `yaml:"env"`
		Port       string `yaml:"port"`
		UploadDir  string `yaml:"upload_dir"`
		BaseURL    string `yaml:"base_url"`
		LogLevel   string `yaml:"log_level"`
	} `yaml:"app"`
	Database struct {
		Host     string `yaml:"host"`
		Port     string `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"database"`
	Redis struct {
		Addr     string `yaml:"addr"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`
	JWT struct {
		Secret          string `yaml:"secret"`
		AccessTokenTTL  int    `yaml:"access_token_ttl"`
		RefreshTokenTTL int    `yaml:"refresh_token_ttl"`
	} `yaml:"jwt"`
	SMTP struct {
		Host       string `yaml:"host"`
		Port       string `yaml:"port"`
		Username   string `yaml:"username"`
		Password   string `yaml:"password"`
		From       string `yaml:"from"`
		EnableSSL  bool   `yaml:"enable_ssl"`
		DefaultTo  string `yaml:"default_to"`
	} `yaml:"smtp"`
	Storage struct {
		MaxFileSizeMB     int      `yaml:"max_file_size_mb"`
		AllowedExtensions []string `yaml:"allowed_extensions"`
	} `yaml:"storage"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	file, err := os.ReadFile("../../config/config.yaml")
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	if err := yaml.Unmarshal(file, cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}
	applyEnvOverrides(cfg)
	setDefaults(cfg)
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("APP_PORT"); v != "" {
		cfg.App.Port = v
	}
	if v := os.Getenv("APP_ENV"); v != "" {
		cfg.App.Env = v
	}
	if v := os.Getenv("APP_UPLOAD_DIR"); v != "" {
		cfg.App.UploadDir = v
	}

	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		cfg.Database.Port = v
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.Name = v
	}
	if v := os.Getenv("DB_SSLMODE"); v != "" {
		cfg.Database.SSLMode = v
	}

	if v := os.Getenv("REDIS_ADDR"); v != "" {
		cfg.Redis.Addr = v
	}
	if v := os.Getenv("REDIS_PASSWORD"); v != "" {
		cfg.Redis.Password = v
	}
	if v := os.Getenv("REDIS_DB"); v != "" {
		cfg.Redis.DB = atoi(v)
	}

	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv("JWT_ACCESS_TOKEN_TTL"); v != "" {
		cfg.JWT.AccessTokenTTL = atoi(v)
	}
	if v := os.Getenv("JWT_REFRESH_TOKEN_TTL"); v != "" {
		cfg.JWT.RefreshTokenTTL = atoi(v)
	}

	if v := os.Getenv("SMTP_HOST"); v != "" {
		cfg.SMTP.Host = v
	}
	if v := os.Getenv("SMTP_PORT"); v != "" {
		cfg.SMTP.Port = v
	}
	if v := os.Getenv("SMTP_USERNAME"); v != "" {
		cfg.SMTP.Username = v
	}
	if v := os.Getenv("SMTP_PASSWORD"); v != "" {
		cfg.SMTP.Password = v
	}
	if v := os.Getenv("SMTP_FROM"); v != "" {
		cfg.SMTP.From = v
	}
	if v := os.Getenv("SMTP_DEFAULT_TO"); v != "" {
		cfg.SMTP.DefaultTo = v
	}
	if v := os.Getenv("SMTP_ENABLE_SSL"); v != "" {
		cfg.SMTP.EnableSSL = strings.ToLower(v) == "true"
	}

	if v := os.Getenv("STORAGE_MAX_FILE_SIZE_MB"); v != "" {
		cfg.Storage.MaxFileSizeMB = atoi(v)
	}
	if v := os.Getenv("STORAGE_ALLOWED_EXTENSIONS"); v != "" {
		cfg.Storage.AllowedExtensions = strings.Split(v, ",")
	}
}

func setDefaults(cfg *Config) {
	if cfg.App.Env == "" { cfg.App.Env = "development" }
	if cfg.App.Port == "" { cfg.App.Port = "8080" }
	if cfg.App.UploadDir == "" { cfg.App.UploadDir = "uploads" }
	if cfg.App.LogLevel == "" { cfg.App.LogLevel = "info" }
	if cfg.Database.SSLMode == "" { cfg.Database.SSLMode = "disable" }
	if cfg.JWT.Secret == "" { cfg.JWT.Secret = "dev-secret" }
	if cfg.JWT.AccessTokenTTL == 0 { cfg.JWT.AccessTokenTTL = 60 * 24 } // 24h
	if cfg.Storage.MaxFileSizeMB == 0 { cfg.Storage.MaxFileSizeMB = 20 }
	if len(cfg.Storage.AllowedExtensions) == 0 { cfg.Storage.AllowedExtensions = []string{"png", "jpg", "jpeg", "pdf"} }
	if cfg.Redis.Addr == "" { cfg.Redis.Addr = "localhost:6379" }
	if cfg.Database.Host == "" { cfg.Database.Host = "localhost" }
	if cfg.Database.Port == "" { cfg.Database.Port = "5432" }
	if cfg.Database.User == "" { cfg.Database.User = "postgres" }
	if cfg.Database.Password == "" { cfg.Database.Password = "postgres" }
	if cfg.Database.Name == "" { cfg.Database.Name = "vapt" }
}

func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", c.Database.Host, c.Database.User, c.Database.Password, c.Database.Name, c.Database.Port, c.Database.SSLMode)
}

func atoi(value string) int {
	var n int
	fmt.Sscanf(value, "%d", &n)
	return n
}
