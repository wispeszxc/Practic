/////////HTTP-клиент для API (посты)
////////Связывание постов и пользователей

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Post struct {
	Title  string
	UserID int
}
type User struct {
	ID   int
	Name string
}

func main() {
	postsResp, err := http.Get("https://jsonplaceholder.typicode.com/posts") /////////HTTP-клиент для API (посты)
	if err != nil {
		fmt.Println("Ошибка HTTP-запроса")
		return
	}
	if postsResp.StatusCode != 200 {
		fmt.Println("Ошибка сервера:", postsResp.Status)
		return
	}

	defer postsResp.Body.Close()
	postsBody, err := io.ReadAll(postsResp.Body)
	if err != nil {
		fmt.Println("Ошибка чтения")
		return
	}

	usersResp, err := http.Get("https://jsonplaceholder.typicode.com/users") /////////HTTP-клиент для API (посты)

	if err != nil {
		fmt.Println("Ошибка HTTP-запроса")
		return
	}
	if usersResp.StatusCode != 200 {
		fmt.Println("Ошибка сервера:", usersResp.Status)
		return
	}

	defer usersResp.Body.Close()
	usersBody, err := io.ReadAll(usersResp.Body)
	if err != nil {
		fmt.Println("Ошибка чтения")
		return
	}

	var posts []Post
	err = json.Unmarshal(postsBody, &posts)
	if err != nil {
		fmt.Println("Ошибка десериализации постов")
		return
	}

	var users []User
	err = json.Unmarshal(usersBody, &users)
	if err != nil {
		fmt.Println("Ошибка десериализации Юзеров")
		return
	}
	count := 0
	fmt.Println("Посты с заголовком длиннее 20 символов и их авторы:")
	for _, p := range posts { /////////////////////Связывание постов и пользователей
		for _, u := range users {
			if p.UserID == u.ID {
				if len(p.Title) > 20 {
					count++
					fmt.Printf("%d. %s, автор: %s\n", count, p.Title, u.Name)
				}
			}

		}
	}
	if count == 0 {
		fmt.Println("Посты с заголовком длиннее 20 символов не найдены")
	}
}
