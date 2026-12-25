# Задача 9. Защищённые маршруты

Добавьте в internal/httpapi/router_test.go табличный тест TestProtectedMethods. Для всех пяти маршрутов заметок без токена проверьте 401 и WWW-Authenticate со значением Bearer. Для GET /health проверьте 200. Используйте готовые newRouter и request.

## Проверка

```bash
go test ./internal/httpapi -run Protected -v
```
