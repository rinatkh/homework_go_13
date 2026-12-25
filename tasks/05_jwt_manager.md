# Задача 5. Выпуск и проверка JWT

В internal/auth/token.go реализуйте Issue и Verify. Используйте библиотеку jwt/v5, HS256, user_id, iat и обязательный exp. Проверяйте длину ключа от 32 байт, положительный ID и положительный срок при выпуске. При проверке задайте WithExpirationRequired, WithValidMethods и WithTimeFunc(m.now). Неверный токен должен дать ErrInvalidToken.

## Проверка

```bash
go test ./internal/auth -v
```
