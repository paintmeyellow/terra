## Инициализация сервиса

Команда init позволяет инициализировать новый сервис. Ниже приведены подробности о команде и ее использовании.

```bash
terra init <service_name> --proto <path_to_proto_file> [--proto <path_to_another_proto_file>]
```

* `<service_name>`: Имя сервиса, который вы хотите инициализировать. Это обязательный аргумент.
* `--proto <path_to_proto_file>`: Путь к файлу .proto схемы сервиса.
Этот флаг может быть использован несколько раз для указания нескольких файлов.

Пример использования:

```bash
terra init demoservice --proto api/demo-service.proto
```
