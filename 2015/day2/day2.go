package day2

import (
	"strconv"
	"strings"

	"github.com/arj1211/aoc/util"
)

type box struct {
	length uint8
	width  uint8
	height uint8
}

func getBoxFromLine(line []byte) *box {
	_line := strings.Split(string(line), "x")
	if len(_line) != 3 {
		return &box{0, 0, 0}
	}
	l, lok := strconv.ParseUint(_line[0], 10, 8)
	w, wok := strconv.ParseUint(_line[1], 10, 8)
	h, hok := strconv.ParseUint(_line[2], 10, 8)
	if lok != nil || wok != nil || hok != nil {
		return &box{0, 0, 0}
	}
	return &box{uint8(l), uint8(w), uint8(h)}
}

func (b box) getSurfaceArea() uint32 {
	l := uint32(b.length)
	w := uint32(b.width)
	h := uint32(b.height)
	return 2*l*w + 2*w*h + 2*h*l
}

func (b box) getSmallestSideSurfaceArea() uint16 {
	s1 := min(b.length, b.width)
	s2 := min(max(b.length, b.width), b.height)
	return uint16(s1) * uint16(s2)
}

func (b box) getSmallestFacePerimeter() uint16 {
	s1 := min(b.length, b.width)
	s2 := min(max(b.length, b.width), b.height)
	return 2 * (uint16(s1) + uint16(s2))
}

func (b box) getVolume() uint32 {
	return uint32(b.length) * uint32(b.width) * uint32(b.height)
}

func Run() (int, int, error) {

	var totalArea uint32 = 0
	var totalRibbon uint32 = 0

	util.StreamLines(util.GetInputPath("day2"), func(line []byte) bool {
		b := getBoxFromLine(line)
		totalArea += b.getSurfaceArea() + uint32(b.getSmallestSideSurfaceArea())
		totalRibbon += uint32(b.getSmallestFacePerimeter()) + b.getVolume()
		return true
	})
	return int(totalArea), int(totalRibbon), nil

}
