package day4

import (
	"crypto/md5"
	"encoding/hex"
	"strconv"
	"strings"
)

const _SECRET string = "ckczppom"

func getMD5(secret string, n uint64) string {
	s := secret + strconv.FormatUint(n, 10)
	hash := md5.Sum([]byte(s))
	md5String := hex.EncodeToString(hash[:])
	return md5String
}

func startsWithNZeros(s string, n int) bool {
	if len(s) < n || s[:n] != strings.Repeat("0", n) {
		return false
	}
	return true
}

func Run() (int, int, error) {
	var n5 uint64 = 0
	var n6 uint64 = 0
	result5, result6 := false, false
	for !result5 || !result6 {
		if !result5 {
			n5++
			hash5 := getMD5(_SECRET, n5)
			result5 = startsWithNZeros(hash5, 5)
		}
		if !result6 {
			n6++
			hash6 := getMD5(_SECRET, n6)
			result6 = startsWithNZeros(hash6, 6)
		}

	}
	return int(n5), int(n6), nil
}
