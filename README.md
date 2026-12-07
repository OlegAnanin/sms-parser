# SMS Parser

Учебный HTTP-сервис на Go для разбора банковских SMS. Принимает текст сообщения и возвращает номер карты, телефон и предполагаемую операцию: `block`, `unblock` или `unknown`.

**Вариант 3 · Ананин Олег · MFAI-05**

## API

| Метод и путь | Назначение |
| --- | --- |
| `POST /parse` | Разбирает SMS из поля `text` в JSON |
| `GET /metrics` | Возвращает число успешно обработанных запросов с момента запуска |

Пример запроса к `POST /parse`:

```json
{"text":"Разблокируйте карту 1234567890123456"}
```

Ответ:

```json
{"card":"1234567890123456","phone":"","type":"unblock"}
```

Парсер ищет отдельные группы из 16 цифр для карты и 11 цифр для телефона. Реквизиты, которых нет в сообщении, возвращаются пустыми строками. В журнал записываются только время и тип операции.

## Быстрый запуск

Нужен Go 1.22 или новее. В PowerShell из корня проекта:

```powershell
$env:SMS_ADDR = '127.0.0.1:8080'
$env:SMS_AUDIT = 'audit.log'
go run ./cmd/server
```

Во втором окне PowerShell:

```powershell
$body = @{ text = 'Разблокируйте карту 1234567890123456' } | ConvertTo-Json -Compress
Invoke-RestMethod http://127.0.0.1:8080/parse -Method Post -ContentType 'application/json; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes($body))
```

## Архитектура и тесты

HTTP-адаптер принимает JSON и передаёт текст в прикладной сервис. Сервис проверяет вход, вызывает парсер, записывает результат операции в аудит и обновляет счётчик.

| Часть | Код |
| --- | --- |
| Запуск и настройки | [cmd/server](cmd/server) |
| HTTP, аудит и метрики | [adapters](adapters) |
| Сценарий обработки запроса | [application](application) |
| Правила разбора SMS | [domain](domain) |

```powershell
go test -v ./...
```

Юнит-тест проверяет правила парсера. Интеграционный тест отправляет запросы к тестовому HTTP-серверу и проверяет ответы, аудит и счётчик.

## Материалы проекта

| Этап | Файлы |
| --- | --- |
| Анализ прототипа | [Паспорт проекта](docs/PR1_Ananin.xlsx), [исходный прототип](baseline/sms_parser.go) |
| Требования | [Критерии приёмки и трассировка](docs/PR2_Ananin.xlsx) |
| Архитектура | [Слои](docs/layered-architecture.md), [контейнеры](docs/c4-container.md), [компоненты](docs/c4-component.md), [обоснование](docs/rationale.md), [OpenAPI](docs/openapi.yaml) |
| Тестирование | [Юнит-тест](domain/parser_test.go), [интеграционный тест](adapters/http_test.go), [материалы ПР-5](docs/PR5_Ananin.txt) |
