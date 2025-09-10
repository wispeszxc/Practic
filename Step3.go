package main

import (
	"fmt"
	"math"
)

func circleArea(radius float64) float64 {
	return math.Pi * radius * radius
}

func rectArea(length, width float64) float64 {
	return length * width
}

func triangleArea(base, height float64) float64 {
	return 0.5 * base * height
}

func main() {
	var shapeType string
	fmt.Print("Введите тип фигуры (круг/прямоугольник/треугольник): ")
	fmt.Scanln(&shapeType)

	switch shapeType {
	case "круг":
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
		area := circleArea(radius)
		fmt.Printf("Площадь круга: %.2f\n", area)
	case "прямоугольник":
		var length, width float64
		fmt.Print("Введите длину: ")
		if _, err := fmt.Scanln(&length); err != nil {
			fmt.Println("Ошибка ввода")
			return
		}
		if length <= 0 {
			fmt.Println("Значение должно быть положительным")
			return
		}
		fmt.Print("Введите ширину: ")
		if _, err := fmt.Scanln(&width); err != nil {
			fmt.Println("Ошибка ввода")
			return
		}
		if width <= 0 {
			fmt.Println("Значение должно быть положительным")
			return
		}
		area := rectArea(length, width)
		fmt.Printf("Площадь прямоугольника: %.2f\n", area)
	case "треугольник":
		var base, height float64
		fmt.Print("Введите основание: ")
		if _, err := fmt.Scanln(&base); err != nil {
			fmt.Println("Ошибка ввода")
			return
		}
		if base <= 0 {
			fmt.Println("Значение должно быть положительным")
			return
		}
		fmt.Print("Введите высоту: ")
		if _, err := fmt.Scanln(&height); err != nil {
			fmt.Println("Ошибка ввода")
			return
		}
		if height <= 0 {
			fmt.Println("Значение должно быть положительным")
			return
		}
		area := triangleArea(base, height)
		fmt.Printf("Площадь треугольника: %.2f\n", area)
	default:
		fmt.Println("Неизвестный тип фигуры")
	}
}
