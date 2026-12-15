# SMS Parser. Тестирование сервиса

Ананин Олег Иванович · MFAI-05 · Вариант 3

Сервис выделяет номер карты, телефон и тип обращения из одной SMS. Банковские операции не выполняются. Учебный стенд использует синтетические данные и локальный HTTP.

## Сборка и запуск

Требуется Go 1.22 или новее. Внешних зависимостей нет. Команды для Windows PowerShell выполняются из каталога с go.mod и config.json.

```powershell
go version
go vet ./...
go test -count=1 -v ./...
go build -o server.exe ./cmd/server
.\server.exe -config .\config.json
```

При успешном запуске сервер ожидает запросы без вывода текста SMS. Остановка — Ctrl+C. Для проверки во втором окне PowerShell:

```powershell
$body = @{text='Разблокируйте карту 0123456789012345, тел. +70000000000'} | ConvertTo-Json -Compress
Invoke-RestMethod -Uri 'http://127.0.0.1:8080/parse' -Method Post -ContentType 'application/json; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes($body))
Invoke-RestMethod -Uri 'http://127.0.0.1:8080/metrics'
```

Эквивалентный запрос из Bash:

```bash
curl -fsS -H 'Content-Type: application/json' --data '{"text":"Разблокируйте карту 0123456789012345, тел. +70000000000"}' http://127.0.0.1:8080/parse
```

Ожидаемый HTTP 200:

```json
{"card":"0123456789012345","phone":"+70000000000","type":"unblock"}
```

После первого успешного запроса в новом процессе метрика равна `sms_processed_total 1`. В журнале появится время UTC и `operation=unblock`. Два способа вызова подряд дадут две записи.

## Вход и ошибки

POST /parse принимает один JSON-объект с единственным полем text. Обязателен Content-Type application/json. Поддерживается параметр charset=utf-8. Карта и телефон возвращаются строками. При отсутствии реквизита соответствующее значение пустое. Для конфликта команд, прямого отрицания или отсутствия команды тип равен unknown.

| Ответ | Условие |
|---|---|
| 400, invalid request | Нарушена структура, кодировка UTF-8 или лимит. Текст пустой либо состоит из пробелов. |
| 500, audit unavailable | Не удалось записать тип операции. Счётчик не меняется. |

## Конфигурация и структура

Флаг `-config` задаёт путь к JSON. По умолчанию читается config.json из рабочего каталога. Значения SMS_ADDR и SMS_AUDIT при наличии заменяют address и audit_file. Родительский каталог файла должен существовать.

| Настройка | Назначение |
|---|---|
| address, audit_file | Адрес сервера и путь журнала дозаписи |
| max_text_chars, max_body_bytes | Ограничения декодированного текста в символах Unicode и HTTP-тела в байтах |
| read_seconds, write_seconds | Ограничение времени чтения запроса и записи ответа |
| idle_seconds, shutdown_seconds | Ожидание следующего запроса и завершения активных запросов при остановке |

По контракту ПР-3 длина текста ограничена 2 048 символами, размер тела запроса — 32 768 байт.

- domain — выделение реквизитов и классификация.
- application — проверка текста, порты Extractor, Audit и Metrics, порядок вызовов.
- adapters — HTTP-маршруты, файловый аудит, атомарный счётчик.
- cmd/server — чтение конфигурации, создание зависимостей и жизненный цикл сервера.

[Стратегия и результаты тестирования](TESTING.md)

[Аудит кода ПР-4](review.md)

## Проектная документация

- [ПР-1. Паспорт и бэклог](docs/PR1_Ananin.xlsx)
- [ПР-2. Требования и трассировка](docs/PR2_Ananin.xlsx)
- [Слои](docs/layered-architecture.md)
- [Диаграмма контейнеров](docs/c4-container.md)
- [Диаграмма компонентов](docs/c4-component.md)
- [Контракт API](docs/openapi.yaml)
- [Архитектурные решения](docs/rationale.md)
- [Исходный прототип](baseline/sms_parser.go)

Нагрузочная проверка (Python 3.9+, отдельный локальный процесс):

```powershell
go build -o server.exe ./cmd/server
python checks/load.py .\server.exe
```
