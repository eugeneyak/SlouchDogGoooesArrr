# SlouchDog

Мостовой сервис между TDLib (Telegram) и NATS.

## Требования

- Go 1.26+
- Собранная библиотека **TDLib** (JSON interface)
- NATS-сервер

## Переменные окружения

| Переменная      | Назначение                                  | Пример                                                     |
|-----------------|---------------------------------------------|------------------------------------------------------------|
| `CGO_CFLAGS`    | путь к заголовкам (`-I`)                    | `-I/path/to/td/tdlib/include`                              |
| `CGO_LDFLAGS`   | путь к библиотеке (`-L`) + `rpath`          | `-L/path/to/td/tdlib/lib -Wl,-rpath,/path/to/td/tdlib/lib` |
| `NATS_URL`      | адрес NATS-сервера; если пусто — встроенный | `nats://127.0.0.1:4222`                                    |

### Локальная сборка

```bash
bash / zsh:
export CGO_CFLAGS="-I/path/to/td/tdlib/include"
export CGO_LDFLAGS="-L/path/to/td/tdlib/lib -Wl,-rpath,/path/to/td/tdlib/lib"
go build
```

```bash
fish:
set -x CGO_CFLAGS  "-I/path/to/td/tdlib/include"
set -x CGO_LDFLAGS "-L/path/to/td/tdlib/lib -Wl,-rpath,/path/to/td/tdlib/lib"
go build
```
