package test

import (
	"testing"

	"github.com/arj1211/aoc/2015/day1"
	"github.com/arj1211/aoc/2015/day2"
	"github.com/arj1211/aoc/2015/day3"
	"github.com/arj1211/aoc/2015/day4"
)

func TestDay1(t *testing.T) {
	part1, part2, err := day1.Run()
	if err != nil {
		t.Error("failed:", err)
	}
	t.Logf("Result: %d %d", part1, part2)
}

func TestDay2(t *testing.T) {
	part1, part2, err := day2.Run()
	if err != nil {
		t.Error("failed:", err)
	}
	t.Logf("Result: %d %d", part1, part2)
}

func TestDay3(t *testing.T) {
	part1, part2, err := day3.Run()
	if err != nil {
		t.Error("failed:", err)
	}
	t.Logf("Result: %d %d", part1, part2)
}

func TestDay4(t *testing.T) {
	part1, part2, err := day4.Run()
	if err != nil {
		t.Error("failed:", err)
	}
	t.Logf("Result: %d %d", part1, part2)
}
