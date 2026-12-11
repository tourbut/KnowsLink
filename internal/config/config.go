// Package config validates relay settings from the environment without exposing secret values.
package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func DatabaseURL() (string, error) {
	value := os.Getenv("DATABASE_URL")
	if strings.TrimSpace(value) == "" {
		return "", errors.New("DATABASE_URL is required")
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Hostname() == "" || strings.Trim(parsed.Path, "/") == "" {
		return "", errors.New("DATABASE_URL must be a Postgres URL with host and database")
	}
	return value, nil
}

// RedisURL names the volatile message store; it is required because messages are never written to Postgres.
func RedisURL() (string, error) {
	value := os.Getenv("REDIS_URL")
	if strings.TrimSpace(value) == "" {
		return "", errors.New("REDIS_URL is required")
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "redis" && parsed.Scheme != "rediss") || parsed.Hostname() == "" {
		return "", errors.New("REDIS_URL must be a Redis URL with host")
	}
	return value, nil
}

// Limit reads a positive whole number, or fallback when the variable is unset.
func Limit(name string, fallback int64) (int64, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(value, 10, 32)
	if err != nil || n < 1 {
		return 0, errors.New(name + " must be a positive whole number")
	}
	return n, nil
}

func ListenAddress() (string, error) {
	value := os.Getenv("RELAY_ADDR")
	if value == "" {
		value = "127.0.0.1:8080"
	}
	host, port, err := net.SplitHostPort(value)
	number, portErr := strconv.Atoi(port)
	if err != nil || host == "" || portErr != nil || number < 1 || number > 65535 {
		return "", errors.New("RELAY_ADDR must contain a host and port from 1 to 65535")
	}
	return value, nil
}
