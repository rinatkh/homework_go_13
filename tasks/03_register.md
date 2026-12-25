# Задача 3. Регистрация

В internal/usecase/authcase/usecase.go реализуйте Register. Нормализуйте адрес, проверьте части до и после @. Пароль должен занимать от 8 до 72 байт. Сохраните пробелы пароля. Продолжайте создание только при user.ErrNotFound. Для занятого адреса верните user.ErrAlreadyExists. Вызовите Hash и сохраните пользователя с PasswordHash.

## Проверка

```bash
go test ./internal/usecase/authcase -run Register -v
```
