package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type DBDriver string

const (
	SQLiteDriver   DBDriver = "sqlite"
	PostgresDriver DBDriver = "postgres"
)

type Config struct {
	DBDriver  DBDriver `json:"db_driver"`
	ConfigDir string   `json:"db_path"`
}

func DefaultConfig() Config {
	return Config{
		DBDriver: SQLiteDriver,
		ConfigDir: buildConfigDir(),
	}
}

func NewConfig(dbDriver DBDriver) *Config {
	return &Config{
		DBDriver: dbDriver,
		ConfigDir: buildConfigDir(),
	}
}

func (c *Config) CreateConfigDir() error {
	if err := os.MkdirAll(filepath.Dir(c.ConfigDir), 0755); err != nil {
		return fmt.Errorf("could not create data directory: %v\n", err)
	}
	return nil
}

func buildConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ktree")
}
