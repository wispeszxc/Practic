package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Post struct {
	Title string
	ID    int
	Body  string
}

func main() {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts")
	if err != nil {
		fmt.Println("Ошибка HTTP-запроса")
		return
	}
	if resp.StatusCode != 200 {
		fmt.Println("Ошибка сервера:", resp.Status)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Ошибка чтения ответа")
		return
	}

	var posts []Post
	err = json.Unmarshal(body, &posts)
	if err != nil {
		fmt.Println("Ошибка десериализации JSON")
		return
	}
	fmt.Println("Посты с заголовком длиннее 20 символов:")
	count := 0
	for _, p := range posts {
		if len(p.Title) > 20 {
			count++
			fmt.Printf("%d. %s\n", count, p.Title)
		}
	}
	if count == 0 {
		fmt.Println("Посты с заголовком длиннее 20 символов не найдены")
	}
}
