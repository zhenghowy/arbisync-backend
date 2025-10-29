package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type DBConfig struct {
	Enabled             bool   `mapstructure:"enabled"`
	Driver              string `mapstructure:"driver"`
	Host                string `mapstructure:"host"`
	Port                string `mapstructure:"port"`
	User                string `mapstructure:"user"`
	Password            string `mapstructure:"password"`
	Name                string `mapstructure:"name"`
	SSLMode             string `mapstructure:"sslmode"`
	MaxOpenConns        int    `mapstructure:"maxOpenConns"`
	MaxIdleConns        int    `mapstructure:"maxIdleConns"`
	ConnMaxLifetimeSec  int    `mapstructure:"connMaxLifetimeSec"`
}

type RedisConfig struct {
	Enabled          bool   `mapstructure:"enabled"`
	Host             string `mapstructure:"host"`
	Port             string `mapstructure:"port"`
	DB               int    `mapstructure:"db"`
	Password         string `mapstructure:"password"`
	PoolSize         int    `mapstructure:"poolSize"`
	DialTimeoutSec   int    `mapstructure:"dialTimeoutSec"`
	Prefix           string `mapstructure:"prefix"`
}

type Config struct {
	Env    string       `mapstructure:"env"`
	Server ServerConfig `mapstructure:"server"`
	Log    LogConfig    `mapstructure:"log"`
	DB     DBConfig     `mapstructure:"db"`
	Redis  RedisConfig  `mapstructure:"redis"`
}

func Load() (*Config, error) {
	cfgEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if cfgEnv == "" {
		cfgEnv = "dev"
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.SetConfigName(cfgEnv)
	v.AddConfigPath("config")

	// Defaults
	v.SetDefault("server.port", "8080")
	v.SetDefault("log.level", map[string]string{"dev": "debug", "test": "info", "prod": "warn"}[cfgEnv])
	v.SetDefault("log.format", map[string]string{"dev": "text", "test": "text", "prod": "json"}[cfgEnv])

	// DB defaults
	v.SetDefault("db.enabled", false)
	v.SetDefault("db.driver", "")
	v.SetDefault("db.host", "127.0.0.1")
	v.SetDefault("db.port", "")
	v.SetDefault("db.user", "")
	v.SetDefault("db.password", "")
	v.SetDefault("db.name", "")
	v.SetDefault("db.sslmode", "disable")
	v.SetDefault("db.maxOpenConns", 10)
	v.SetDefault("db.maxIdleConns", 5)
	v.SetDefault("db.connMaxLifetimeSec", 300)

	// Redis defaults
	v.SetDefault("redis.enabled", false)
	v.SetDefault("redis.host", "127.0.0.1")
	v.SetDefault("redis.port", "6379")
	v.SetDefault("redis.db", map[string]int{"dev": 0, "test": 1, "prod": 0}[cfgEnv])
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.poolSize", map[string]int{"dev": 10, "test": 10, "prod": 50}[cfgEnv])
	v.SetDefault("redis.dialTimeoutSec", 5)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config %s: %w", cfgEnv, err)
	}

	// Environment overrides (flat keys)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}
	cfg.Env = cfgEnv
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		cfg.Server.Port = p
	}
	return &cfg, nil
}