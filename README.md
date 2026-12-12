<div align="center">

<img src="assets/gigachat-portable-header.svg" alt="GigaChat Portable — терминальный клиент GigaChat API на Go" width="100%" />

**GigaChat в терминале: один бинарник, контекст диалога и запуск с USB — без браузера и установки зависимостей.**

[![Release](https://img.shields.io/github/v/release/Akm1xam/gigachat-portable?style=flat-square&label=release&color=21A038)](https://github.com/Akm1xam/gigachat-portable/releases/tag/v0.9.0)
[![License](https://img.shields.io/github/license/Akm1xam/gigachat-portable?style=flat-square&color=4C8DFF)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26.2-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS-4B5563?style=flat-square)](#установка)
[![GigaChat API](https://img.shields.io/badge/GigaChat-API-21A038?style=flat-square)](https://giga.chat)

[**Скачать v0.9.0**](https://github.com/Akm1xam/gigachat-portable/releases/tag/v0.9.0) · [Установка](#установка) · [Команды](#команды) · [Сборка](#сборка-из-исходников)

</div>

---

GigaChat API удобен, но ради одного вопроса открывать браузер и веб-интерфейс — лишний слой. **GigaChat Portable** собирается в один Go-бинарник, помнит контекст беседы, обновляет Access Token сам и хранит настройки рядом с программой. Скопировали папку на флешку — клиент готов к работе на другом компьютере.

## Возможности

<table>
<tr>
<td width="50%" valign="top">

### 💬 Терминальный диалог
Полноценная беседа с GigaChat в REPL-цикле: вопрос — ответ, без переключения окон.

</td>
<td width="50%" valign="top">

### ⚡ Потоковый ответ
SSE-стриминг: текст появляется по мере генерации, `Ctrl+C` отменяет запрос без закрытия чата.

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🎨 Markdown в терминале
Заголовки, списки, таблицы и блоки кода с подсветкой синтаксиса — собственная тема GIGA.

</td>
<td width="50%" valign="top">

### 🧠 Контекст и токены
Учёт `usage`, бюджет контекста, `/context`, `/usage` и ручное сжатие истории через `/compact`.

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🔐 Безопасное хранение
Три режима авторизации: `plain`, `prompt` и `encrypted` — AES-256-GCM + Argon2id для ключа и истории.

</td>
<td width="50%" valign="top">

### 💾 Диалоги и файлы
`/save`, `/load`, `/chats`, `/export` и `/file` — сохранение разговоров и анализ текстового файла.

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🔑 Мастер первого запуска
Инструкция по получению Authorization Key, скрытый ввод и автоматическое сохранение после проверки.

</td>
<td width="50%" valign="top">

### 🌍 Portable-сборки
Windows x64/ARM64 и macOS Intel/Apple Silicon. Один `config.json` для всех версий на флешке.

</td>
</tr>
</table>

## Установка

### 1. Скачайте сборку

Откройте [релиз v0.9.0](https://github.com/Akm1xam/gigachat-portable/releases/tag/v0.9.0) и выберите архив под свою систему.

| Платформа | Архитектура | Файл |
| --- | --- | --- |
| Windows | x64 (Intel/AMD) | `GIGA-Portable-v0.9.0-Windows-x64.zip` |
| Windows | ARM64 | `GIGA-Portable-v0.9.0-Windows-ARM64.zip` |
| macOS | Intel | `GIGA-Portable-v0.9.0-macOS-Intel.zip` |
| macOS | Apple Silicon (M1–M4) | `GIGA-Portable-v0.9.0-macOS-AppleSilicon.zip` |
| Windows + macOS | все поддерживаемые | `GIGA-Portable-v0.9.0-USB.zip` |

Универсальный USB-архив содержит все четыре бинарника и оба лаунчера. Для работы готовой сборки **не нужны Go, Python, VS Code или дополнительные библиотеки**.

### 2. Распакуйте архив

Полностью извлеките файлы в отдельную папку с правом записи или на USB-накопитель. Не запускайте программу прямо из ZIP-архива.

### 3. Запустите приложение

**Windows:**

```bat
Start-Windows.cmd
```

**macOS:**

```bash
./Start-macOS.command
```

Если macOS блокирует запуск, нажмите на файл правой кнопкой → **Открыть** → **Открыть**. Альтернатива: **Системные настройки → Конфиденциальность и безопасность → Всё равно открыть**. Не отключайте Gatekeeper для всей системы.

Если файл потерял право на исполнение:

```bash
chmod +x Start-macOS.command gigachat-darwin-arm64
```

На Windows при предупреждении SmartScreen нажмите **Подробнее → Выполнить в любом случае**. Сборки пока не подписаны сертификатом разработчика.

### 4. Введите Authorization Key

При первом запуске приложение покажет инструкцию:

1. Откройте [личный кабинет Studio](https://developers.sber.ru/studio/workspaces/my-space/get/gigachat-api).
2. Войдите через Сбер ID.
3. Создайте проект GigaChat API.
4. Перейдите в **Настройки API**.
5. Нажмите **Получить ключ** и скопируйте Authorization Key.
6. Вставьте ключ в приложение — символы при вводе скрыты.

После успешной проверки ключ сохраняется в `config.json`, и при следующих запусках ввод не требуется. Заменить ключ можно командой:

```bat
Start-Windows.cmd -setup-key
```

```bash
./Start-macOS.command -setup-key
```

### Запуск с USB-флешки

Рекомендуемая файловая система — **exFAT**: её читают и пишут и Windows, и macOS. Скопируйте распакованную папку на флешку и запускайте лаунчер, соответствующий системе. Все сборки в одной папке используют общий `config.json`, историю и экспорт.

Некоторые компьютеры запрещают запуск программ со съёмных носителей — это ограничение политики безопасности конкретной системы.

### Проверка целостности

SHA-256 для архивов релиза **v0.9.0**:

| Архив | SHA-256 |
| --- | --- |
| `GIGA-Portable-v0.9.0-Windows-x64.zip` | `f19f0cbfce9bce67cb40c3c87106d7c6163e465742156ddf51da7b72d029eabc` |
| `GIGA-Portable-v0.9.0-Windows-ARM64.zip` | `909cb4676d34f3e72a72f6c17d713961583b28776d75dd8234493957b8c74b45` |
| `GIGA-Portable-v0.9.0-macOS-Intel.zip` | `885724b88068c525d98d26e44a70da68aa971685e86b511035bfe9959e582754` |
| `GIGA-Portable-v0.9.0-macOS-AppleSilicon.zip` | `7fee4fb4559ff8003587ba74440465340073d665d8a1af1345d5391f6c74b17c` |
| `GIGA-Portable-v0.9.0-USB.zip` | `b13cde35464afa604215ab0ef6c46555b58d4cf8895f2b09982bcd1d22ddd23b` |

Проверка на macOS/Linux:

```bash
shasum -a 256 GIGA-Portable-v0.9.0-Windows-x64.zip
```

На Windows в PowerShell:

```powershell
Get-FileHash .\GIGA-Portable-v0.9.0-Windows-x64.zip -Algorithm SHA256
```

Сравните полученное значение с таблицей. При локальной сборке `scripts/build.sh` создаёт такой же файл `SHA256SUMS.txt` в `dist/v0.9.0/`.

## Быстрый старт

```text
Вы > Объясни, чем SSE отличается от обычного HTTP-ответа.
GigaChat >
Сервер отправляет события по мере генерации...
```

Полезные команды:

```text
/help              справка
/models            список доступных моделей
/model GigaChat-2  переключить модель
/file main.go      отправить файл на анализ
/save work         сохранить диалог
/usage             расход токенов за сессию
/context           оценка входного контекста
/exit              выход
```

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
| `/file PATH` | Передать текстовый файл на анализ |
| `/usage` | Расход токенов за сессию |
| `/usage-reset` | Сбросить локальную статистику |
| `/context` | Оценка размера контекста |
| `/compact` | Сжать историю диалога резюме |
| `/budget N` | Изменить бюджет контекста |
| `/about` | О программе |
| `/clear` | Очистить экран |
| `/exit`, `/quit` | Выход |

`↑`/`↓` — история ввода, `Tab` — автодополнение команд, `Ctrl+C` — отмена генерации.

## Конфигурация

Файл `config.json` создаётся автоматически после первого запуска. Шаблон — [`config.example.json`](config.example.json).

| Параметр | Назначение | По умолчанию |
| --- | --- | --- |
| `auth_mode` | Режим авторизации: `plain`, `prompt`, `encrypted` | `plain` |
| `authorization_key` | Authorization Key GigaChat API | заполняется мастером |
| `scope` | Область доступа | `GIGACHAT_API_PERS` |
| `model` | Модель GigaChat | `GigaChat-2` |
| `temperature` | Вариативность ответов, 0–1 | `0.5` |
| `system_prompt` | Системная инструкция | ответы в Markdown |
| `request_timeout_seconds` | Таймаут HTTP-запроса | `120` |
| `max_history_turns` | Глубина истории, пар сообщений | `20` |
| `theme` | Оформление: `dark`, `light`, `ascii` | `dark` |
| `output_mode` | `markdown` или потоковый `live` | `markdown` |
| `history_mode` | Сохранение диалогов: `off`, `plain`, `encrypted` | `off` |
| `max_tokens` | Максимум токенов ответа | `2048` |
| `context_budget_tokens` | Бюджет контекста | `16000` |
| `show_token_usage` | Показывать расход после ответа | `true` |
| `token_count_mode` | Подсчёт токенов: `api` или `local` | `api` |

Для сохранения диалогов включите `history_mode: "plain"` или `"encrypted"`. Для шифрования ключа без `config.json` используйте `-init-key` при `auth_mode: "encrypted"`.

## Архитектура

```mermaid
graph LR
    CLI["🖥️ main.go<br/>REPL и генерация"] --> CFG["⚙️ config<br/>настройки и save"]
    CLI --> CMD["⌨️ commands<br/>команды чата"]
    CLI --> SETUP["🔑 setup<br/>первый запуск"]
    CMD --> API["☁️ gigachat<br/>session, SSE, tokens"]
    CMD --> TERM["🎨 terminal<br/>input, markdown, spinner"]
    CMD --> STORE["💾 storage<br/>диалоги и файлы"]
    STORE --> SEC["🔐 security<br/>AES-256-GCM, Argon2id"]
    API --> REMOTE["🌐 GigaChat API<br/>HTTPS"]
    API --> CTX["📏 context<br/>бюджет и FitContext"]
```

```text
📦 gigachat-portable/
├── 📄 main.go                  # точка входа, REPL, generate()
├── 📄 commands.go              # команды и состояние чата
├── 📄 setup.go                 # мастер первого запуска
├── 📄 storage_commands.go      # /save, /load, /export, /file
├── 📄 usage.go                 # токены, контекст, /compact
├── 📂 internal/
│   ├── 📂 config/              # загрузка, валидация, атомарное сохранение
│   ├── 📂 gigachat/            # auth, session, SSE, models, tokens, context
│   ├── 📂 security/            # AES-256-GCM, Argon2id, история
│   ├── 📂 storage/             # диалоги, экспорт, чтение файлов
│   └── 📂 terminal/            # ввод, тема, Markdown, spinner
├── 📂 packaging/               # Start-Windows.cmd, Start-macOS.command
├── 📂 scripts/                 # build.sh — 4 сборки и 5 архивов
├── 📄 config.example.json
└── 📄 go.mod
```

## Безопасность

> [!WARNING]
> Не публикуйте `config.json` и `credentials.enc`. В режиме `plain` ключ хранится в открытом виде, и любой, кто получил файл, может расходовать лимиты вашего аккаунта.

- `plain` — ключ в `config.json`, быстрый запуск.
- `prompt` — ключ вводится при каждом запуске и не пишется на диск.
- `encrypted` — ключ в `credentials.enc`, мастер-пароль обязателен.

Для шифрования используются Argon2id (3 прохода, 64 МиБ, 4 потока) и AES-256-GCM с проверкой целостности. Файлы создаются с правами `0600`, существующее хранилище не перезаписывается. Шифрование не защищает от кейлоггера, вредоносного ПО или чтения памяти запущенного процесса — не запускайте клиент с секретами на недоверенных компьютерах.

## Сборка из исходников

Требуется Go 1.26.2 или новее.

```bash
git clone https://github.com/Akm1xam/gigachat-portable.git
cd gigachat-portable
go run . -config ./config.json
```

Полная релизная сборка:

```bash
./scripts/build.sh 0.9.0
```

Скрипт проверяет модули, запускает `go vet` и тесты, собирает четыре бинарника с `CGO_ENABLED=0`, упаковывает пять ZIP-архивов и генерирует `SHA256SUMS.txt` в `dist/v0.9.0/`.

```bash
go test ./...
go vet ./...
go build ./...
go run . --version
```

Версия внедряется при сборке через `-ldflags "-X main.version=..."`.

## Статус и ограничения

- Текущая версия — **v0.9.0 (Portable Preview)**, не стабильный релиз.
- Сборки не подписаны: возможны предупреждения Gatekeeper и SmartScreen.
- Кросс-компиляция проверена; реальные запуски на Windows, Intel Mac и Apple Silicon ещё требуют подтверждения.
- История диалогов по умолчанию отключена (`history_mode: "off"`).
- Ответы модели могут содержать ошибки; проверяйте важные сведения.

## Автор

**Maksim / Akm1xam**

- GitHub: [github.com/Akm1xam](https://github.com/Akm1xam)
- Telegram: [@stma19](https://t.me/stma19)

## Лицензия

Проект распространяется под лицензией [MIT](LICENSE): код можно использовать, изменять и распространять при сохранении уведомления об авторстве.

<div align="center">

**GigaChat Portable** · Go + GigaChat API

[Релиз v0.9.0](https://github.com/Akm1xam/gigachat-portable/releases/tag/v0.9.0) · [Issues](https://github.com/Akm1xam/gigachat-portable/issues) · [Исходный код](https://github.com/Akm1xam/gigachat-portable)

</div>
