package storage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxInputFileBytes = 64 * 1024

func writeNew(path string, data []byte) error {
	if err := os.MkdirAll(
		filepath.Dir(path),
		0700,
	); err != nil {
		return err
	}

	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0600,
	)

	if err != nil {
		return err
	}

	_, writeErr := file.Write(data)

	if writeErr == nil {
		writeErr = file.Sync()
	}

	closeErr := file.Close()

	if writeErr != nil || closeErr != nil {
		os.Remove(path)

		return errors.Join(writeErr, closeErr)
	}

	return nil
}

func readRegular(
	path string,
	maxSize int64,
	blockedPaths ...string,
) ([]byte, error) {

	info, err := os.Stat(path)

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf(
			"разрешены только обычные файлы",
		)
	}

	file, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	info, err = file.Stat()

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf(
			"некорректный тип файла",
		)
	}

	for _, blocked := range blockedPaths {
		if blocked == "" {
			continue
		}

		blockedInfo, err := os.Stat(blocked)

		if err == nil && os.SameFile(
			info, blockedInfo,
		) {
			return nil, fmt.Errorf(
				"отправка системного файла запрещена",
			)
		}
	}

	if info.Size() > maxSize {
		return nil, fmt.Errorf(
			"размер файла превышает %d байт",
			maxSize,
		)
	}

	data, err := io.ReadAll(
		io.LimitReader(file, maxSize+1),
	)

	if err != nil {
		return nil, err
	}

	if int64(len(data)) > maxSize {
		return nil, fmt.Errorf(
			"файл превышает допустимый размер",
		)
	}

	return data, nil
}

func ReadText(
	path string,
	blockedPaths ...string,
) (string, error) {

	name := strings.ToLower(
		filepath.Base(path),
	)

	if name == "config.json" ||
		strings.HasPrefix(name, "credentials.enc") ||
		name == ".env" ||
		strings.HasPrefix(name, ".env.") ||
		name == "id_rsa" ||
		name == "id_ed25519" ||
		strings.HasSuffix(name, ".pem") ||
		strings.HasSuffix(name, ".key") {

		return "", fmt.Errorf(
			"этот файл может содержать секретные данные",
		)
	}

	data, err := readRegular(
		path,
		MaxInputFileBytes,
		blockedPaths...,
	)

	if err != nil {
		return "", err
	}

	defer clear(data)

	if !utf8.Valid(data) {
		return "", fmt.Errorf(
			"поддерживаются только файлы в UTF-8",
		)
	}

	text := string(data)

	for _, r := range text {
		if unicode.IsControl(r) &&
			r != '\n' &&
			r != '\r' &&
			r != '\t' {

			return "", fmt.Errorf(
				"файл содержит недопустимые управляющие символы",
			)
		}
	}

	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("файл пустой")
	}

	return text, nil
}
