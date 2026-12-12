<div align="center">

<img src="assets/gigachat-portable-header.svg" alt="GigaChat Portable — терминальный клиент GigaChat API на Go" width="100%" />

[![GigaChat API](https://img.shields.io/badge/GigaChat-API-21A038?style=flat-square&logoColor=white)](https://giga.chat)
[![Терминал](https://img.shields.io/badge/терминал-CLI-0B3B2A?style=flat-square)](#команды)
[![Платформы](https://img.shields.io/badge/платформы-Windows%20%7C%20macOS-4B5563?style=flat-square)](#быстрый-старт)
[![Markdown](https://img.shields.io/badge/вывод-Markdown-7B5CFF?style=flat-square)](#возможности)

</div>

GigaChat API удобен, но ради одного вопроса открывать браузер и веб-интерфейс — лишний слой. **GigaChat Portable** собирается в один Go-бинарник, помнит контекст беседы и обновляет Access Token сам. Скопировали папку на другую машину — и клиент снова готов к работе.

---

## Возможности

<table>
<tr>
<td width="50%" valign="top">

### 💬 Терминальный диалог
Полноценная беседа с GigaChat в REPL-цикле: вопрос — ответ, без переключения окон.

</td>
<td width="50%" valign="top">

### 🧠 Контекстная память
Модель видит предыдущие реплики сессии — до `max_history_turns` сообщений.

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🔄 Автообновление токена
Access Token продлевается автоматически: авторизация не прерывает разговор.

</td>
<td width="50%" valign="top">

### 🎨 Markdown-рендеринг
Ответы приходят с заголовками, списками и блоками кода — читаемо в терминале.

</td>
</tr>
<tr>
<td width="50%" valign="top">

### ⚙️ Конфигурация через JSON
Модель, температура, системный промпт и тема — в одном `config.json`.

</td>
<td width="50%" valign="top">

### 🌍 Переносимость
Один и тот же бинарник работает на Windows и macOS.

</td>
</tr>
</table>

## Быстрый старт

> [!example] Требования
> Установленный Go `1.26.2` или новее.

### 1. Настройка

- [ ] Создать копию `config.example.json` под именем `config.json`
- [ ] Указать Authorization Key
- [ ] Выбрать доступную модель

### 2. Запуск в режиме разработки

```bash
go run . -config ./config.json
```

### 3. Сборка

```bash
go build .
```

---

## Архитектура

```mermaid
graph LR
    CLI["🖥️ main.go<br/>CLI-цикл"] --> CONF["⚙️ config<br/>config.json"]
    CLI --> SESS["💬 gigachat/session<br/>диалог и история"]
    CLI --> TERM["🎨 terminal/render<br/>вывод и Markdown"]
    SESS --> AUTH["🔐 gigachat/auth<br/>Access Token"]
    SESS --> API["☁️ GigaChat API<br/>HTTPS"]
    AUTH --> API
    API -. TLS .-> CA["🔒 Russian Trusted Root CA"]
```

```text
📦 gigachat-portable/
├── 📄 main.go                     # точка входа и REPL
├── 📄 config.example.json         # шаблон конфигурации
├── 📂 internal/
│   ├── 📂 config/                  # чтение и разбор настроек
│   ├── 📂 gigachat/
│   │   ├── 📄 auth.go              # получение и обновление токена
│   │   ├── 📄 client.go            # HTTP-клиент API
│   │   ├── 📄 chat.go              # запросы к модели
│   │   ├── 📄 session.go           # контекст и история диалога
│   │   └── 📂 certificates/        # root-ca.pem
│   └── 📂 terminal/                # вывод и Markdown-рендеринг
└── 📄 go.mod
```

## Параметры конфигурации

| Параметр | Назначение | Значение в примере |
| --- | --- | --- |
| `authorization_key` | Ключ авторизации GigaChat API | *(пусто — заполняется вручную)* |
| `scope` | Область доступа к API | `GIGACHAT_API_PERS` |
| `model` | Используемая модель | `GigaChat-3-Ultra` |
| `temperature` | Степень вариативности ответов | `0.5` |
| `system_prompt` | Системная инструкция для модели | Структурированные ответы в Markdown |
| `request_timeout_seconds` | Таймаут одного запроса, с | `120` |
| `max_history_turns` | Глубина контекста, реплик | `20` |
| `theme` | Оформление терминала | `dark` |

## Команды

| Команда | Действие |
| --- | --- |
| `/help` | Справка |
| `/new` | Новый диалог |
| `/status` | Состояние сессии |
| `/settings` | Настройки |
| `/models` | Список доступных моделей |
| `/model ID` | Переключить модель |
| `/mode live\|markdown` | Режим вывода |
| `/multi` | Многострочный ввод |
| `/history` | Текущий диалог в памяти |
| `/save NAME` | Сохранить диалог |
| `/load NAME` | Загрузить диалог |
| `/chats` | Список сохранённых диалогов |
| `/export NAME md\|txt` | Экспорт диалога |
| `/delete NAME` | Удалить диалог |
| `/file PATH` | Передать файл на анализ |
| `/usage` | Расход токенов за сессию |
| `/usage-reset` | Сбросить локальную статистику |
| `/context` | Оценка размера контекста |
| `/compact` | Сжать историю диалога резюме |
| `/budget N` | Изменить бюджет контекста |
| `/about` | О программе |
| `/exit` | Выход |

---

## Состояние проекта

| Категория | Прогресс | Оценка |
| :--- | :---: | ---: |
| Тесты | ░░░░░░░░░░░░░░░░░░░░ | 0% |
| CI/CD | ░░░░░░░░░░░░░░░░░░░░ | 0% |
| Типизация | ████████████████████ | 100% |
| Документация | ████████████████░░░░ | 80% |
| Покрытие | ░░░░░░░░░░░░░░░░░░░░ | 0% |

> [!info] Итог
> **36%** — рабочая база и статическая типизация Go на месте, тестов и CI пока нет.

## Безопасность

> [!danger] Не публикуйте `config.json`
> Файл содержит секретный ключ авторизации. Он уже исключён в `.gitignore` — не добавляйте его в репозиторий и не прикладывайте к тикетам.

> [!note] История диалога
> Хранится ==только в оперативной памяти== приложения и не пишется на диск.

> [!tip] TLS
> `root-ca.pem` — корневой сертификат Russian Trusted Root CA, необходимый для доверия к сертификатам GigaChat API.

## Лицензия

Проект распространяется под лицензией [MIT](LICENSE): код можно использовать, изменять и распространять при сохранении уведомления об авторстве.

<div align="center">

**GigaChat Portable** · Go + GigaChat API

</div>

## Author

**Maksim / Akm1xam**
- GitHub: https://github.com/Akm1xam
- Telegram: https://t.me/stma19

Developed with Go and GigaChat API.
