package main

import (
	"encoding/json"
	"os"
)

type config struct {
	Stops config_main
}

type config_main struct {
	All []string `json:"all"`
}

var Config config

func parse_config() {
	// read in config file
	data, err := os.ReadFile(config_file)
	if err != nil {
		logger.Error("failed to read config file", "err", err)
		logger.Fatal("no config file available", "config_file", config_file)
	}

	// parse the json
	if err := json.Unmarshal(data, &Config); err != nil {
		logger.Error("failed to parse json", "err", err)
		logger.Fatal("no config contents available", "config_file", config_file)
	}

	// debug output
	logger.Debug("config file loaded", "config_file", config_file)
	logger.Debug("general config loaded", "stops", Config.Stops.All)
}
