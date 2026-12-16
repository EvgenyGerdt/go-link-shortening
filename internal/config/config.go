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

	if value, exists := os.LookupEnv("SERVER_ADDRESS"); exists {
		*serverAddress = value
	}

	if value, exists := os.LookupEnv("BASE_URL"); exists {
		*baseURL = value
	}

	if value, exists := os.LookupEnv("FILE_STORAGE_PATH"); exists {
		*fileStoragePath = value
	}

	return Config{
		ServerAddress:   *serverAddress,
		BaseURL:         *baseURL,
		FileStoragePath: *fileStoragePath,
	}
}
