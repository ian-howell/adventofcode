package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	nums := getInput()
	result := solve(nums)
	fmt.Println(result)
}

type Frequency struct{ value, count int }

func getInput() map[int]int {
	nums := map[int]int{}
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		nums[atoi(s.Text())]++
	}
	return nums
}

func atoi(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func solve(nums map[int]int) int {
	frequencies := toFrequencies(nums)
	slices.SortFunc(frequencies, func(x, y Frequency) int {
		if x.count > y.count {
			return -1
		}
		return 1
	})
	return frequencies[0].value * frequencies[1].value * frequencies[2].value
}

func toFrequencies(nums map[int]int) []Frequency {
	pairs := make([]Frequency, 0, len(nums))
	for k, v := range nums {
		pairs = append(pairs, Frequency{k, v})

	}
	return pairs
}
