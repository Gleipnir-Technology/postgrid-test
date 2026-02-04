package main

import (
	"errors"
	"os"
)

type Config struct {
	PostgridAPIKey string
}

func parseConfig() (Config, error) {
	var config Config
	config.PostgridAPIKey = os.Getenv("POSTGRID_API_KEY")
	if config.PostgridAPIKey == "" {
		return config, errors.New("POSTGRID_API_KEY must be provided")
	}
	return config, nil
}
