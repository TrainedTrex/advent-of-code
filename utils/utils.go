package utils

import (
	"os"
	"strconv"
	"strings"
)

// ReadString reads path and trims surrounding whitespace.
func ReadString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(data))
}

// ReadLines reads path and splits it into lines (handles \r\n too).
func ReadLines(path string) []string {
	return strings.Split(strings.ReplaceAll(ReadString(path), "\r\n", "\n"), "\n")
}

// ReadInts reads whitespace-separated integers from path.
func ReadInts(path string) []int {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var nums []int
	for _, f := range strings.Fields(string(data)) {
		n, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}
	return nums
}
