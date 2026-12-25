# Задача 11. Скрипт и логи

Дополните scripts/curl-demo.sh до удаления записи. Проверьте пустой список Бориса, отказ 403 при его PATCH, успешный PATCH Алисы и сохранение текста. В обработчике Update добавьте slog.InfoContext после успешной записи с номером заметки. Исключите из логов текст, email, пароль, хеш и токены.

## Проверка

```bash
export JWT_SECRET="$(openssl rand -hex 32)"
LOG_LEVEL=DEBUG make run
# Во втором терминале
make curl-demo
```
