package day5

import (
	"strings"

	"github.com/arj1211/aoc/util"
)

func hasVowels(s string) bool {
	cnt := 0
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'a', 'e', 'i', 'o', 'u':
			cnt++
		}
		if cnt >= 3 {
			return true
		}
	}
	return false
}

func hasDoubleLetter(s string) bool {
	if len(s) <= 1 {
		return false
	}
	if len(s) == 2 && s[0] != s[1] {
		return false
	}
	for ptr := 1; ptr < len(s); ptr++ {
		if s[ptr] == s[ptr-1] {
			return true
		}
	}
	return false
}

func hasDoubleLetterPair(s string) bool {
	if len(s) <= 3 {
		return false
	}
	m := make(map[string]int)
	maxCount := 0
	for ptr := 3; ptr <= len(s); ptr += 2 {
		triple := s[ptr-3 : ptr]
		pair1 := triple[:2]
		pair2 := triple[1:3]
		if pair1 != pair2 {
			m[pair1]++
			maxCount = max(m[pair1], maxCount)
		}
		m[pair2]++
		maxCount = max(m[pair2], maxCount)
		if maxCount >= 2 {
			return true
		}
	}
	return false
}

func hasSandwichLetter(s string) bool {
	if len(s) <= 2 {
		return false
	}
	for ptr := 2; ptr < len(s); ptr++ {
		if s[ptr] == s[ptr-2] {
			return true
		}
	}
	return false
}

func hasForbiddenPair(s string) bool {
	if len(s) <= 1 {
		return false
	}
	forbidden := []string{"ab", "cd", "pq", "xy"}
	for _, substr := range forbidden {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}

func Run() (int, int, error) {
	niceCount1, niceCount2 := 0, 0
	util.StreamLines(util.GetInputPath("day5"), func(line []byte) bool {
		s := string(line)
		if hasVowels(s) && hasDoubleLetter(s) && !hasForbiddenPair(s) {
			niceCount1++
		}
		if hasDoubleLetterPair(s) && hasSandwichLetter(s) {
			niceCount2++
		}
		return true
	})
	return niceCount1, niceCount2, nil
}
