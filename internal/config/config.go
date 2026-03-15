package config

import (
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Storage StorageConfig
	Logging LoggingConfig
	Server  ServerConfig
}

type ServerConfig struct {
	GRPC GRPCConfig
}

type GRPCConfig struct {
	Host string `env:"GRPC_HOST" env-default:"localhost"`
	Port string `env:"GRPC_PORT" env-default:"50051"`
}
type LoggingConfig struct {
	Level string `env:"LOG_LEVEL" env-default:"info"`
	File  string `env:"LOG_FILE" env-default:"file.log"`
}
type StorageConfig struct {
	PostgresHost     string `env:"POSTGRES_HOST" env-default:"localhost"`
	PostgresPort     string `env:"POSTGRES_PORT" env-default:"5432"`
	PostgresUsername string `env:"POSTGRES_USERNAME" env-default:"postgres"`
	PostgresPassword string `env:"POSTGRES_PASSWORD" env-default:"postgres"`
	PostgresDatabase string `env:"POSTGRES_DATABASE" env-default:"postgres"`
}

var instance Config
var once sync.Once

func MustGet(path string) Config {
	once.Do(func() {
		loadErr := godotenv.Load(path)
		if loadErr != nil {
			panic(loadErr)
		}
		instance = Config{}
		readErr := cleanenv.ReadEnv(&instance)
		if readErr != nil {
			panic(readErr)
		}
	})
	return instance
}
