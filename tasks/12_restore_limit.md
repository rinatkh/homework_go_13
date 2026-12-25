# Задача 12. Лимит при возврате из архива

Добавьте TestRestoreAtLimit в internal/usecase/usecase_test.go. Через newRepositoryMock() подготовьте 50 активных и одну архивную заметку Алисы. Передайте указатель на false в Archived. Проверьте note.ErrActiveLimit и сохранение архива. Создайте заметку Бориса через Create и убедитесь, что чужой лимит ему не мешает. Для ручного заполнения items задайте nextID выше всех занятых номеров.

## Проверка

```bash
go test ./internal/usecase -run RestoreAtLimit -v
make ci
```
