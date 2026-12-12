package storage

import (
	"reflect"
	"testing"

	"gigachat-portable/internal/gigachat"
)

func exampleConversation() Conversation {
	return Conversation{
		Version: 1,
		Model:   "GigaChat-2",
		Messages: []gigachat.Message{
			{
				Role:    "user",
				Content: "Привет!",
			},
			{
				Role:    "assistant",
				Content: "Здравствуйте!",
			},
		},
	}
}

func TestSaveAndLoad(t *testing.T) {
	store := Store{
		Root: t.TempDir(),
		Mode: "plain",
	}

	original := exampleConversation()

	err := store.Save("test", original, nil)

	if err != nil {
		t.Fatal(err)
	}

	loaded, err := store.Load("test", nil)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(original, loaded) {
		t.Fatal("загруженный диалог отличается")
	}
}

func TestInvalidName(t *testing.T) {
	store := Store{
		Root: t.TempDir(),
		Mode: "plain",
	}

	err := store.Save(
		"../../config",
		exampleConversation(),
		nil,
	)

	if err == nil {
		t.Fatal("недопустимое имя было принято")
	}
}

func TestNoOverwrite(t *testing.T) {
	store := Store{
		Root: t.TempDir(),
		Mode: "plain",
	}

	conversation := exampleConversation()

	if err := store.Save(
		"test", conversation, nil,
	); err != nil {
		t.Fatal(err)
	}

	if err := store.Save(
		"test", conversation, nil,
	); err == nil {
		t.Fatal("существующий файл перезаписан")
	}
}

func TestEncryptedHistory(t *testing.T) {
	store := Store{
		Root: t.TempDir(),
		Mode: "encrypted",
	}

	password := []byte("test-history-password")

	original := exampleConversation()

	if err := store.Save(
		"test",
		original,
		password,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Load(
		"test",
		[]byte("wrong-password"),
	); err == nil {
		t.Fatal("неверный пароль был принят")
	}

	loaded, err := store.Load(
		"test",
		password,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(original, loaded) {
		t.Fatal("зашифрованный диалог повреждён")
	}
}

func TestListAndDelete(t *testing.T) {
	store := Store{
		Root: t.TempDir(),
		Mode: "plain",
	}

	if err := store.Save(
		"example",
		exampleConversation(),
		nil,
	); err != nil {
		t.Fatal(err)
	}

	names, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(names) != 1 || names[0] != "example" {
		t.Fatal("некорректный список диалогов")
	}

	if err := store.Delete("example"); err != nil {
		t.Fatal(err)
	}

	names, err = store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(names) != 0 {
		t.Fatal("диалог не был удалён")
	}
}
