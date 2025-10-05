package main

import (
	"fmt"
	"math"
	"strings"
)

func task3() {
	const a float64 = 2.4
	const startX float64 = -3.0
	const endX float64 = 3.0
	const step float64 = 0.5

	const col1Width = 10
	const col2Width = 14

	line := "├" + strings.Repeat("─", col1Width+2) + "┼" + strings.Repeat("─", col2Width+2) + "┤"

	fmt.Printf("┌%s┬%s┐\n", strings.Repeat("─", col1Width+2), strings.Repeat("─", col2Width+2))
	fmt.Printf("│ %-*s │ %-*s │\n", col1Width, "    x", col2Width, "      z")
	fmt.Println(line)

	for x := startX; x <= endX; x += step {
		z := calculateZ(x, a)

		if math.IsNaN(z) {
			fmt.Printf("│ %*.2f │ %-*s │\n", col1Width, x, col2Width, "  невизначено")
		} else {
			fmt.Printf("│ %*.2f │ %*.4f │\n", col1Width, x, col2Width, z)
		}

		if x < endX {
			fmt.Println(line)
		}
	}

	fmt.Printf("└%s┴%s┘\n", strings.Repeat("─", col1Width+2), strings.Repeat("─", col2Width+2))
}

// calculateZ обчислює значення функції z = (a^x * ln|x + 2^3|) / (x + 1)
// Вона повертає результат обчислення або NaN (Not a Number), якщо функція невизначена.
func calculateZ(x, a float64) float64 {
	if x == -1.0 {
		return math.NaN()
	}

	logArgument := math.Abs(x + 8)
	numerator := math.Pow(a, x) * math.Log(logArgument)
	denominator := x + 1

	return numerator / denominator
}
