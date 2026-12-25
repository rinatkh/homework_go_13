package authcase

import (
	"context"

	"github.com/rinatkh/homework_go_13/internal/user"
)

// PasswordHasher и TokenIssuer — небольшие интерфейсы потребителя. UseCase
// зависит от нужного поведения, а не от bcrypt и конкретной JWT-библиотеки.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	Issue(userID int64) (string, error)
}

type UseCase struct {
	repository Repository
	hasher     PasswordHasher
	tokens     TokenIssuer
}

func New(repository Repository, hasher PasswordHasher, tokens TokenIssuer) *UseCase {
	return &UseCase{repository: repository, hasher: hasher, tokens: tokens}
}

func (uc *UseCase) Register(ctx context.Context, input user.RegisterInput) (user.User, error) {
	// TODO:
	// 1. Нормализуй email через TrimSpace + ToLower.
	// 2. Проверь email и длину пароля от 8 до 72 байт без TrimSpace.
	// 3. Убедись через Repository, что email ещё не занят.
	// 4. Получи hash через PasswordHasher.
	// 5. Сохрани user.User только с PasswordHash, не с plaintext password.
	//
	// UseCase не должен импортировать net/http, bcrypt или JWT library.
	_ = ctx
	_ = input
	return user.User{}, user.ErrTODO
}

func (uc *UseCase) Login(ctx context.Context, input user.LoginInput) (user.LoginResult, error) {
	// TODO:
	// 1. Найди user.User по normalized email.
	// 2. Отсутствующий user.User и неправильный password должны давать одну внешнюю
	//    ошибку user.ErrInvalidCredentials.
	// 3. Сравни password через PasswordHasher.Compare.
	// 4. Получи token через TokenIssuer и верни user.LoginResult.
	_ = ctx
	_ = input
	return user.LoginResult{}, user.ErrTODO
}
