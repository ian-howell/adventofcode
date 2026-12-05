package main

import (
	"fmt"
)

func main() {
	// forest := smallInput
	forest := largeInput

	result := solve(forest)
	fmt.Println(result)
}

func solve(forest []string) int {
	total := 0
	for r, row := range forest {
		for c := range row {
			total += squares(forest, r, c)
		}
	}
	return total
}

func squares(forest []string, topLeftRow, topLeftCol int) int {
	if forest[topLeftRow][topLeftCol] != '#' {
		return 0
	}

	// fmt.Printf("Found a tree in a topleft corner: (%d, %d)\n", topLeftRow, topLeftCol)

	total := 0
	for r := topLeftRow + 1; r < len(forest) && r-topLeftRow+topLeftCol < len(forest[0]); r++ {
		s := r - topLeftRow
		// fmt.Printf("Checking (%d, %d), (%d, %d), and (%d, %d)\n",
		// 	s+topLeftRow, topLeftCol,
		// 	topLeftRow, s+topLeftCol,
		// 	s+topLeftRow, s+topLeftCol,
		// )

		if forest[s+topLeftRow][topLeftCol] == '#' && forest[topLeftRow][s+topLeftCol] == '#' && forest[s+topLeftRow][s+topLeftCol] == '#' {
			total++
		}
	}

	return total
}
