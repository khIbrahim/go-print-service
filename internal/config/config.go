package config

import (
	"fmt"
	"log"
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

var Cfg *Config

type Config struct {
	App      AppConfig      `json:"app"`
	Server   ServerConfig   `json:"server"`
	Laravel  LaravelConfig  `json:"laravel"`
	Database DatabaseConfig `json:"database"`
	Print    PrintConfig    `json:"print"`
}

type PrintConfig struct {
	Width   int           `json:"width" env:"PRINT_WIDTH" default:"48"`
	Barcode BarcodeConfig `json:"barcode"`
}

type BarcodeConfig struct {
	Enabled     bool   `json:"enabled" env:"BARCODE_ENABLED"`
	Type        string `json:"type" env:"BARCODE_TYPE"`
	Height      int    `json:"height" env:"BARCODE_HEIGHT"`
	Width       int    `json:"width" env:"BARCODE_WIDTH"`
	HRIPosition string `json:"hri_position" env:"BARCODE_HRI_POSITION"`
	Font        int    `json:"font" env:"BARCODE_FONT"`
}

type AppConfig struct {
	Env      string `json:"env" env:"APP_ENV" default:"dev"`
	LogLevel string `json:"log_level" env:"APP_LOG_LEVEL" default:"info"`
	Workers  int    `json:"workers" env:"APP_WORKERS" default:"5"`
}

type ServerConfig struct {
	Host         string        `json:"host" env:"SERVER_HOST" default:"0.0.0.0"`
	Port         int           `json:"port" env:"SERVER_PORT" default:"8080"`
	ReadTimeout  time.Duration `json:"read_timeout" env:"SERVER_READ_TIMEOUT" default:"30s"`
	WriteTimeout time.Duration `json:"write_timeout" env:"SERVER_WRITE_TIMEOUT" default:"30s"`
	IdleTimeout  time.Duration `json:"idle_timeout" env:"SERVER_IDLE_TIMEOUT" default:"60s"`
}

type LaravelConfig struct {
	BaseURL string `json:"url" env:"LARAVEL_URL" default:"http://localhost:8081/api"`
}

type DatabaseConfig struct {
	Type                 string        `json:"type" env:"DATABASE_TYPE"`
	FilePath             string        `json:"file_path" env:"DATABASE_FILE_PATH"`
	MaxOpenConns         int           `json:"max_open_conns" env:"DATABASE_MAX_OPEN_CONNS"`
	MaxIdleConns         int           `json:"max_idle_conns" env:"DATABASE_MAX_IDLE_CONNS"`
	ConnMaxLifetimeHours time.Duration `json:"conn_max_lifetime_hours" env:"DATABASE_CONN_MAX_LIFETIME_HOURS" default:"1h"`
}

func LoadConfig() error {
	_ = godotenv.Load()

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return fmt.Errorf("erreur lors du parsing du fichier d'environnement: %v", err)
	}

	Cfg = cfg

	log.Println("Configuration chargée")
	log.Printf("Env : %s\n", Cfg.App.Env)
	log.Printf("Server : %s:%d\n", Cfg.Server.Host, Cfg.Server.Port)

	return nil
}
