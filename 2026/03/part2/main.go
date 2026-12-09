package main

import (
	"fmt"
)

// 4978 is too high
func main() {
	// forest := smallInput // 6
	// forest := wonkyInput // 6
	// forest := somewhatRandomInput // 5
	forest := largeInput

	result := solve(forest)
	fmt.Println(result)
}

func solve(forest []string) int {
	total := 0
	for r, row := range forest {
		for c := range row {
			total += squares(forest, r, c)
			total += wonkySquares(forest, r, c)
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

func wonkySquares(forest []string, r0, c0 int) int {
	if forest[r0][c0] != '#' {
		return 0
	}

	total := 0
	for r := r0 + 1; r < len(forest); r++ {
		for c := c0 + 1; c < len(forest[0]); c++ {
			if isWonky(forest, r0, c0, r, c) {
				total++
			}
		}
	}
	return total
}

func isWonky(forest []string, r0, c0, r1, c1 int) bool {
	if forest[r1][c1] != '#' {
		return false
	}

	dr := r1 - r0
	dc := c1 - c0

	r2 := r1 + dc
	c2 := c1 - dr

	if r2 < 0 || c2 < 0 || r2 >= len(forest) || c2 >= len(forest[0]) || forest[r2][c2] != '#' {
		return false
	}

	r3 := r2 - dr
	c3 := c2 - dc

	if r3 < 0 || c3 < 0 || r3 >= len(forest) || c3 >= len(forest[0]) || forest[r3][c3] != '#' {
		return false
	}

	return true
}
