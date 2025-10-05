package main

import "fmt"

func task4() {
	initialSlice := []int{8, -3, 5, 0, -1, 10, 7, -4}

	fmt.Printf("Початковий масив: %v\n", initialSlice)
	fmt.Println("------------------------------------")

	sliceWithoutEvens := removeEven(initialSlice)
	fmt.Printf("1. Видалення парних елементів:\n   Результат: %v\n", sliceWithoutEvens)
	fmt.Println("------------------------------------")

	k := 3
	elementsToAdd := []int{99, 100, 101}
	fmt.Printf("2. Додавання %d елементів (%v) в кінець:\n", k, elementsToAdd)
	sliceWithAddedElements := addElementsToEnd(initialSlice, elementsToAdd)
	fmt.Printf("   Результат: %v\n", sliceWithAddedElements)
	fmt.Println("------------------------------------")

	rearranged := rearrangeSlice(initialSlice)
	fmt.Printf("3. Перестановка (позитивні спочатку, негативні вкінці):\n   Результат: %v\n", rearranged)
	fmt.Println("------------------------------------")

	fmt.Println("4. Пошук першого негативного елемента:")
	value, index := findFirstNegative(initialSlice)
	if index != -1 {
		fmt.Printf("   Знайдено елемент %d на позиції (індекс) %d.\n", value, index)
	} else {
		fmt.Println("   Негативних елементів у масиві не знайдено.")
	}
	fmt.Println("------------------------------------")

	positiveSlice := []int{1, 2, 3, 4, 5}
	fmt.Printf("Пошук в масиві %v:\n", positiveSlice)
	_, index2 := findFirstNegative(positiveSlice)
	if index2 != -1 {
		fmt.Printf("   Знайдено елемент %d на позиції (індекс) %d.\n", value, index)
	} else {
		fmt.Println("   Негативних елементів у масиві не знайдено.")
	}
}

// removeEven повертає новий зріз, що містить тільки непарні елементи з початкового.
func removeEven(input []int) []int {
	result := make([]int, 0)

	for _, value := range input {
		if value%2 != 0 {
			result = append(result, value)
		}
	}
	return result
}

// addElementsToEnd додає K елементів в кінець зрізу.
func addElementsToEnd(input []int, elementsToAdd []int) []int {
	result := append(input, elementsToAdd...)
	return result
}

// rearrangeSlice переставляє позитивні елементи (і нуль) на початок, а негативні - в кінець.
func rearrangeSlice(input []int) []int {
	positives := make([]int, 0)
	negatives := make([]int, 0)

	for _, value := range input {
		if value >= 0 {
			positives = append(positives, value)
		} else {
			negatives = append(negatives, value)
		}
	}
	return append(positives, negatives...)
}

// findFirstNegative шукає перший негативний елемент.
// Повертає значення елемента та його індекс.
// Якщо негативного елемента не знайдено, повертає 0 та індекс -1.
func findFirstNegative(input []int) (value int, index int) {
	for i, v := range input {
		if v < 0 {
			return v, i
		}
	}
	return 0, -1
}
