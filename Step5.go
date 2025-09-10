package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Contact struct {
	Name  string
	Email string
	Phone string
}

func main() {
	var contacts []Contact
	content, err := os.ReadFile("contacts.json")
	if err != nil {
		fmt.Println("Ошибка чтения файла")
		return
	}
	err = json.Unmarshal(content, &contacts)
	if err != nil {
		fmt.Println("Ошибка десериализации JSON")
		return
	}
	if len(contacts) == 0 {
		fmt.Println("Контакты не найдены")
		return
	}
	fmt.Println("Все контакты:")
	fmt.Println()
	for i, c := range contacts {
		fmt.Printf("%d. %s, email: %s, телефон: %s\n", i+1, c.Name, c.Email, c.Phone)
	}
	fmt.Println("Контакты с @gmail.com:")
	fmt.Println()
	count := 0
	for _, c := range contacts {
		if strings.Contains(c.Email, "@gmail.com") {
			count++
			fmt.Printf("%d. %s, email: %s, телефон: %s\n", count, c.Name, c.Email, c.Phone)
		}
	}
	if count == 0 {
		fmt.Println("Контакты с @gmail.com не найдены")
	}
}
