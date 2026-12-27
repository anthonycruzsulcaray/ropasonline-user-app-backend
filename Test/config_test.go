package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/anthonycruzsulcaray/ropasonline-user-app-backend/internal/infrastructure/config"
)

func TestDatabaseConfig(t *testing.T) {
	setValidConfig := func(t *testing.T) {
		t.Helper()
		t.Setenv("PORT", "8080")
		t.Setenv("DB_HOST", "localhost")
		t.Setenv("DB_PORT", "5432")
		t.Setenv("DB_NAME", "test")
		t.Setenv("DB_USER", "test")
		t.Setenv("DB_PASSWORD", "")
		t.Setenv("DB_SSLMODE", "disable")
		t.Setenv("DB_MAX_OPEN_CONNS", "10")
	}

	tests := []struct {
		name    string
		key     string
		value   string
		wantErr bool
	}{
		{name: "configuración válida"},
		{name: "host obligatorio", key: "DB_HOST", wantErr: true},
		{name: "nombre obligatorio", key: "DB_NAME", wantErr: true},
		{name: "usuario obligatorio", key: "DB_USER", wantErr: true},
		{name: "puerto inválido", key: "DB_PORT", value: "65536", wantErr: true},
		{name: "TLS inválido", key: "DB_SSLMODE", value: "prefer", wantErr: true},
		{name: "pool sin límite", key: "DB_MAX_OPEN_CONNS", value: "0", wantErr: true},
		{name: "pool excesivo", key: "DB_MAX_OPEN_CONNS", value: "101", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setValidConfig(t)
			if test.key != "" {
				t.Setenv(test.key, test.value)
			}
			cfg, err := config.Load()
			if (err != nil) != test.wantErr {
				t.Fatalf("error inesperado: %v", err)
			}
			if !test.wantErr && cfg.DBMaxOpenConns != 10 {
				t.Fatalf("se esperaba un pool de 10 conexiones: %+v", cfg)
			}
		})
	}
}

func TestConfigLoadsDotenvWithEnvironmentPrecedence(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)
	if err := os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module ejemplo\n"), 0600); err != nil {
		t.Fatalf("no se pudo crear el módulo: %v", err)
	}
	data := []byte("DB_HOST=archivo\nDB_PORT=5432\nDB_NAME=pruebas\nDB_USER=usuario\nDB_PASSWORD=\nDB_SSLMODE=disable\nDB_MAX_OPEN_CONNS=5\n")
	if err := os.WriteFile(filepath.Join(directory, ".env"), data, 0600); err != nil {
		t.Fatalf("no se pudo crear el archivo de configuración: %v", err)
	}
	for _, key := range []string{"DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "DB_SSLMODE", "DB_MAX_OPEN_CONNS"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("no se pudo preparar la variable %s: %v", key, err)
		}
	}
	t.Setenv("DB_HOST", "entorno")
	t.Setenv("PORT", "8080")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("se esperaba cargar .env: %v", err)
	}
	if cfg.DBHost != "entorno" || cfg.DBName != "pruebas" || cfg.DBMaxOpenConns != 5 {
		t.Fatalf("la configuración no respetó el entorno y .env: %+v", cfg)
	}
}

func TestConfigFindsProjectDotenv(t *testing.T) {
	tests := []struct {
		name       string
		rootEnv    string
		currentEnv string
		hasModule  bool
		envHost    string
		host       string
		wantErr    bool
	}{
		{name: "carga el archivo de la raíz", hasModule: true, rootEnv: "DB_HOST=raiz\n", host: "raiz"},
		{name: "ignora el archivo del directorio actual", hasModule: true, rootEnv: "DB_HOST=raiz\n", currentEnv: "DB_HOST=actual\n", host: "raiz"},
		{name: "prioriza las variables del entorno", hasModule: true, rootEnv: "DB_HOST=raiz\n", envHost: "entorno", host: "entorno"},
		{name: "utiliza el entorno sin archivo en la raíz", hasModule: true, envHost: "entorno", host: "entorno"},
		{name: "no usa el archivo local si falta el de la raíz", hasModule: true, currentEnv: "DB_HOST=actual\n", wantErr: true},
		{name: "no carga archivos de padres sin módulo", rootEnv: "DB_HOST=raiz\n", wantErr: true},
		{name: "no carga el archivo local sin módulo", currentEnv: "DB_HOST=actual\n", wantErr: true},
		{name: "informa un archivo de raíz inválido", hasModule: true, rootEnv: "DB_HOST='sin cerrar\n", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			current := filepath.Join(root, "cmd", "api")
			if err := os.MkdirAll(current, 0700); err != nil {
				t.Fatalf("no se pudo crear el directorio: %v", err)
			}
			if test.hasModule {
				if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module ejemplo\n"), 0600); err != nil {
					t.Fatalf("no se pudo crear el módulo: %v", err)
				}
			}
			if test.rootEnv != "" {
				if err := os.WriteFile(filepath.Join(root, ".env"), []byte(test.rootEnv), 0600); err != nil {
					t.Fatalf("no se pudo crear la configuración de raíz: %v", err)
				}
			}
			if test.currentEnv != "" {
				if err := os.WriteFile(filepath.Join(current, ".env"), []byte(test.currentEnv), 0600); err != nil {
					t.Fatalf("no se pudo crear la configuración actual: %v", err)
				}
			}
			t.Chdir(current)
			t.Setenv("DB_HOST", "")
			if err := os.Unsetenv("DB_HOST"); err != nil {
				t.Fatalf("no se pudo preparar DB_HOST: %v", err)
			}
			if test.envHost != "" {
				t.Setenv("DB_HOST", test.envHost)
			}
			t.Setenv("PORT", "8080")
			t.Setenv("DB_PORT", "5432")
			t.Setenv("DB_NAME", "pruebas")
			t.Setenv("DB_USER", "usuario")
			t.Setenv("DB_PASSWORD", "")
			t.Setenv("DB_SSLMODE", "disable")
			t.Setenv("DB_MAX_OPEN_CONNS", "10")

			cfg, err := config.Load()
			if (err != nil) != test.wantErr {
				t.Fatalf("error inesperado: %v", err)
			}
			if !test.wantErr && cfg.DBHost != test.host {
				t.Fatalf("se esperaba el host %q, se obtuvo %q", test.host, cfg.DBHost)
			}
		})
	}
}
