package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

func main() {
	fmt.Println("==============================")
	fmt.Println("   GigaChat Portable v0.1.0  ")
	fmt.Println("==============================")
	fmt.Println()

	fmt.Print("Введите ключ авторизации: ")

	keyBytes, err := term.ReadPassword(int(os.Stdin.Fd()))

	fmt.Println()
	if err != nil {
		fmt.Println("Ошибка при вводе ключа:", err)
		return
	}

	authKey := strings.TrimSpace(string(keyBytes))

	if authKey == "" {
		fmt.Println("Ключ авторизации не может быть пустым.")
		return
	}

	client, err := newHTTPClient()
		if err != nil {
			fmt.Println("Ошибка при создании HTTP клиента:", err)
			return
		}

		fmt.Println("[OK] HTTP-клиент создан")
		fmt.Println("[...] Подключение к GigaChat API")

		token, err := getAccessToken(client, authKey)

		if err != nil {
			fmt.Println("[ERROR]", err)
			return
		}

		fmt.Println("[OK] Авторизация успешна")
		fmt.Println("[OK] Access Token получен")

		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Вы > ")

		question, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Ошибка ввода:", err)
			return
		}

		question = strings.TrimSpace(question)

		 
		if question == "" {
			fmt.Println("Запрос не может быть пустым.")
			return
		}

		fmt.Println()
		fmt.Println("Генерация ответа...")

		answer, err := sendMessage(client, token.AccessToken, question)
		if err != nil {
			fmt.Println("[ERROR]", err)
			return
		}

		fmt.Println()
		fmt.Println("GigaChat >")
		fmt.Println(answer)
	}
