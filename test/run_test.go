package test

import (
	"testing"

	"github.com/arj1211/aoc/2015/day1"
	"github.com/arj1211/aoc/2015/day2"
)

func TestDay1(t *testing.T) {
	r1, r2, ok := day1.Run()
	if !ok {
		t.Error("failed")
	}
	t.Logf("Result: %d %d", r1, r2)
}

func TestDay2(t *testing.T) {
	r1, r2, ok := day2.Run()
	if !ok {
		t.Error("failed")
	}
	t.Logf("Result: %d %d", r1, r2)
}
