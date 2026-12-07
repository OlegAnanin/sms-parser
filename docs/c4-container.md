# Контейнеры
```mermaid
C4Container
Person(operator, "Банковская система", "Клиент сервиса")
System_Boundary(service, "SMS Parser") {
 Container(api, "API Service", "Go", "HTTP, Use Case и адаптер извлечения в одном процессе")
 ContainerDb(audit, "Log Storage", "Файл", "Журнал операций")
}
System_Ext(mon, "Мониторинг", "Потребитель метрик")
System_Ext(archive, "Архив логов", "Внешняя система банка")
Rel(operator, api, "Передаёт SMS", "HTTP/JSON, локальный стенд")
Rel(api, audit, "Дописывает тип операции", "Файловый ввод-вывод")
Rel(mon, api, "Читает /metrics", "HTTP")
Rel(archive, audit, "Возможный сбор журнала", "Файловый агент")
```
Use Case и Model Adapter поставляются вместе с API. Отдельные процессы для них не нужны. Внешний архив и мониторинг показаны как точки интеграции. Для развёртывания в сети банка потребуется HTTPS на входе.
