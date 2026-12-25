# Задача 7. Проверка запроса

В internal/httpapi/middleware/auth.go реализуйте bearerToken и RequireUser. Разберите два слова, сравните схему Bearer без учёта регистра. Вызовите Verify. При отказе или неположительном ID вызовите unauthorized и завершите обработку. При успехе передайте запрос с новым контекстом в next ровно один раз.

## Проверка

```bash
go test ./internal/httpapi/middleware -v
```
