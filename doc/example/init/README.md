# Инициализация

Команда init позволяет инициализировать новый сервис из proto-спецификации. Proto-файлы должны находиться внутри папки `api`.

```bash
terra init
```

В процессе инициализации CLI попросит указать:
1. **`.proto`-файлы** из директории `api/`, на основе которых сгенерируется сервис.
1. **Имя нового сервиса** (например, `taskmanager`).
1. **Хранилище данных** (например, `PostgreSQL`) — *опциональный шаг*, можно пропустить. Список поддерживаемых хранилищ расширяем.

```text
❯ terra init

┃ Select .proto files
┃ > ✓ api/taskmanager/v1/service.proto

  Enter the name for your new service
  > taskmanager

  Select storage infrastructure
  > • PostgreSQL

x — выбрать • ↑/↓ — навигация • / — фильтр • enter — подтвердить
```

Пример сгенерированного сервиса: [paintmeyellow/taskmanager](https://github.com/paintmeyellow/taskmanager)
