package main

// 46 == dot
// 35 == hash

import (
	"os"
	"strings"
)

type hash_point struct {
	X int
	Y int
}

var input []string
var hashes []hash_point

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
	matrix := matrix_create(input)
	non_rotated_square_count := hash_iterator(matrix)
	return non_rotated_square_count
}

func work_star2(input []string) int {
	matrix := matrix_create(input)
	hash_point_populate(matrix)
	square_count_rotated := hash_rotations()
	return square_count_rotated
}

func ingest_input(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Fields(string(data)), nil
}

func matrix_create(input []string) [][]rune {
	matrix := make([][]rune, len(input))
	for x, line := range input {
		matrix[x] = []rune(line)
	}
	return matrix
}

func hash_iterator(matrix [][]rune) int {
	squares := 0
	for x := 0; x < len(matrix); x++ {
		for y := 0; y < len(matrix[x]); y++ {
			if matrix[x][y] == 35 {
				logger.Debug("C1: found top left corner hash", "x", x, "y", y)
				hash_start := y
				for {
					next_hash := check_next_hash_in_line(matrix, x, hash_start)
					if next_hash == -1 {
						break
					}
					dist := check_distance(y, next_hash) // distance from original
					if check_square(matrix, x, y, dist) {
						squares++
						logger.Debug("found square", "x", x, "y", y, "dist", dist)
					}
					hash_start = next_hash
				}
			}
		}
	}
	return squares
}

func check_square(matrix [][]rune, x, y, dist int) bool {
	corner_bottom_left := false
	corner_bottom_right := false
	square_found := false
	// check out of bounds
	if x+dist >= len(matrix) || y+dist >= len(matrix[x]) {
		return false
	}
	// check bottom left corner
	if matrix[x+dist][y] == 35 {
		logger.Debug("C3: found bottom left corner hash", "x", x+dist, "y", y)
		corner_bottom_left = true
	}
	// check bottom right corner
	if matrix[x+dist][y+dist] == 35 {
		logger.Debug("C4: found bottom right corner hash", "x", x+dist, "y", y+dist)
		corner_bottom_right = true
	}
	if corner_bottom_left && corner_bottom_right {
		square_found = true
	}
	return square_found
}
func check_distance(y, next_hash int) int {
	dist := next_hash - y
	logger.Debug("square side length", "dist", dist)
	return dist
}

func check_next_hash_in_line(matrix [][]rune, x, y int) int {
	for i := y + 1; i < len(matrix[x]); i++ {
		if matrix[x][i] == 35 {
			logger.Debug("C2: found top right corner hash", "x", x, "y", i)
			return i
		}
	}
	return -1
}

func hash_point_populate(matrix [][]rune) {
	hashes = nil
	for x := 0; x < len(matrix); x++ {
		for y := 0; y < len(matrix[x]); y++ {
			if matrix[x][y] == 35 {
				logger.Debug("C1: found top left corner hash", "x", x, "y", y)
				hashes = append(hashes, hash_point{X: x, Y: y})
			}
		}
	}
}

func hash_rotations() int {
	squares := 0
	for i := 0; i < len(hashes); i++ {
		hash_one := hashes[i]
		for j := i + 1; j < len(hashes); j++ {
			hash_two := hashes[j]
			logger.Debug("checking hash pair", "hash_one", hash_one, "hash_two", hash_two)
			diff_x := hash_two.X - hash_one.X
			diff_y := hash_two.Y - hash_one.Y
			rotated_x := -diff_y
			rotated_y := diff_x
			logger.Debug("rotated coordinates", "rotated_x", rotated_x, "rotated_y", rotated_y)
			hash_three := hash_point{X: hash_one.X - diff_y, Y: hash_one.Y + diff_x}
			hash_four := hash_point{X: hash_two.X - diff_y, Y: hash_two.Y + diff_x}
			if hash_exists(hash_three) && hash_exists(hash_four) {
				logger.Debug("an actual rotated square?", "hash_one", hash_one, "hash_two", hash_two, "third_corner", hash_three, "fourth_corner", hash_four)
				squares++
			}
		}
	}
	return squares / 2 // pretend you didn't see the wildy inefficient double counting
}

func hash_exists(checkme hash_point) bool {
	for _, hash := range hashes {
		if hash == checkme {
			return true
		}
	}
	return false
}
