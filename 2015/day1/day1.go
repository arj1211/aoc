package day1

import (
	"github.com/arj1211/aoc/util"
)

func Run() (int, int, bool) {

	path := util.GetInputPath("day1")

	floor, firstPosBasement := 0, 0

	util.StreamBytes(path, func(chunk []byte) bool {
		for pos, b := range chunk {
			switch b {
			case '(':
				floor++
			case ')':
				floor--
			}

			if floor == -1 && firstPosBasement == 0 {
				firstPosBasement = pos + 1
			}
		}
		return true
	})

	return floor, firstPosBasement, true
}
