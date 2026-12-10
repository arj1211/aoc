package day3

import (
	"github.com/arj1211/aoc/util"
)

func advancePosition(x int, y int, sym byte) (int, int) {
	a, b := x, y
	switch sym {
	case '>':
		a += 1
	case '<':
		a -= 1
	case 'v':
		b += 1
	case '^':
		b -= 1
	}
	return a, b
}

func Run() (int, int, error) {
	type house struct {
		x int
		y int
	}
	grid := make(map[house]int)
	pos1 := house{0, 0}
	pos2 := house{0, 0}

	cnt1 := 0
	cnt2 := 0
	util.StreamBytes(util.GetInputPath("day3"), func(chunk []byte) bool {

		numMoves := len(chunk)
		i, j := 0, 1

		for numMoves >= 2 {
			// santa
			nextX1, nextY1 := advancePosition(pos1.x, pos1.y, chunk[i])
			grid[pos1]++
			if grid[pos1] == 1 {
				cnt1++
			}
			pos1.x = nextX1
			pos1.y = nextY1
			numMoves--
			i += 2
			// robosanta
			nextX2, nextY2 := advancePosition(pos2.x, pos2.y, chunk[j])
			grid[pos2]++
			if grid[pos2] == 1 {
				cnt2++
			}
			pos2.x = nextX2
			pos2.y = nextY2
			numMoves--
			j += 2
		}
		if numMoves == 1 {
			nextX1, nextY1 := advancePosition(pos1.x, pos1.y, chunk[i])
			grid[pos1]++
			if grid[pos1] == 1 {
				cnt1++
			}
			pos1.x = nextX1
			pos1.y = nextY1
			numMoves--
			i += 2
		}

		return true
	})

	return cnt1, cnt1 + cnt2, nil
}
