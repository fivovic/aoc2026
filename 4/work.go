package main

import (
	"os"
	"strings"
)

var input []string

func work() {
	var err error
	input, err = ingest_input(input_file)
	if err != nil {
		logger.Fatal("could not ingest input file", "path", input_file, "err", err)
	}
	logger.Info("input ingested successfully", "path", input_file, "lines", len(input))

	// today both stars are the same logic with different input files
	star_result := work_stars(input)
	logger.Info("processing completed", "star_result", star_result)
}

func work_stars(input []string) int {
	instruction_total := 0
	for _, barcode := range input {
		barcode_length := len(barcode)
		logger.Debug("checking barcode", "barcode", barcode, "barcode_length", barcode_length)

		for instruction_count := 1; instruction_count <= barcode_length; instruction_count++ {
			logger.Debug("trying", "instruction_count", instruction_count)
			conflict := false

			for instruction_pos := 0; instruction_pos < instruction_count; instruction_pos++ {
				var colour byte

				for x := instruction_pos; x < barcode_length; x += instruction_count {
					current := barcode[x]
					if current == '?' {
						logger.Debug("skipping unknown character", "position", x, "instruction_pos", instruction_pos, "instruction_count", instruction_count)
						continue
					}
					if colour == 0 {
						// small mental crisis here in the logic, heavy debug
						logger.Debug("setting colour", "colour", string(current), "position", x, "instruction_pos", instruction_pos, "instruction_count", instruction_count)
						colour = current
					} else if current != colour {
						logger.Debug("conflict found", "current", string(current), "expected", string(colour), "position", x, "instruction_pos", instruction_pos, "instruction_count", instruction_count)
						conflict = true
						break
					}
				}
			}

			if !conflict {
				logger.Debug("found best instruction count", "instruction_count", instruction_count)
				instruction_total += instruction_count
				break
			}
		}
	}
	return instruction_total
}

func ingest_input(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Fields(string(data)), nil
}
