package config

import (
	"fmt"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	DBName   string
}

type JWTConfig struct {
	Secret         string
	DefaultExpiry  time.Duration
}

func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.Username, d.Password, d.Host, d.Port, d.DBName)
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: ":8080",
		},
		Database: DatabaseConfig{
			Host:     "172.31.187.209",
			Port:     "3306",
			Username: "root",
			Password: "aimind@mysql2019",
			DBName:   "todo_app",
		},
		JWT: JWTConfig{
			Secret:        "todo-app-jwt-secret-key-2024",
			DefaultExpiry: 24 * time.Hour,
		},
	}
}
