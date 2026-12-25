# Задача 2. Пользователи в памяти

В internal/repository/memory/user.go реализуйте Create и GetByEmail. Приведите почту к нижнему регистру, уберите крайние пробелы. Проверяйте дубликат и изменяйте nextID под одной блокировкой. Для чтения используйте RLock. Напишите TestUserRepository для дубликата и отсутствующего адреса.

## Проверка

```bash
go test -race ./internal/repository/memory -run UserRepository
```
