# Задача 10. Запрет изменения чужой записи

В internal/usecase/usecase_test.go добавьте TestForbiddenUpdate. Создайте newRepositoryMock(), сохраните заметку владельца 7 и вызовите Update от пользователя 8. Проверьте errors.Is с note.ErrForbidden и сравните запись до и после.

## Проверка

```bash
go test ./internal/usecase -run Forbidden -v
```
