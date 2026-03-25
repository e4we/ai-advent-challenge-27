# mychat — CLAUDE.md

Инструкции для Claude Code при работе с этим проектом.

---

## Проект

CLI-чат с LLM на Go. MVP — REPL с Ollama. Конечная цель — аналог Claude Code для локальных LLM.

Планирование завершено. Все 5 этапов реализованы. Детальные спецификации — в `.spec/`.

---

## Сборка и тесты

```bash
go build -o mychat .      # собрать бинарник
go test ./...             # все тесты (без Ollama)
go vet ./...              # статический анализ
```

Проект компилируется без предупреждений. Все тесты проходят без запущенного Ollama (используется httptest).

---

## Структура пакетов

```
cmd/                        — cobra-команды (CLI-слой)
internal/config/            — AppConfig, defaults, пути
internal/controller/        — REPL-цикл, slash-команды, verbose-метрики
internal/llm/               — интерфейсы LLMClient, TokenStream; типы; ошибки; registry
internal/llm/provider/ollama — Ollama HTTP-клиент, NDJSON-стриминг
internal/session/           — история сообщений в памяти
internal/ui/                — ChatUI interface, SimpleREPL, PipeUI
.spec/                      — детальные спецификации этапов (gitignored)
```

---

## Ключевые интерфейсы

**`internal/llm/client.go`** — `LLMClient`:
- `Complete(ctx, []Message, Options) (TokenStream, error)`
- `ListModels(ctx) ([]ModelInfo, error)`

**`internal/llm/stream.go`** — `TokenStream`:
- После `Next()` вернул `false` — обязательно проверить `Err()`
- `Close()` должен вызываться всегда (defer)

**`internal/ui/ui.go`** — `ChatUI`:
- `ReadInput()` — `io.EOF` = штатный выход (не ошибка)
- `WriteToken()` — немедленный flush после каждого токена
- `Flush()` — вызывается после завершения потока ответа

---

## Sentinel errors (`internal/llm/errors.go`)

Всегда оборачивать через `fmt.Errorf("context: %w", llm.ErrXxx)`. Проверять через `errors.Is()`.

| Ошибка | Когда |
|--------|-------|
| `ErrConnectionFailed` | Ollama недоступен (connection refused) |
| `ErrModelNotFound` | HTTP 404 или `{"error":"...not found..."}` в стриме |
| `ErrStreamInterrupted` | Обрыв соединения, невалидный JSON в стриме |
| `ErrProviderNotFound` | Провайдер не зарегистрирован в registry |

---

## Архитектурные решения (не менять без обсуждения)

1. **Root RunE = REPL.** Команда `chat` не существует. `mychat --model x` сразу запускает чат.
2. **Message только в `internal/llm/types.go`.** `session` импортирует `llm.Message`. Файл `session/message.go` не создавать.
3. **ProviderConfig = `{BaseURL, DefaultModel}`** — MVP-минимум. `APIKey`, `Extra` добавятся с новыми провайдерами.
4. **Bootstrap в `PersistentPreRunE`** (`cmd/root.go`): registry → factory → client → cobra context.
5. **`os.UserConfigDir()`** для путей конфига (кросс-платформенно).
6. **`--no-stream`**: провайдер отправляет `stream:false` и оборачивает ответ в `NewSingleTokenStream`. Контроллер всегда работает с `TokenStream`.
7. **Промпт `[model] > `** выводится в stderr (не stdout), чтобы не попадал в pipe.
8. **Конкатенация stdin+arg** происходит в `cmd/ask.go` (CLI-слой), не в контроллере.
9. **`--pipe` флаг отсутствует в MVP** — режим определяется через `term.IsTerminal` (`golang.org/x/term`).

---

## Добавление нового провайдера

1. Создать пакет `internal/llm/provider/<name>/`
2. Реализовать `LLMClient` и `TokenStream`
3. Экспортировать `func New(cfg llm.ProviderConfig) (llm.LLMClient, error)` — это `llm.Factory`
4. Зарегистрировать в `cmd/root.go`: `registry.Register("<name>", <name>.New)`
5. Добавить конфигурацию в `internal/config/config.go` и конфиг-файл

---

## Добавление slash-команды

Файл `internal/controller/commands.go`, функция `handleCommand`. Добавить `case "/cmd":` в switch.

---

## Тестирование

- Тесты Ollama-провайдера используют `httptest.NewServer` (не нужен реальный Ollama).
- Тесты контроллера используют `mockLLMClient` и `mockChatUI` из `mocks_test.go`.
- UI тестируется через `bytes.Buffer` вместо os.Stdin/Stdout.

---

## Backlog

Детали в `.spec/PLAN.md`. Ключевые следующие шаги:
- Readline (`github.com/chzyer/readline`) для истории ввода и стрелок
- Провайдеры OpenAI / Anthropic
- TUI (bubbletea + glamour)
- Хранение истории (JSONL в `~/.local/share/mychat/`)
- Graceful abort: Ctrl+C останавливает генерацию, не приложение
