package utils

import (
	"os"
	"strconv"
	"strings"
)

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
