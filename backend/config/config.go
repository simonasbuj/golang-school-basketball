package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/rs/zerolog"
)

type Config struct {
	AppVersion  string `yaml:"app_version" env:"APP_VERSION" env-default:"APP_VERSION not provided"`
	HTTP	 HTTP	`yaml:"http"`
}

type HTTP struct {
	Port           string `yaml:"port" env:"HTTP_SERVER_PORT" env-default:"42069"`
	ReadTimeoutMS  int64  `yaml:"read_timeout_ms" env:"HTTP_SERVER_READ_TIMEOUT_MS" env-default:"10000"`
	WriteTimeoutMS int64  `yaml:"write_timeout_ms" env:"HTTP_SERVER_WRITE_TIMEOUT_MS" env-default:"10000"`
}


func LoadConfig(configPath string, logger *zerolog.Logger) (Config, error) {
	configPathPrefix := "config/"
	fullConfigPath := fmt.Sprintf("%s%s", configPathPrefix, configPath)
	logger.Info().Msgf("loading config from config/%s", fullConfigPath)
	var cfg Config

	// first load from yaml, but only if yaml exists
	if _, err := os.Stat(fullConfigPath); err != nil {
		logger.Warn().Str("path", fullConfigPath).Msg("config yaml is missing, skipping loading from yaml")
	} else {
		if err := cleanenv.ReadConfig(fullConfigPath, &cfg); err != nil {
			return Config{}, err
		}
	}

	// now load from ENV and override defaults
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}

	logger.Info().Msgf("config loaded: %+v", cfg)
	return cfg, nil
}