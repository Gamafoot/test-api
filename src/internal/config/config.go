package config

import (
	"flag"
	"os"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

type api struct {
	Host string `yaml:"host" env:"API_HOST" env-default:"127.0.0.1"`
	Port string `yaml:"port" env:"API_PORT" env-default:"8000"`
}

type database struct {
	DSN      string `yaml:"dsn" env:"DB_DSN" env-required:"true"`
	LogLevel string `yaml:"log_level" env:"DB_LOG_LEVEL"`
}

type logger struct {
	Level  string `yaml:"level" env:"LOGGER_LEVEL" env-default:"info"`
	Folder string `yaml:"folder" env:"LOGGER_FOLDER" env-default:"logs"`
}

type Config struct {
	Api      api      `yaml:"api"`
	Database database `yaml:"database"`
	Logger   logger   `yaml:"logger"`
}

var cfg *Config
var once sync.Once

func GetConfig() *Config {
	once.Do(func() {
		cfg = &Config{}

		path := getConfigPath()

		if err := cleanenv.ReadConfig(path, cfg); err != nil {
			panic(err)
		}
	})

	return cfg
}

func getConfigPath() string {
	var path string
	flag.StringVar(&path, "config", "../config/config.yaml", "set config file")

	envPath := os.Getenv("CONFIG_PATH")

	if len(envPath) > 0 {
		path = envPath
	}

	return path
}
