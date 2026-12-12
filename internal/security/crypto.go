package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"

	"golang.org/x/crypto/argon2"
)

const (
	formatVersion = 1
	saltSize      = 16
	keySize       = 32
	maxKeySize    = 8192

	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 4

	associatedData = "giga-portable:credentials:v1"
)

type encryptedData struct {
	Version    int    `json:"version"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

func deriveKey(password, salt []byte) []byte {
	return argon2.IDKey(
		password,
		salt,
		argonTime,
		argonMemory,
		argonThreads,
		keySize,
	)
}

func encryptData(
	plaintext []byte,
	password []byte,
	maxSize int,
	aad string,
) (encryptedData, error) {

	if len(plaintext) == 0 || len(plaintext) > maxSize {
		return encryptedData{}, fmt.Errorf(
			"недопустимый размер шифруемых данных",
		)
	}

	salt := make([]byte, saltSize)

	if _, err := rand.Read(salt); err != nil {
		return encryptedData{}, err
	}

	key := deriveKey(password, salt)

	defer clear(key)

	block, err := aes.NewCipher(key)

	if err != nil {
		return encryptedData{}, err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return encryptedData{}, err
	}

	nonce := make([]byte, gcm.NonceSize())

	if _, err := rand.Read(nonce); err != nil {
		return encryptedData{}, err
	}

	ciphertext := gcm.Seal(
		nil,
		nonce,
		plaintext,
		[]byte(aad),
	)

	return encryptedData{
		Version:    formatVersion,
		Salt:       salt,
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}, nil
}

func decryptData(
	data encryptedData,
	password []byte,
	maxSize int,
	aad string,
) ([]byte, error) {

	if data.Version != formatVersion {
		return nil, fmt.Errorf(
			"неподдерживаемая версия хранилища",
		)
	}

	if len(data.Salt) != saltSize {
		return nil, fmt.Errorf(
			"некорректный salt",
		)
	}

	if len(data.Nonce) != 12 {
		return nil, fmt.Errorf(
			"некорректный nonce",
		)
	}

	key := deriveKey(password, data.Salt)

	defer clear(key)

	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)

	if err != nil {
		return nil, err
	}

	if len(data.Ciphertext) < gcm.Overhead() ||
		len(data.Ciphertext) > maxSize+gcm.Overhead() {
		return nil, fmt.Errorf(
			"некорректный размер зашифрованных данных",
		)
	}

	plaintext, err := gcm.Open(
		nil,
		data.Nonce,
		data.Ciphertext,
		[]byte(aad),
	)

	if err != nil {
		return nil, fmt.Errorf(
			"неверный мастер-пароль или повреждённое хранилище",
		)
	}

	return plaintext, nil
}

func encrypt(
	plaintext []byte,
	password []byte,
) (encryptedData, error) {
	return encryptData(
		plaintext,
		password,
		maxKeySize,
		associatedData,
	)
}

func decrypt(
	data encryptedData,
	password []byte,
) ([]byte, error) {
	return decryptData(
		data,
		password,
		maxKeySize,
		associatedData,
	)
}
