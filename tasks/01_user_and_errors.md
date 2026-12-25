# Задача 1. Публичный ответ пользователя

Напишите TestUserResponse в internal/httpapi/mapper/user_test.go. Передайте User с тестовым PasswordHash в UserToResponse. Закодируйте результат через json.Marshal и проверьте, что в JSON ровно два поля, id и email.

## Проверка

```bash
go test ./internal/httpapi/mapper -run UserResponse -v
```
