package main

import (
	"fmt"
	"math"
)

func task5() {
	matrix := [][]int{
		{2, -5, -4, 8},
		{-4, 7, 3, -1},
		{6, -2, -6, 9},
		{-1, 1, 1, -2},
	}

	fmt.Println("Початкова матриця:")
	for _, row := range matrix {
		fmt.Println(row)
	}

	fmt.Println("------------------------------------")
	analyzeColumns(matrix)
	fmt.Println("------------------------------------")

	results := findGeometricMeanInColumns(matrix)

	if len(results) == 0 {
		fmt.Println("Не знайдено стовпців, які б задовольняли умову.")
	} else {
		fmt.Println("Результати обчислень:")
		for colIndex, geoMean := range results {
			fmt.Printf("Для стовпця %d середнє геометричне модуля негативних елементів: %.3f\n", colIndex, geoMean)
		}
	}
}

// findGeometricMeanInColumns обробляє матрицю згідно з умовою.
// Вона повертає мапу, де ключ - це індекс стовпця, а значення - обчислене середнє геометричне.
func findGeometricMeanInColumns(matrix [][]int) map[int]float64 {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return nil
	}

	numRows := len(matrix)
	numCols := len(matrix[0])
	results := make(map[int]float64)

	for j := 0; j < numCols; j++ {
		productOfEvens := int64(1)

		for i := 0; i < numRows; i++ {
			element := matrix[i][j]
			if element%2 == 0 {
				productOfEvens *= int64(element)
			}
		}

		if productOfEvens > 0 {
			productOfAbsNegatives := 1.0
			countOfNegatives := 0

			for i := 0; i < numRows; i++ {
				element := matrix[i][j]
				if element < 0 {
					productOfAbsNegatives *= math.Abs(float64(element))
					countOfNegatives++
				}
			}

			if countOfNegatives > 0 {
				geometricMean := math.Pow(productOfAbsNegatives, 1.0/float64(countOfNegatives))
				results[j] = geometricMean
			}
		}
	}

	return results
}

// Функція для аналізу, чому той чи інший стовпець підійшов або ні
func analyzeColumns(matrix [][]int) {
	fmt.Println("Детальний аналіз стовпців:")

	if len(matrix) == 0 || len(matrix[0]) == 0 {
		fmt.Println("Матриця порожня.")
		return
	}

	numRows := len(matrix)
	numCols := len(matrix[0])

	for j := 0; j < numCols; j++ {
		fmt.Printf("\n--- Аналіз Стовпця %d ---\n", j)

		var evens []int
		var negatives []int

		for i := 0; i < numRows; i++ {
			element := matrix[i][j]
			if element%2 == 0 {
				evens = append(evens, element)
			}
			if element < 0 {
				negatives = append(negatives, element)
			}
		}

		productOfEvens := int64(1)
		if len(evens) > 0 {
			for _, val := range evens {
				productOfEvens *= int64(val)
			}
			fmt.Printf("Знайдені парні елементи: %v. Їх добуток: %d.\n", evens, productOfEvens)
		} else {
			fmt.Println("Парних елементів не знайдено. Добуток вважається 1 (позитивний).")
		}

		if productOfEvens > 0 {
			fmt.Println("Умова виконана (добуток позитивний).")
			if len(negatives) > 0 {
				fmt.Printf("   Знайдені негативні елементи: %v. Обчислюємо середнє геометричне.\n", negatives)
			} else {
				fmt.Println("   Негативних елементів для обчислення середнього геометричного не знайдено.")
			}
		} else {
			fmt.Printf("Умова не виконана (добуток %d не є позитивним).\n", productOfEvens)
		}
	}
}
