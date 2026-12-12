package security

import (
	"bytes"
	"fmt"
	"os"
	"unicode/utf8"

	"golang.org/x/term"
)

func readSecret(prompt string) ([]byte, error) {
	fd := int(os.Stdin.Fd())

	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf(
			"для ввода секрета необходим терминал",
		)
	}

	fmt.Fprint(os.Stderr, prompt)

	secret, err := term.ReadPassword(fd)

	fmt.Fprintln(os.Stderr)

	if err != nil {
		return nil, err
	}

	return secret, nil
}

func readAuthKey() ([]byte, error) {
	key, err := readSecret(
		"Введите Authorization Key: ",
	)

	if err != nil {
		return nil, err
	}

	key = bytes.TrimSpace(key)

	if len(key) == 0 || len(key) > maxKeySize {
		clear(key)

		return nil, fmt.Errorf(
			"недопустимая длина Authorization Key",
		)
	}

	return key, nil
}

func Initialize(path string) error {
	authKey, err := readAuthKey()

	if err != nil {
		return err
	}

	defer clear(authKey)

	password, err := readSecret(
		"Придумайте мастер-пароль: ",
	)

	if err != nil {
		return err
	}

	defer clear(password)

	if utf8.RuneCount(password) < 12 {
		return fmt.Errorf(
			"пароль должен содержать минимум 12 символов",
		)
	}

	confirmation, err := readSecret(
		"Повторите мастер-пароль: ",
	)

	if err != nil {
		return err
	}

	defer clear(confirmation)

	if !bytes.Equal(password, confirmation) {
		return fmt.Errorf("пароли не совпадают")
	}

	fmt.Println("Шифрование ключа...")

	return Save(path, authKey, password)
}

func Resolve(
	mode string,
	plainKey string,
	path string,
) (string, error) {

	switch mode {
	case "plain":
		if plainKey == "" {
			return "", fmt.Errorf(
				"Authorization Key не указан",
			)
		}

		return plainKey, nil

	case "prompt":
		key, err := readAuthKey()

		if err != nil {
			return "", err
		}

		defer clear(key)

		return string(key), nil

	case "encrypted":
		password, err := readSecret(
			"Введите мастер-пароль: ",
		)

		if err != nil {
			return "", err
		}

		defer clear(password)

		fmt.Println("Расшифровка ключа...")

		key, err := Load(path, password)

		if err != nil {
			return "", err
		}

		defer clear(key)

		return string(key), nil

	default:
		return "", fmt.Errorf(
			"неизвестный режим авторизации",
		)
	}
}
