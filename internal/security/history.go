package security

import (
	"bytes"
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const (
	MaxHistoryBytes     = 2 * 1024 * 1024
	MaxHistoryFileBytes = 4 * 1024 * 1024

	historyAAD = "giga-portable:history:v1"
)

func SealHistory(
	data, password []byte,
) ([]byte, error) {

	if utf8.RuneCount(password) < 12 {
		return nil, fmt.Errorf(
			"пароль истории слишком короткий",
		)
	}

	encrypted, err := encryptData(
		data,
		password,
		MaxHistoryBytes,
		historyAAD,
	)

	if err != nil {
		return nil, err
	}

	return json.MarshalIndent(encrypted, "", "    ")
}

func OpenHistory(
	data, password []byte,
) ([]byte, error) {

	if len(data) > MaxHistoryFileBytes {
		return nil, fmt.Errorf(
			"слишком большой файл истории",
		)
	}

	var encrypted encryptedData

	if err := json.Unmarshal(
		data,
		&encrypted,
	); err != nil {
		return nil, fmt.Errorf(
			"некорректный формат истории",
		)
	}

	return decryptData(
		encrypted,
		password,
		MaxHistoryBytes,
		historyAAD,
	)
}

func ReadHistoryPassword(
	confirm bool,
) ([]byte, error) {

	password, err := readSecret(
		"Введите пароль истории: ",
	)

	if err != nil {
		return nil, err
	}

	if !confirm {
		return password, nil
	}

	if utf8.RuneCount(password) < 12 {
		clear(password)

		return nil, fmt.Errorf(
			"пароль должен содержать минимум 12 символов",
		)
	}

	repeated, err := readSecret(
		"Повторите пароль истории: ",
	)

	if err != nil {
		clear(password)
		return nil, err
	}

	defer clear(repeated)

	if !bytes.Equal(password, repeated) {
		clear(password)
		return nil, fmt.Errorf("пароли не совпадают")
	}

	return password, nil
}
