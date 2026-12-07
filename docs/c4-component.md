# Компоненты API Service
```mermaid
C4Component
Container_Boundary(api, "API Service") {
Component(http, "REST Controller", "adapters.Handler", "Декодирует JSON")
Component(usecase, "Use Case", "application.Service", "Проверяет вход")
Component(parser, "Model Adapter", "domain.Parser", "Правила извлечения")
Component(audit, "Audit Adapter", "adapters.Audit", "Запись типа операции")
Component(counter, "Metrics Adapter", "adapters.Metrics", "Счётчик успехов")
}
Rel(http, usecase, "1. Run")
Rel(usecase, parser, "2. Extractor.Parse")
Rel(usecase, audit, "3. Audit.Record")
Rel(usecase, counter, "4. Metrics.Count")
```
После записи и подсчёта контроллер отдаёт JSON. При ошибке аудита шаг 4 пропускается.
