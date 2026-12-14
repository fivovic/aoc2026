package main

import (
	"fmt"
	"os"
	"strings"
)

var input []string

type Point struct {
	name string
	x    int
	y    int
}

func work() {
	var err error
	input, err = ingest_input(input_file)
	if err != nil {
		logger.Fatal("could not ingest input file", "path", input_file, "err", err)
	}
	logger.Info("input ingested successfully", "path", input_file, "lines", len(input))

	star1_result := work_star1(input)
	// star2_result := work_star2(input)
	logger.Info("processing completed", "star1_result", star1_result)
}

func work_star1(input []string) Point {
	known := build_base(input)
	logger.Info("known points built", "count", len(known))
	iter := 1
	for {
		if shovel, ok := known["SHOVEL"]; ok {
			logger.Debug("shovel found", "iter", iter, "point", shovel)
			break
		}
		known = build_secondary(input, known)
		logger.Debug("secondary points built", "iter", iter, "count", len(known))
		known = build_between(input, known)
		logger.Debug("between points built", "iter", iter, "count", len(known))
		iter++
	}
	logger.Info("all secondary/between points built", "count", len(known))
	return known["SHOVEL"]
}

func work_star2(input []string) Point {
	known := build_base(input)
	logger.Info("known points built", "count", len(known))
	iter := 1
	for {
		if x, ok := known["X"]; ok {
			logger.Debug("X found", "iter", iter, "point", x)
			break
		}
		known = build_secondary(input, known)
		logger.Info("secondary points built", "iter", iter, "count", len(known))
		known = build_between(input, known)
		logger.Info("between points built", "iter", iter, "count", len(known))
		iter++
	}
	logger.Info("all secondary/between points built", "count", len(known))
	return known["X"]
}

func ingest_input(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Split(strings.TrimSpace(string(data)), "\n"), nil
}

func build_base(input []string) map[string]Point {
	known_points := make(map[string]Point)
	for _, line := range input {
		var name string
		var point Point
		if _, err := fmt.Sscanf(line, "%s is at %d,%d", &point.name, &point.x, &point.y); err == nil {
			known_points[point.name] = point
			logger.Debug("added known point", "name", name, "point", point)
		}
	}
	return known_points
}

func build_secondary(input []string, point_list map[string]Point) map[string]Point {
	for _, line := range input {
		var p2, p1 string
		var point_diff Point
		if _, err := fmt.Sscanf(line, "%s is %d,%d from %s", &p2, &point_diff.x, &point_diff.y, &p1); err == nil {
			logger.Debug("found secondary point", "p2", p2, "p1", p1, "diff", point_diff)
			// build forwards
			if known, ok := point_list[p1]; ok {
				point_new := Point{
					name: p2,
					x:    point_list[p1].x + point_diff.x,
					y:    point_list[p1].y + point_diff.y,
				}
				point_list[p2] = point_new
				logger.Debug("calculated secondary point", "p1", known, "p2", point_new)
			} else {
				logger.Debug("skipped secondary point due to missing base")
			}
			// build backwards
			if known, ok := point_list[p2]; ok {
				point_new := Point{
					name: p1,
					x:    point_list[p2].x - point_diff.x,
					y:    point_list[p2].y - point_diff.y,
				}
				point_list[p1] = point_new
				logger.Debug("calculated secondary point", "p1", point_new, "p2", known)
			} else {
				logger.Debug("skipped secondary point due to missing new")
			}
		}
	}
	return point_list
}

func build_between(input []string, point_list map[string]Point) map[string]Point {
	for _, line := range input {
		var p1, pb1, pb2 string
		if _, err := fmt.Sscanf(line, "%s is between %s and %s", &p1, &pb1, &pb2); err == nil {
			logger.Debug("found between point", "p1", p1, "pb1", pb1, "pb2", pb2)
			// check known points
			known_p1, ok_p1 := point_list[p1]
			known_pb1, ok_pb1 := point_list[pb1]
			known_pb2, ok_pb2 := point_list[pb2]

			switch {
			case ok_pb1 && ok_pb2 && !ok_p1:
				point_new := Point{
					name: p1,
					x:    (known_pb1.x + known_pb2.x) / 2,
					y:    (known_pb1.y + known_pb2.y) / 2,
				}
				point_list[p1] = point_new
				logger.Debug("calculated between point", "pb1", known_pb1, "pb2", known_pb2, "p_new", point_new)
			case ok_p1 && ok_pb1 && !ok_pb2:
				point_new := Point{
					name: pb2,
					x:    2*known_p1.x - known_pb1.x,
					y:    2*known_p1.y - known_pb1.y,
				}
				point_list[pb2] = point_new
				logger.Debug("calculated between point (pb1 only)", "p1", known_p1, "pb1", known_pb1, "pb2_new", point_new)
			case ok_p1 && ok_pb2 && !ok_pb1:
				point_new := Point{
					name: pb1,
					x:    2*known_p1.x - known_pb2.x,
					y:    2*known_p1.y - known_pb2.y,
				}
				point_list[pb1] = point_new
				logger.Debug("calculated between point (pb2 only)", "p1", known_p1, "pb2", known_pb2, "pb1_new", point_new)
			}
		}
	}
	return point_list
}
