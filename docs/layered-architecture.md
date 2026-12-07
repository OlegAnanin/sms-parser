# Слои и три проблемы исходника
```mermaid
flowchart LR
 HTTP["POST /parse"] --> Controller["HTTP-контроллер: JSON вместо Scanln (1)"]
 Controller --> UseCase["Run: валидация, извлечение, аудит"]
 UseCase --> Extractor["Порт Extractor"]
 UseCase --> Audit["Порт Audit"]
 UseCase --> Metrics["Порт Metrics"]
 Extractor -.-> Parser["Parser: целые группы цифр (2)"]
 Audit -.-> File["log.Logger: append без текста SMS (3)"]
 Metrics -.-> Counter["Атомарный счётчик"]
```
Пунктир связывает порт с его реализацией. Сборка зависимостей находится в cmd/server.
