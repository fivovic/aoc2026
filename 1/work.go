package main

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

type matchCount struct {
	item  string
	count int
}

var input []string
var matches []matchCount

func work() {
	var err error
	input, err = ingest_input(input_file)
	if err != nil {
		logger.Fatal("could not ingest input file", "path", input_file, "err", err)
	}
	logger.Info("input ingested successfully", "path", input_file, "lines", len(input))
	logger.Debug("input content", "lines", input)

	elements := find_common()
	top01, top02, top03 := extract_top_three(elements)
	logger.Info("processed top matches", "top_01", top01, "top_02", top02, "top_03", top03)
	bot01, bot02, bot03 := extract_bottom_three(elements)
	logger.Info("processed bot matches", "bot_01", bot01, "bot_02", bot02, "bot_03", bot03)
	star1_result := multiply(top01, top02, top03)
	star2_result := multiply(bot01, bot02, bot03)
	logger.Info("processing completed", "star1_result", star1_result, "star2_result", star2_result)
}

func ingest_input(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Fields(string(data)), nil
}

func find_common() []matchCount {
	hits := make(map[string]int)
	for _, item := range input {
		hits[item]++
	}

	matches = nil
	for item, count := range hits {
		matches = append(matches, matchCount{
			item:  item,
			count: count,
		})
	}

	slices.SortFunc(matches, func(a, b matchCount) int {
		return b.count - a.count
	})

	for _, match := range matches {
		logger.Debug("match", "item", match.item, "count", match.count)
	}

	return matches
}

func extract_top_three(matches []matchCount) (string, string, string) {
	return matches[0].item, matches[1].item, matches[2].item
}

func extract_bottom_three(matches []matchCount) (string, string, string) {
	n := len(matches)
	return matches[n-3].item, matches[n-2].item, matches[n-1].item
}

func multiply(a, b, c string) int {
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	z, _ := strconv.Atoi(c)
	return x * y * z
}
