package main

import "fmt"

func task2() {
	var number uint

	fmt.Print("Введіть натуральне число N: ")
	_, err := fmt.Scan(&number)

	if err != nil {
		fmt.Println("Помилка: будь ласка, введіть дійсне натуральне число.")
		return
	}

	resultString := getRepresentation(number)

	fmt.Println(resultString)
}

// getRepresentation приймає натуральне число N і повертає його представлення
// у вигляді "N = 4k + r" з використанням мапи.
func getRepresentation(n uint) string {
	k := n / 4
	remainder := n % 4

	formatMap := map[uint]string{
		0: fmt.Sprintf("%d = 4 * %d", n, k),
		1: fmt.Sprintf("%d = 4 * %d + 1", n, k),
		2: fmt.Sprintf("%d = 4 * %d + 2", n, k),
		3: fmt.Sprintf("%d = 4 * %d + 3", n, k),
	}

	return formatMap[remainder]
}
