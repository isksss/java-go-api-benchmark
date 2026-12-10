// Package config は環境変数から設定を読む（docs/06_実装バリエーションと実装ルール.md の設定値）。
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBPoolSize int
	JWTSecret  string
}

func Load() (Config, error) {
	c := Config{
		Port:       env("PORT", "8080"),
		DBHost:     env("DB_HOST", "localhost"),
		DBPort:     env("DB_PORT", "5432"),
		DBName:     env("DB_NAME", "swms"),
		DBUser:     env("DB_USER", "swms"),
		DBPassword: env("DB_PASSWORD", ""),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}
	n, err := strconv.Atoi(env("DB_POOL_SIZE", "50"))
	if err != nil || n < 1 {
		return c, fmt.Errorf("DB_POOL_SIZE が正しくありません")
	}
	c.DBPoolSize = n
	if len(c.JWTSecret) < 32 {
		return c, fmt.Errorf("JWT_SECRET は32バイト以上にしてください")
	}
	return c, nil
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
