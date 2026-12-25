# Задача 8. Владелец заметки

В internal/usecase/usecase.go завершите Create, List, Get, Update и Delete. Владельца берите из userID. Для чужой записи верните note.ErrForbidden до изменения. В Update используйте Get, затем готовый applyPatch и Repository.Update. Сохраните блокировку вокруг проверки лимита и записи. Реализуйте ListByOwner в internal/repository/memory/note.go под RLock, верните свои записи по возрастанию ID.

## Проверка

```bash
go test -race ./internal/usecase ./internal/repository/memory
```
