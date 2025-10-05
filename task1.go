package main

import (
	"fmt"
	"math"
)

func task1() {
	var choice int
	var value float64

	fmt.Println("Оберіть тип конвертації:")
	fmt.Println("1: З радіанів у градуси")
	fmt.Println("2: З градусів у радіани")
	fmt.Print("Ваш вибір: ")
	fmt.Scan(&choice)

	fmt.Print("Введіть значення для конвертації: ")
	fmt.Scan(&value)

	var result float64
	var err error

	if choice == 1 {
		result, err = convertAngle(value, "toDegrees")
		if err != nil {
			fmt.Println("Помилка:", err)
		} else {
			fmt.Printf("%.2f радіан = %.2f градусів\n", value, result)
		}
	} else if choice == 2 {
		result, err = convertAngle(value, "toRadians")
		if err != nil {
			fmt.Println("Помилка:", err)
		} else {
			fmt.Printf("%.2f градусів = %.2f радіан\n", value, result)
		}
	} else {
		fmt.Println("Невірний вибір. Будь ласка, запустіть програму знову і виберіть 1 або 2.")
	}
}

// convertAngle здійснює переведення величин з радіанної міри в градусну або навпаки.
// value: значення кута для конвертації.
// conversionType: тип конвертації ("toDegrees" або "toRadians").
func convertAngle(value float64, conversionType string) (float64, error) {
	switch conversionType {
	case "toDegrees":
		// градуси = радіани * (180 / π)
		return value * (180 / math.Pi), nil
	case "toRadians":
		// радіани = градуси * (π / 180)
		return value * (math.Pi / 180), nil
	default:
		return 0, fmt.Errorf("неправильний тип конвертації: %s", conversionType)
	}
}
