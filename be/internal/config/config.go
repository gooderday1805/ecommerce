package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	DatabaseURL  string
	RedisHost    string
	RedisPort    string
	CacheTTL     time.Duration
	AppVersion   string
	GitCommit    string
	LogLevel     string
	FailRate     float64       // 0..1, tỉ lệ request /api/* trả 500 giả
	SlowDelay    time.Duration // độ trễ thêm cho mỗi request /api/*
	ShutdownWait time.Duration
}

func Load(buildVersion, buildCommit string) (*Config, error) {
	c := &Config{
		Port:        getenv("PORT", "5000"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisHost:   getenv("REDIS_HOST", "redis"),
		RedisPort:   getenv("REDIS_PORT", "6379"),
		AppVersion:  getenv("APP_VERSION", buildVersion),
		GitCommit:   getenv("GIT_COMMIT", buildCommit),
		LogLevel:    getenv("LOG_LEVEL", "info"),
	}
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	ttl, err := getInt("CACHE_TTL_SECONDS", 30)
	if err != nil {
		return nil, err
	}
	c.CacheTTL = time.Duration(ttl) * time.Second

	slow, err := getInt("SLOW_MS", 0)
	if err != nil {
		return nil, err
	}
	c.SlowDelay = time.Duration(slow) * time.Millisecond

	wait, err := getInt("SHUTDOWN_TIMEOUT_SECONDS", 10)
	if err != nil {
		return nil, err
	}
	c.ShutdownWait = time.Duration(wait) * time.Second

	if v := os.Getenv("FAIL_RATE"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > 1 {
			return nil, fmt.Errorf("FAIL_RATE must be a number in [0,1], got %q", v)
		}
		c.FailRate = f
	}
	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer, got %q", key, v)
	}
	return n, nil
}
