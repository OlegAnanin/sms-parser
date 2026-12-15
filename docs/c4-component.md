# C4 · Компоненты API Service

```mermaid
C4Component
    Container_Boundary(api, "API Service · Go") {
        Component(rest, "REST Controller", "adapters.Handler", "POST /parse и JSON")
        Component(uc, "Use Case", "application.Service", "Проверка текста и порядок вызовов")
        Component(readout, "Metrics Handler", "adapters.Routes", "GET /metrics")
        Component(parser, "Model Adapter", "domain.Parser", "Извлечение и классификация")
        Component(audit, "Audit Adapter", "adapters.Audit", "Дозапись через log.Logger")
        Component(metrics, "Metrics Adapter", "adapters.Metrics", "Счётчик в памяти")
    }
    Rel(rest, uc, "1. Run")
    Rel(uc, parser, "2. Extractor.Parse")
    Rel(uc, audit, "3. Audit.Record")
    Rel(uc, metrics, "4. Metrics.Count")
    Rel(readout, metrics, "Total.Load")
    UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")
```

## Путь запроса и трассировка ПР-2

| Шаг | Вызов и результат | Требование и критерий | Бэклог |
|---|---|---|---|
| 1 | REST Controller декодирует один объект и вызывает `Run(text)`. Ошибка JSON или неприемлемый текст дают 400 до извлечения. | F1 / AC-F1, F5 / AC-F5 | T05, T06 |
| 2 | `Extractor.Parse(string) domain.Result` возвращает карту, телефон и тип. Конфликт команд даёт unknown. | F2 / AC-F2, F3 / AC-F3, F4 / AC-F4 | T03, T04 |
| 3 | `Audit.Record(string) error` получает только тип. Ошибка возвращает 500 без реквизитов. Шаг 4 пропускается. | F6 / AC-F6, F7 / AC-F7 | T07, T08 |
| 4 | `Metrics.Count()` увеличивает счётчик. Сценарий возвращает результат обработчику, который формирует JSON с кодом 200. | F1 / AC-F1, F8 / AC-F8 | T05, T09 |
| Независимый запрос | `GET /metrics` читает `Total.Load()` у того же экземпляра счётчика. Чтение не меняет число разборов. | F8 / AC-F8 | T09 |

При запуске `cmd/server` открывает журнал, создаёт адаптеры, передаёт их в Service и вызывает `adapters.Routes` для регистрации маршрутов. Если параметры отсутствуют или файл не открывается, сервер не начинает принимать запросы. Ошибка записи уже открытого журнала обрабатывается на шаге 3.

Счётчик отражает завершение разбора и записи. Он не подтверждает доставку HTTP-ответа клиенту.
