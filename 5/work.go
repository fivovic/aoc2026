package main

import (
	"math"
	"os"
	"strconv"
	"strings"
	"fmt"
)

var input []string
var ops = []func(float64) float64{
	append_nine,
	replace_zero_to_two,
	replace_one_to_nine,
	multiply_by_seven,
	backspace,
	divide_by_two,
	multiply_by_eight,
	append_four,
	octal,
}
var start float64 = 0
var cutoff bool

func work() {
	var err error
	input, err = ingest_input(input_file)
	if err != nil {
		logger.Fatal("could not ingest input file", "path", input_file, "err", err)
	}
	logger.Info("input ingested successfully", "path", input_file, "lines", len(input))

	star1_result := work_star1(input)
	star2_result := fmt.Sprintf("%.0f", work_star2(input))
	logger.Info("processing completed", "star1_result", star1_result, "star2_result", star2_result)
}

func work_star1(input []string) float64 {
	var sum float64
	var outcomes = make(map[float64]bool)
	cutoff = false

	for _, first := range ops {
		for _, second := range ops {
			for _, third := range ops {
				outcome := third(second(first(start)))
				outcomes[outcome] = true
			}
		}
	}

	unique_numbers := len(outcomes)
	current := 1
	for outcome := range outcomes {
		sum += outcome
		logger.Debug("summing...", "current", current, "total", unique_numbers, "outcome", outcome, "sum", sum)
		current++
	}

	logger.Debug("work_star1", "unique_numbers", unique_numbers, "sum", sum)
	return sum
}

func work_star2(input []string) float64 {
	var sum float64
	cutoff = true
	outcomes := make(map[float64]struct{})
	iter := map[float64]struct{}{start: {}}

	for len(iter) > 0 {
    next := make(map[float64]struct{})

    for number := range iter {
        for _, operation := range ops {
            result := operation(number)
            if _, exists := outcomes[result]; exists {
                continue
            }
            outcomes[result] = struct{}{}
            next[result] = struct{}{}
        }
    }

    logger.Debug("crunching the numbers", "current_iter_size", len(iter), "next_iter_size", len(next), "total_unique_outcomes", len(outcomes))
    iter = next
	}

	unique_numbers := len(outcomes)
	current := 1
	for outcome := range outcomes {
		sum += outcome
		logger.Debug("summing...", "current", current, "total", unique_numbers, "outcome", outcome, "sum", sum)
		current++
	}

	logger.Debug("work_star2", "unique_numbers", unique_numbers, "sum", sum)
	return sum
}

func check_cutoff(before float64, after float64) float64 {
	if math.Abs(after) >= 10000 {
		logger.Debug("check_cutoff", "trigger", true)
		return before
	}

	logger.Debug("check_cutoff", "trigger", false)
	return after
}

func append_nine(x float64) float64 {
	before := strconv.FormatFloat(x, 'f', 0, 64)
	op := before + "9"
	after, err := strconv.ParseFloat(op, 64)
	if err != nil {
		panic(err)
	}
	logger.Debug("append_nine", "before", before, "after", after)
	if cutoff {
		after = check_cutoff(x, after)
	}
	return after
}

func replace_zero_to_two(x float64) float64 {
	before := strconv.FormatFloat(x, 'f', 0, 64)
	op := strings.ReplaceAll(before, "0", "2")
	after, err := strconv.ParseFloat(op, 64)
	if err != nil {
		panic(err)
	}
	logger.Debug("replace_zero_to_two", "before", before, "after", after)
	return after
}

func replace_one_to_nine(x float64) float64 {
	before := strconv.FormatFloat(x, 'f', 0, 64)
	op := strings.ReplaceAll(before, "1", "9")
	after, err := strconv.ParseFloat(op, 64)
	if err != nil {
		panic(err)
	}
	logger.Debug("replace_one_to_nine", "before", before, "after", after)
	return after
}

func multiply_by_seven(x float64) float64 {
	before := x
	after := before * 7
	logger.Debug("multiply_by_seven", "before", x, "after", after)
	if cutoff {
		after = check_cutoff(x, after)
	}
	return after
}

func backspace(x float64) float64 {
	before := strconv.FormatFloat(x, 'f', 0, 64)
	op := before[:len(before)-1]
	if op == "" || op == "-" {
		op = "0"
	}
	after, err := strconv.ParseFloat(op, 64)
	if err != nil {
		panic(err)
	}
	logger.Debug("backspace", "before", before, "after", after)
	return after
}

func divide_by_two(x float64) float64 {
	before := x
	op := before / 2
	after := math.Trunc(op)
	logger.Debug("divide_by_two", "before", x, "after", after)
	return after
}

func multiply_by_eight(x float64) float64 {
	before := x
	after := before * 8
	logger.Debug("multiply_by_eight", "before", x, "after", after)
	if cutoff {
		after = check_cutoff(x, after)
	}
	return after
}

func append_four(x float64) float64 {
	before := strconv.FormatFloat(x, 'f', 0, 64)
	op := before + "4"
	after, err := strconv.ParseFloat(op, 64)
	if err != nil {
		panic(err)
	}
	logger.Debug("append_four", "before", before, "after", after)
	if cutoff {
		after = check_cutoff(x, after)
	}
	return after
}

func octal(x float64) float64 {
	before := int64(x)
	op := strconv.FormatInt(int64(before), 8)
	after, _ := strconv.ParseFloat(op, 64)
	logger.Debug("octal", "before", x, "after", after)
	if cutoff {
		after = check_cutoff(x, after)
	}
	return after
}

func ingest_input(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return strings.Fields(string(data)), nil
}
