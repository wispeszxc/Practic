package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type Figure struct {
	ShapeType string
	Area      float64
}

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
	var figures []Figure
	var shapeType string

	if _, err := os.Stat("figures.json"); !os.IsNotExist(err) {
		content, err := os.ReadFile("figures.json")
		if err != nil {
			fmt.Println("Не могу прочитать файл")
		} else {
			err = json.Unmarshal(content, &figures)
			if err != nil {
				fmt.Println("Ошибка десериализации JSON")
			} else if len(figures) > 0 {
				fmt.Println("Загруженные фигуры:")
				for i, f := range figures {
					fmt.Printf("%d. %s, площадь: %.2f\n", i+1, f.ShapeType, f.Area)
				}
			}
		}
	}

	for {
		fmt.Printf("Введите тип фигуры (круг/прямоугольник/треугольник/стоп):\n")
		fmt.Scanln(&shapeType)
		if shapeType == "стоп" {
			break
		}
		switch shapeType {
		case "круг":
			var radius float64
			fmt.Print("Введите радиус:")
			fmt.Scanln(&radius)
			area := circleArea(radius)
			figures = append(figures, Figure{ShapeType: "круг", Area: area})
		case "прямоугольник":
			var length, width float64
			fmt.Print("Введите длину:")
			fmt.Scanln(&length)
			fmt.Print("Введите ширину:")
			fmt.Scanln(&width)
			area := rectArea(length, width)
			figures = append(figures, Figure{ShapeType: "прямоугольник", Area: area})
		case "треугольник":
			var base, height float64
			fmt.Print("Введите основание:")
			fmt.Scanln(&base)
			fmt.Print("Введите высоту:")
			fmt.Scanln(&height)
			area := triangleArea(base, height)
			figures = append(figures, Figure{ShapeType: "треугольник", Area: area})
		default:
			fmt.Println("Неизвестный тип фигуры")
		}
	}

	if len(figures) == 0 {
		fmt.Println("Фигуры не добавлены")
	} else {
		fmt.Println("Фигуры:")
		for i, f := range figures {
			fmt.Printf("%d. %s, площадь: %.2f\n", i+1, f.ShapeType, f.Area)
		}
	}

	data, err := json.Marshal(figures)
	if err != nil {
		fmt.Println("Ошибка сериализации")
		return
	}

	err = os.WriteFile("figures.json", data, 0644)
	if err != nil {
		fmt.Println("Ошибка записи файла")
		return
	}

	content, err := os.ReadFile("figures.json")
	if err != nil {
		fmt.Println("Ошибка чтения файла")
		return
	}
	fmt.Printf("Сохранено в figures.json:\n%s\n", content)
}
