# Homework 13 — защищённый Notes API

Продолжаем Notes API из ДЗ 12. Добавьте регистрацию и вход, защитите маршруты и проверяйте владельца заметок. Выполняйте [12 практических заданий](docs/task.md) по порядку.

Модель note.Note сохраняет архив, CreatedAt и UpdatedAt. PATCH меняет только переданные поля. Публичный ответ содержит id, title, text, archived и created_at. Лимит в 50 активных заметок действует отдельно для каждого владельца. Создание и возврат из архива занимают место.

Обработчики используют [NoteUseCase](internal/httpapi/handler/usecase.go) и [AuthUseCase](internal/httpapi/handler/auth_usecase.go). Сценарии лежат в [usecase](internal/usecase/usecase.go) и [authcase](internal/usecase/authcase/usecase.go). Каждый пакет описывает собственный интерфейс Repository. Моки вынесены в отдельные файлы `*_mock_test.go`. Используйте `make test-mocks` после реализации соответствующих TODO.

Заметки остаются в памяти. Для пользователей выделена вторая map. Новый шаг — выборка по OwnerID. В ДЗ 14 к этому списку добавятся поиск и выдача по страницам.

## Целевая схема

```text
POST /register, POST /login
  → AuthHandler → AuthUseCase → UserRepository
                         ├→ PasswordHasher
                         └→ TokenIssuer

Authorization: Bearer <token>
  → AuthMiddleware → request.Context(userID)
  → NoteHandler → Note UseCase → ownership → NoteRepository
```

## API contract

Public:

| Method | Path | Успех |
|---|---|---:|
| `GET` | `/health` | `200` |
| `POST` | `/register` | `201` |
| `POST` | `/login` | `200` |

Protected:

| Method | Path | Успех |
|---|---|---:|
| `POST` | `/notes` | `201` |
| `GET` | `/notes` | `200` |
| `GET` | `/notes/{id}` | `200` |
| `PATCH` | `/notes/{id}` | `200` |
| `DELETE` | `/notes/{id}` | `204` |

## Request examples

Register:

```json
{
  "email": "alice@example.com",
  "password": "secret123"
}
```

Response `201 Created`:

```json
{
  "id": 1,
  "email": "alice@example.com"
}
```

PasswordHash не возвращается.

Login response `200 OK`:

```json
{
  "token": "ey..."
}
```

Protected request:

```http
GET /notes HTTP/1.1
Authorization: Bearer ey...
```

## Status codes

| Ситуация | Status |
|---|---:|
| Неверный JSON, ID или данные регистрации | `400` |
| invalid credentials или token | `401` |
| доступ к чужой Note | `403` |
| Note отсутствует | `404` |
| Адрес занят, повторный архив или превышен лимит | `409` |
| Пустой заголовок или пустой PATCH | `422` |
| unexpected error | `500` |

## Порядок работы

Откройте [список заданий](docs/task.md). В каждом файле есть условие и команда проверки.

## Стартовая проверка

```bash
make check-start
```

Starter компилируется и проходит `go vet`. Полный набор tests до реализации
TODO намеренно падает:

```bash
make test
```

Это нормально. Ошибка теста описывает следующий недостающий contract.

## Что разрешено менять

- тела функций с `TODO`;
- небольшие private helpers рядом с ними;
- свои дополнительные tests;
- скрипт curl-demo и безопасное логирование.

## Что не менять

- module path;
- публичные signatures;
- готовые tests и ожидаемые status codes;
- JSON field names;
- routes;
- dependency direction.

Не добавляйте сторонний router, global user state или mocking
framework.

## Acceptance criteria

- `make ci` проходит;
- password никогда не хранится plaintext;
- response и JWT не содержат PasswordHash;
- register duplicate возвращает `409`;
- invalid credentials и token возвращают `401`;
- protected endpoint без token возвращает `401`;
- token с правильной подписью передаёт `userID` через context;
- каждый пользователь получает только свои Notes;
- чужая Note даёт `403` и не изменяется;
- отсутствующая Note даёт `404`;
- middleware не проверяет ownership;
- UseCase не импортирует `net/http` или JWT package;
- map и nextID защищены mutex;
- `go test -race ./...` не находит гонок;
- После перезапуска обе коллекции пусты.

## Проверка после решения

```bash
make fmt
make test-unit
make test
make test-race
make vet
make ci
```

Для каждого нового запуска создавайте свежий ключ. После остановки сервера обе коллекции очищаются, и номера пользователей снова начинаются с единицы.

```bash
export JWT_SECRET="$(openssl rand -hex 32)"
LOG_LEVEL=DEBUG make run
# второй терминал
make curl-demo
```

## Bonus

Необязательная задача: добавить role `admin`, которая позволяет читать все
Notes. Основной ownership contract менять нельзя. Сначала полностью завершите
обязательные пункты.
