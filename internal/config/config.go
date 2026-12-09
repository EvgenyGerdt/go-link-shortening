package config

import (
	"flag"
	"os"
)

type Config struct {
	ServerAddress string
	BaseURL       string
}

func NewConfig() Config {
	envBaseURL := os.Getenv("BASE_URL")
	envServAddr := os.Getenv("SERVER_ADDRESS")

	if envServAddr == "" {
		serverAddress := flag.String("a", ":8080", "Server address")
		baseURL := flag.String("b", "http://localhost:8080", "Base URL")

		flag.Parse()

		return Config{
			ServerAddress: *serverAddress,
			BaseURL:       *baseURL,
		}
	}

	return Config{
		ServerAddress: envServAddr,
		BaseURL:       envBaseURL,
	}
}
