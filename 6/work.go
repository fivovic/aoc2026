package main

import (
	"os"
	"strconv"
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

	star1_result := work_star1(input)
	star2_result := work_star2(input)
	logger.Info("processing completed", "star1_result", star1_result, "star2_result", star2_result)
}

func work_star1(input []string) int {
	var mid = 0

	connections := build_connections(input)
	for len(connections) > 1 {
		edges := build_edges(connections)
		trim_connections(edges, connections)
	}
	for x := range connections {
		mid = x
	}

	return mid
}

func work_star2(input []string) int {
	connections := build_connections(input)
	puzzle := build_puzzle(connections)
	answer := get_coords(puzzle)
	return answer
}

func ingest_input(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Fields(string(data)), nil
}

func build_connections(input []string) map[int]map[int]bool {
	connections := make(map[int]map[int]bool)

	for _, line := range input {
		parts := strings.Split(line, "-")
		base, _ := strconv.Atoi(parts[0])
		// check if it already exists
		if connections[base] == nil {
			connections[base] = make(map[int]bool)
		}
		for _, conn := range strings.Split(parts[1], ",") {
			link, _ := strconv.Atoi(conn)
			// check if it already exists
			if connections[link] == nil {
				connections[link] = make(map[int]bool)
			}
			// mark the links
			connections[base][link] = true
			connections[link][base] = true
			logger.Debug("bidirectional connection added", "a", base, "b", link)
		}
	}

	return connections
}

func build_edges(connections map[int]map[int]bool) []int {
	counts := make(map[int]int)
	edges := make([]int, 0)
	for base, link := range connections {
		counts[len(link)]++
		if len(link) == 2 || len(link) == 3 {
			edges = append(edges, base)
		}
	}
	logger.Info("link counts", "counts", counts)
	logger.Debug("edges built", "edges", edges)
	return edges
}

func trim_connections(edges []int, connections map[int]map[int]bool) {
	for _, edge := range edges {
		for conn := range connections[edge] {
			delete(connections[conn], edge)
		}
		delete(connections, edge)
		logger.Debug("connection trimmed", "edge", edge)
	}
	logger.Info("connections trimmed", "points", len(edges))
}

func build_puzzle(connections map[int]map[int]bool) int {
	return 0
}

func get_coords(puzzle int) int {
	return 0
}
