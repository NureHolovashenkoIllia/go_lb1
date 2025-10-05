package main

import (
	"fmt"
	"strings"
)

func task7() {
	fmt.Println("--- 1. Обробка масиву структур ---")

	staff := []Employee{
		{Name: "Іван Петренко", Salary: 35000.0, Experience: 5},
		{Name: "Ольга Семенова", Salary: 28000.0, Experience: 2},
		{Name: "Максим Іванов", Salary: 45000.0, Experience: 8},
		{Name: "Анна Ковальчук", Salary: 25000.0, Experience: 1},
	}

	fmt.Println("Повний список співробітників:")
	for _, emp := range staff {
		fmt.Printf("  - Ім'я: %s, Стаж: %d\n", emp.Name, emp.Experience)
	}

	juniors := findJuniorEmployees(staff, 3)

	fmt.Println("\nЗнайдені співробітники зі стажем менше 3 років:")
	for _, emp := range juniors {
		fmt.Printf("  - Ім'я: %s, Зарплата: %.2f, Стаж: %d\n", emp.Name, emp.Salary, emp.Experience)
	}

	fmt.Println("\n" + strings.Repeat("=", 40) + "\n")

	fmt.Println("--- 2. Обробка масиву рядків ---")

	words := []string{"мова", "прог", "раму", "вання", "Go"}
	fmt.Printf("Початковий масив: %v\n", words)

	result := concatRange(words, 1, 3)
	fmt.Println("Результат:", result)
}

type Employee struct {
	Name       string
	Salary     float64
	Experience int
}

// findJuniorEmployees шукає співробітників зі стажем менше заданого.
func findJuniorEmployees(employees []Employee, maxExperience int) []Employee {
	var juniorEmployees []Employee

	for _, emp := range employees {
		if emp.Experience < maxExperience {
			juniorEmployees = append(juniorEmployees, emp)
		}
	}

	return juniorEmployees
}

// concatRange об’єднує рядки від індексу k1 до k2 включно
func concatRange(arr []string, k1, k2 int) string {
	if k1 < 0 || k2 >= len(arr) || k1 > k2 {
		return ""
	}

	return strings.Join(arr[k1:k2+1], "")
}
