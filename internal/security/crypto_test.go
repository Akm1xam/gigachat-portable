package security

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestEncryption(t *testing.T) {
	original := []byte("fake-api-key-for-testing")
	password := []byte("test-master-password")

	encrypted, err := encrypt(
		original,
		password,
	)

	if err != nil {
		t.Fatal(err)
	}

	decrypted, err := decrypt(
		encrypted,
		password,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(original, decrypted) {
		t.Fatal(
			"исходные и расшифрованные данные различаются",
		)
	}
}

func TestWrongPassword(t *testing.T) {
	encrypted, err := encrypt(
		[]byte("fake-api-key"),
		[]byte("correct-password"),
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = decrypt(
		encrypted,
		[]byte("wrong-password"),
	)

	if err == nil {
		t.Fatal(
			"неверный пароль не был обнаружен",
		)
	}
}

func TestTamperedCiphertext(t *testing.T) {
	password := []byte("test-master-password")

	encrypted, err := encrypt(
		[]byte("fake-api-key"),
		password,
	)

	if err != nil {
		t.Fatal(err)
	}

	encrypted.Ciphertext[0] ^= 0xFF

	_, err = decrypt(
		encrypted,
		password,
	)

	if err == nil {
		t.Fatal(
			"повреждение данных не обнаружено",
		)
	}
}

func TestCredentialsFile(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"credentials.enc",
	)

	key := []byte("fake-api-key")
	password := []byte("test-master-password")

	if err := Save(path, key, password); err != nil {
		t.Fatal(err)
	}

	result, err := Load(path, password)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(key, result) {
		t.Fatal("ключ не совпадает")
	}

	if err := Save(path, key, password); err == nil {
		t.Fatal(
			"существующее хранилище было перезаписано",
		)
	}
}
