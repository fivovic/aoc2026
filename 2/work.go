package main

import (
	"os"
	"slices"
	"strings"
)

func work() {
	input, err := ingest_input(input_file)
	if err != nil {
		logger.Fatal("could not ingest input file", "path", input_file, "err", err)
	}
	logger.Info("input ingested successfully", "path", input_file, "chars", len(input))
	logger.Debug("input content", "lines", input)

	star1_result := work_star1(input)
	star2_result := work_star2(input)
	logger.Info("processing completed", "star1_result", star1_result, "star2_result", star2_result)
}

func work_star1(input string) int {
	stop_current := 0
	dist_total := 0
	for _, stop_next := range input {
		logger.Debug("processing next stop", "stop_current", stop_current, "stop_next", string(stop_next))
		stop_new, dist_stop_next := calc_distance(stop_current, string(stop_next))
		dist_total = dist_total + dist_stop_next
		stop_current = stop_new
		logger.Debug("calculated distance", "dist_stop_next", dist_stop_next, "dist_total", dist_total)
	}

	logger.Debug("star one calculated", "dist_total", dist_total)
	return dist_total
}

func work_star2(input string) int {
	stop_current := 0
	dist_total := 0
	stops_list := strings.Split(input, "")
	for len(stops_list) > 0 {
		stops_rotated := stops_rotate(Config.Stops.All, stop_current)
		stops_list = stops_rearrange(stops_list, stops_rotated)

		stop_next := stops_list[0]
		stops_list = stops_list[1:]

		logger.Debug("found next stop", "stop_current", stop_current, "stop_next", string(stop_next))
		stop_new, dist_stop_next := calc_distance(stop_current, string(stop_next))
		dist_total = dist_total + dist_stop_next
		stop_current = stop_new
		logger.Debug("calculated distance", "dist_stop_next", dist_stop_next, "dist_total", dist_total)
	}

	logger.Debug("star two calculated", "dist_total", dist_total)
	return dist_total
}

func ingest_input(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}

func stops_rotate(stops []string, stop_current int) []string {
	stops_rotated := make([]string, len(stops))
	for i := range stops {
		index := (stop_current - i + len(stops)) % len(stops)
		stops_rotated[i] = stops[index]
	}
	logger.Debug("stops rotated", "stops_rotated", stops_rotated)
	return stops_rotated
}

func stops_rearrange(stops_list, stops_rotated []string) []string {
	rank := make(map[string]int, len(stops_rotated))
	for i, stop := range stops_rotated {
		rank[stop] = i
	}

	stops_rearranged := slices.Clone(stops_list)
	slices.SortFunc(stops_rearranged, func(a, b string) int {
		return rank[a] - rank[b]
	})

	// this is absolute spam
	// logger.Debug("stops stops_rearranged", "stops_rearranged", stops_rearranged)
	return stops_rearranged
}

func calc_distance(stop_current int, stop_next string) (int, int) {
	stops_total := len(Config.Stops.All)

	// calc between stop_current and stop_next
	dist_stop_next := -1
	for i, stop := range Config.Stops.All {
		if stop == stop_next {
			dist_stop_next = i
			break
		}
	}
	dist := (dist_stop_next - stop_current + stops_total) % stops_total

	// if your next stop is the same as your current stop, go the full distance
	if dist == 0 {
		dist = stops_total
	}

	stop_current = dist_stop_next
	return stop_current, dist
}
