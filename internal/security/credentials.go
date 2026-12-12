package security

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const maxFileSize = 64 * 1024

func Save(
	path string,
	authKey []byte,
	password []byte,
) error {

	encrypted, err := encrypt(authKey, password)

	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(
		encrypted,
		"",
		"    ",
	)

	if err != nil {
		return err
	}

	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0600,
	)

	if err != nil {
		return fmt.Errorf(
			"не удалось создать хранилище: %w",
			err,
		)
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

func Load(
	path string,
	password []byte,
) ([]byte, error) {

	file, err := os.Open(path)

	if err != nil {
		return nil, fmt.Errorf(
			"не удалось открыть хранилище: %w",
			err,
		)
	}

	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(file, maxFileSize+1),
	)

	if err != nil {
		return nil, err
	}

	if len(data) > maxFileSize {
		return nil, fmt.Errorf(
			"слишком большой файл хранилища",
		)
	}

	var encrypted encryptedData

	if err := json.Unmarshal(
		data,
		&encrypted,
	); err != nil {
		return nil, fmt.Errorf(
			"повреждённый формат хранилища",
		)
	}

	return decrypt(encrypted, password)
}
