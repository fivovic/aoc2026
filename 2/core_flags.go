package main

import (
	"flag"
)

var (
	config_file string
	input_file  string
	log_level   string
	dry_run     bool
)

func parse_flags() {

	flag.StringVar(&config_file, "config", "config/default.json", "Path to the configuration file.\n   ")
	flag.StringVar(&input_file, "input", "input/default", "Path to the input file.\n   ")
	flag.StringVar(&log_level, "log", "info", "Set the logging level.\n    (options: \"debug\", \"info\", \"warn\", \"error\", \"fatal\")\n   ")
	flag.BoolVar(&dry_run, "dry-run", false, "Run in dry run mode. Logs only what-if output.\n   ")
	flag.Parse()

	if !validate_log_level(log_level) {
		logger.Fatal("invalid log level specified, see \"--help\" for options", "log_level", log_level)
	}
}

func validate_log_level(level string) bool {
	switch level {
	case "debug", "info", "warn", "error", "fatal":
		return true
	default:
		return false
	}
}
