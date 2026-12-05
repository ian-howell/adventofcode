package main

import (
	"fmt"
	"testing"
)

func TestDistance(t *testing.T) {
	tests := []struct {
		from, to, expected int
	}{
		{0, 0, 6},
		{1, 1, 6},
		{2, 2, 6},
		{3, 3, 6},
		{4, 4, 6},
		{5, 5, 6},

		{0, 1, 1},
		{0, 2, 2},
		{1, 2, 1},

		{1, 0, 5},
		{2, 1, 5},
		{5, 0, 1},
		{5, 1, 2},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			got := distance(tt.from, tt.to)
			if got != tt.expected {
				t.Errorf("got distance(%d, %d) = %d, expected %d", tt.from, tt.to, got, tt.expected)
			}
		})

	}
}
