package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

const minAPIKeyLength = 32

// Config menyimpan seluruh konfigurasi aplikasi dari environment atau file .env.
type Config struct {
	ServerHost           string
	ServerPort           string
	APIKey               string
	DatabaseURL          string
	GmailCredentialsPath string
	GmailTokenPath       string
	GmailAlertSender     string
	AIProvider           string
	AIAPIKey             string
	AIModel              string
}

// Address mengembalikan alamat bind HTTP server dalam format host:port.
func (c *Config) Address() string {
	return fmt.Sprintf("%s:%s", c.ServerHost, c.ServerPort)
}

// Load membaca konfigurasi dari environment variable dan opsional file .env.
func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()

	v.SetDefault("SERVER_HOST", "127.0.0.1")
	v.SetDefault("SERVER_PORT", "8080")
	v.SetDefault("GMAIL_CREDENTIALS_PATH", "./credentials.json")
	v.SetDefault("GMAIL_TOKEN_PATH", "./token.json")

	// Abaikan error jika file .env tidak ada karena env bisa disuntik langsung (mis. Docker).
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !strings.Contains(err.Error(), "no such file or directory") {
			return nil, fmt.Errorf("gagal membaca konfigurasi: %w", err)
		}
	}

	cfg := &Config{
		ServerHost:           strings.TrimSpace(v.GetString("SERVER_HOST")),
		ServerPort:           strings.TrimSpace(v.GetString("SERVER_PORT")),
		APIKey:               strings.TrimSpace(v.GetString("API_KEY")),
		DatabaseURL:          strings.TrimSpace(v.GetString("DATABASE_URL")),
		GmailCredentialsPath: strings.TrimSpace(v.GetString("GMAIL_CREDENTIALS_PATH")),
		GmailTokenPath:       strings.TrimSpace(v.GetString("GMAIL_TOKEN_PATH")),
		GmailAlertSender:     strings.TrimSpace(v.GetString("GMAIL_ALERT_SENDER")),
		AIProvider:           strings.TrimSpace(v.GetString("AI_PROVIDER")),
		AIAPIKey:             strings.TrimSpace(v.GetString("AI_API_KEY")),
		AIModel:              strings.TrimSpace(v.GetString("AI_MODEL")),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if len(c.APIKey) < minAPIKeyLength {
		return fmt.Errorf("API_KEY wajib diisi minimal %d karakter", minAPIKeyLength)
	}
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL wajib diisi")
	}
	return nil
}
