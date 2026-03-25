# mychat

CLI-чат с LLM на Go. MVP — интерактивный REPL с [Ollama](https://ollama.ai). Архитектура рассчитана на расширение: дополнительные провайдеры (OpenAI, Anthropic), TUI, хранение истории.

Конечная цель — собственный аналог Claude Code для локальных LLM.

---

## Требования

- Go 1.22+
- [Ollama](https://ollama.ai) запущен локально (по умолчанию `http://localhost:11434`)
- Хотя бы одна модель: `ollama pull llama3`

---

## Установка

```bash
git clone <repo>
cd mychat
go build -o mychat .
```

---

## Использование

### Интерактивный чат

```bash
./mychat
./mychat --model codellama
./mychat --model llama3 --system "You are a senior Go engineer"
```

Промпт показывает активную модель: `[llama3] > `

**Slash-команды внутри REPL:**

| Команда | Действие |
|---------|----------|
| `/help` | Список команд |
| `/clear` | Очистить историю сессии |
| `/model` | Показать текущую модель |
| `/quit`, `/exit` | Выйти |

Выход: `Ctrl+D` или `/quit`.

---

### Одиночный вопрос

```bash
./mychat ask "что такое горутина?"
```

С контекстом из stdin (stdin = контекст, аргумент = вопрос):

```bash
cat error.log | ./mychat ask "объясни ошибку"
cat handler.go | ./mychat ask "найди проблемы"
./mychat ask "напиши тесты" < handler.go > tests_test.go
```

---

### Список моделей

```bash
./mychat models
```

```
NAME              SIZE       MODIFIED
llama3            4.7 GB     2 days ago
codellama         3.8 GB     1 week ago
```

---

### Shell completion

```bash
# Bash
./mychat completion bash > /etc/bash_completion.d/mychat

# Zsh
./mychat completion zsh > "${fpath[1]}/_mychat"

# Fish
./mychat completion fish | source
```

---

## Флаги

| Флаг | Короткий | Описание | По умолчанию |
|------|----------|----------|--------------|
| `--model` | `-m` | Модель | `llama3` |
| `--endpoint` | | URL бэкенда | `http://localhost:11434` |
| `--provider` | | Провайдер | `ollama` |
| `--temperature` | `-t` | Температура генерации | `0.7` |
| `--system` | `-s` | Системный промпт (строка или `@file.txt`) | |
| `--no-stream` | | Ждать полного ответа | `false` |
| `--verbose` | `-v` | Метрики генерации в stderr | `false` |
| `--config` | | Путь к конфиг-файлу | `~/.config/mychat/config.yaml` |

`ask` также принимает `--max-tokens int`.

---

## Конфигурация

Приоритет: **флаги CLI > переменные окружения > конфиг-файл > defaults**.

**Конфиг-файл** (`~/.config/mychat/config.yaml` на Linux/macOS, `%AppData%\mychat\config.yaml` на Windows):

```yaml
providers:
  ollama:
    endpoint: "http://localhost:11434"
    default_model: "llama3"
  # Будущие провайдеры (не реализованы в MVP):
  # openai:
  #   api_key: "${OPENAI_API_KEY}"
  #   default_model: "gpt-4o"
  # anthropic:
  #   api_key: "${ANTHROPIC_API_KEY}"
  #   default_model: "claude-sonnet-4-20250514"

default_provider: ollama
```

**Переменные окружения** (префикс `MYCHAT_`):

```bash
MYCHAT_MODEL=codellama ./mychat
MYCHAT_ENDPOINT=http://remote:11434 ./mychat ask "hello"
```

---

## Verbose-режим

```bash
./mychat --verbose --model llama3
```

После каждого ответа в stderr выводятся метрики:

```
[verbose] model=llama3 tokens=87 first_token=234ms total=3.2s
```

---

## Архитектура

```
CLI Layer (cobra + viper)
    ↓
Chat Controller (REPL loop / RunOnce)
    ↓
LLM Client (интерфейс)         Session (история в памяти)
    ↓
Ollama Provider (HTTP NDJSON)
```

**Пакеты:**

```
mychat/
├── cmd/                    # cobra-команды
│   ├── root.go             # bootstrap, REPL
│   ├── ask.go              # одиночный вопрос
│   ├── models.go           # список моделей
│   └── completion.go       # shell completion
└── internal/
    ├── controller/         # REPL-цикл, slash-команды
    ├── llm/                # интерфейсы, типы, ошибки, registry
    │   └── provider/ollama # Ollama HTTP-клиент
    ├── session/            # история сообщений в памяти
    ├── ui/                 # SimpleREPL (интерактивный), PipeUI (pipe)
    └── config/             # AppConfig, defaults, пути
```

---

## Тесты

```bash
go test ./...
```

Все тесты unit (без реального Ollama): используются `httptest.Server` для имитации API.

---

## Backlog (не в MVP)

- Провайдеры OpenAI, Anthropic, GLM
- TUI-интерфейс (bubbletea + glamour)
- Сохранение истории чатов на диск (JSONL)
- Readline: история ввода, стрелки, Ctrl+A/E
- Graceful abort генерации (Ctrl+C останавливает ответ, не приложение)
- Управление контекстным окном / подсчёт токенов
- Многострочный ввод
- `config set/get` команды
- `history list/show` команды
