package config

import (
	"flag"
	"os"
)

type Config struct {
	ServerAddress   string
	BaseURL         string
	FileStoragePath string
}

func NewConfig() Config {
	flags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	serverAddress := flags.String("a", ":8080", "Server address")
	baseURL := flags.String("b", "http://localhost:8080", "Base URL")
	fileStoragePath := flags.String("f", "storage.json", "File storage path")

	flags.Parse(os.Args[1:])

	if value := os.Getenv("SERVER_ADDRESS"); value != "" {
		*serverAddress = value
	}

	if value := os.Getenv("BASE_URL"); value != "" {
		*baseURL = value
	}

	if value := os.Getenv("FILE_STORAGE_PATH"); value != "" {
		*fileStoragePath = value
	}

	return Config{
		ServerAddress:   *serverAddress,
		BaseURL:         *baseURL,
		FileStoragePath: *fileStoragePath,
	}
}
