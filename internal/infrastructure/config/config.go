package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	DBSSLMode      string
	DBMaxOpenConns int
}

func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, err
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	if !validPort(port) {
		return Config{}, errors.New("PORT debe ser un puerto TCP válido")
	}

	cfg := Config{
		Port:       port,
		DBHost:     strings.TrimSpace(os.Getenv("DB_HOST")),
		DBPort:     strings.TrimSpace(os.Getenv("DB_PORT")),
		DBName:     strings.TrimSpace(os.Getenv("DB_NAME")),
		DBUser:     strings.TrimSpace(os.Getenv("DB_USER")),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBSSLMode:  strings.TrimSpace(os.Getenv("DB_SSLMODE")),
	}
	if cfg.DBHost == "" || cfg.DBName == "" || cfg.DBUser == "" {
		return Config{}, errors.New("DB_HOST, DB_NAME y DB_USER son obligatorios")
	}
	if !validPort(cfg.DBPort) {
		return Config{}, errors.New("DB_PORT debe ser un puerto TCP válido")
	}
	switch cfg.DBSSLMode {
	case "disable", "require", "verify-ca", "verify-full":
	default:
		return Config{}, errors.New("DB_SSLMODE debe ser disable, require, verify-ca o verify-full")
	}
	maxConnections, err := strconv.Atoi(os.Getenv("DB_MAX_OPEN_CONNS"))
	if err != nil || maxConnections < 1 || maxConnections > 100 {
		return Config{}, errors.New("DB_MAX_OPEN_CONNS debe estar entre 1 y 100")
	}
	cfg.DBMaxOpenConns = maxConnections
	return cfg, nil
}

func loadDotEnv() error {
	directory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("no se pudo obtener el directorio actual: %w", err)
	}
	for {
		_, err := os.Stat(filepath.Join(directory, "go.mod"))
		if err == nil {
			err = godotenv.Load(filepath.Join(directory, ".env"))
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			if err != nil {
				return errors.New("no se pudo leer o analizar el archivo .env")
			}
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no se pudo localizar la raíz del proyecto: %w", err)
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return nil
		}
		directory = parent
	}
}

func validPort(value string) bool {
	number, err := strconv.Atoi(value)
	return err == nil && number >= 1 && number <= 65535
}
