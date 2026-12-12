package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gigachat-portable/internal/gigachat"
	"gigachat-portable/internal/security"
)

type Conversation struct {
	Version  int                `json:"version"`
	Model    string             `json:"model"`
	Messages []gigachat.Message `json:"messages"`
}

type Store struct {
	Root string
	Mode string
}

var validName = regexp.MustCompile(
	`^[a-zA-Z0-9_-]{1,48}$`,
)

func (s Store) chatPath(
	name string,
) (string, error) {

	if !validName.MatchString(name) {
		return "", fmt.Errorf(
			"недопустимое имя диалога",
		)
	}

	var extension string

	switch s.Mode {
	case "plain":
		extension = ".json"

	case "encrypted":
		extension = ".enc"

	default:
		return "", fmt.Errorf(
			"хранение истории отключено",
		)
	}

	return filepath.Join(
		s.Root,
		"history",
		"chat-"+name+extension,
	), nil
}

func (c Conversation) Validate() error {
	if c.Version != 1 {
		return fmt.Errorf(
			"неподдерживаемая версия диалога",
		)
	}

	if strings.TrimSpace(c.Model) == "" {
		return fmt.Errorf("модель не указана")
	}

	count := len(c.Messages)

	if count == 0 || count > 200 ||
		count%2 != 0 {

		return fmt.Errorf(
			"некорректное количество сообщений",
		)
	}

	for index, message := range c.Messages {
		expectedRole := "user"

		if index%2 == 1 {
			expectedRole = "assistant"
		}

		if message.Role != expectedRole {
			return fmt.Errorf(
				"неверная роль сообщения %d",
				index,
			)
		}

		if strings.TrimSpace(message.Content) == "" {
			return fmt.Errorf(
				"пустое сообщение %d",
				index,
			)
		}
	}

	return nil
}

func (s Store) Save(
	name string,
	conversation Conversation,
	password []byte,
) error {

	if err := conversation.Validate(); err != nil {
		return err
	}

	path, err := s.chatPath(name)

	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(
		conversation,
		"",
		"    ",
	)

	if err != nil {
		return err
	}

	defer clear(data)

	if len(data) > security.MaxHistoryBytes {
		return fmt.Errorf(
			"диалог слишком большой для сохранения",
		)
	}

	if s.Mode == "encrypted" {
		encrypted, err := security.SealHistory(
			data,
			password,
		)

		if err != nil {
			return err
		}

		return writeNew(path, encrypted)
	}

	return writeNew(path, data)
}

func (s Store) Load(
	name string,
	password []byte,
) (Conversation, error) {

	path, err := s.chatPath(name)

	if err != nil {
		return Conversation{}, err
	}

	data, err := readRegular(
		path,
		security.MaxHistoryFileBytes,
	)

	if err != nil {
		return Conversation{}, err
	}

	defer clear(data)

	if s.Mode == "encrypted" {
		decrypted, err := security.OpenHistory(
			data,
			password,
		)

		if err != nil {
			return Conversation{}, err
		}

		defer clear(decrypted)

		data = decrypted
	}

	if len(data) > security.MaxHistoryBytes {
		return Conversation{}, fmt.Errorf(
			"слишком большой диалог",
		)
	}

	var conversation Conversation

	if err := json.Unmarshal(
		data,
		&conversation,
	); err != nil {
		return Conversation{}, fmt.Errorf(
			"повреждённый файл диалога",
		)
	}

	if err := conversation.Validate(); err != nil {
		return Conversation{}, err
	}

	return conversation, nil
}

func (s Store) List() ([]string, error) {
	examplePath, err := s.chatPath("example")

	if err != nil {
		return nil, err
	}

	extension := filepath.Ext(examplePath)

	entries, err := os.ReadDir(
		filepath.Join(s.Root, "history"),
	)

	if os.IsNotExist(err) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	var names []string

	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}

		filename := entry.Name()

		if !strings.HasPrefix(filename, "chat-") ||
			!strings.HasSuffix(filename, extension) {
			continue
		}

		name := strings.TrimPrefix(
			filename,
			"chat-",
		)

		name = strings.TrimSuffix(
			name,
			extension,
		)

		if validName.MatchString(name) {
			names = append(names, name)
		}
	}

	return names, nil
}

func (s Store) Delete(name string) error {
	path, err := s.chatPath(name)

	if err != nil {
		return err
	}

	return os.Remove(path)
}

func (s Store) Export(
	name string,
	format string,
	conversation Conversation,
) error {

	if s.Mode != "plain" && s.Mode != "encrypted" {
		return fmt.Errorf("хранение истории отключено")
	}

	if !validName.MatchString(name) {
		return fmt.Errorf(
			"недопустимое имя файла",
		)
	}

	if format != "md" && format != "txt" {
		return fmt.Errorf(
			"доступные форматы: md, txt",
		)
	}

	if err := conversation.Validate(); err != nil {
		return err
	}

	var output strings.Builder

	if format == "md" {
		output.WriteString("# GIGA Portable\n\n")
	} else {
		output.WriteString("GIGA Portable\n\n")
	}

	fmt.Fprintf(
		&output,
		"Модель: %q\n\n",
		conversation.Model,
	)

	for _, message := range conversation.Messages {
		role := "Вы"

		if message.Role == "assistant" {
			role = "GigaChat"
		}

		if format == "md" {
			fmt.Fprintf(
				&output,
				"## %s\n\n",
				role,
			)
		} else {
			fmt.Fprintf(
				&output,
				"%s:\n",
				role,
			)
		}

		output.WriteString(message.Content)
		output.WriteString("\n\n")
	}

	data := []byte(output.String())

	defer clear(data)

	if len(data) > security.MaxHistoryBytes {
		return fmt.Errorf(
			"слишком большой файл экспорта",
		)
	}

	path := filepath.Join(
		s.Root,
		"exports",
		"export-"+name+"."+format,
	)

	return writeNew(path, data)
}
