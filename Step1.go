package main

import (
	"fmt"
	"math"
)

func main() {
	var radius float64
	fmt.Print("Введите радиус: ")
	if _, err := fmt.Scanln(&radius); err != nil {
		fmt.Println("Ошибка ввода")
		return
	}
	if radius <= 0 {
		fmt.Println("Значение должно быть положительным")
		return
	}
	area := math.Pi * radius * radius
	fmt.Printf("Площадь круга: %.2f\n", area)
}
