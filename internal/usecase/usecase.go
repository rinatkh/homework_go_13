package usecase

import (
	"context"
	"strings"
	"sync"

	"github.com/rinatkh/homework_go_13/internal/note"
)

const maxActiveNotes = 50

type UseCase struct {
	changeMu   sync.Mutex
	repository Repository
}

func New(repository Repository) *UseCase {
	return &UseCase{repository: repository}
}

func (uc *UseCase) Create(ctx context.Context, userID int64, input note.CreateInput) (note.Note, error) {
	uc.changeMu.Lock()
	defer uc.changeMu.Unlock()
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return note.Note{}, note.ErrEmptyTitle
	}
	if err := uc.ensureSlot(ctx, userID); err != nil {
		return note.Note{}, err
	}
	// TODO: передай в Create заметку с проверенным userID в OwnerID.
	// Клиент не должен присылать OwnerID в JSON.
	_ = ctx
	_ = userID
	_ = input
	return note.Note{}, note.ErrTODO
}

func (uc *UseCase) List(ctx context.Context, userID int64) ([]note.Note, error) {
	// TODO: возвращай только Notes текущего пользователя.
	_ = ctx
	_ = userID
	return nil, note.ErrTODO
}

func (uc *UseCase) Get(ctx context.Context, userID, noteID int64) (note.Note, error) {
	// TODO: загрузи note.Note и верни note.ErrForbidden, если OwnerID != userID.
	_ = ctx
	_ = userID
	_ = noteID
	return note.Note{}, note.ErrTODO
}

func (uc *UseCase) Update(ctx context.Context, userID, noteID int64, input note.UpdateInput) (note.Note, error) {
	uc.changeMu.Lock()
	defer uc.changeMu.Unlock()
	// TODO: вызови Get с userID, передай ошибку без записи. Примени applyPatch и сохрани результат через Update.
	_ = ctx
	_ = userID
	_ = noteID
	_ = input
	return note.Note{}, note.ErrTODO
}

func (uc *UseCase) Delete(ctx context.Context, userID, noteID int64) error {
	// TODO: загрузи note.Note, проверь OwnerID и только затем вызывай Delete.
	_ = ctx
	_ = userID
	_ = noteID
	return note.ErrTODO
}

// Правила ДЗ 12. Теперь у каждого владельца свой лимит.
func (uc *UseCase) ensureSlot(ctx context.Context, ownerID int64) error {
	count, err := uc.repository.CountActive(ctx, ownerID)
	if err != nil {
		return err
	}
	if count >= maxActiveNotes {
		return note.ErrActiveLimit
	}
	return nil
}
func (uc *UseCase) applyPatch(ctx context.Context, n note.Note, in note.UpdateInput) (note.Note, error) {
	if in.Title == nil && in.Text == nil && in.Archived == nil {
		return note.Note{}, note.ErrNoChanges
	}
	if in.Title != nil {
		n.Title = strings.TrimSpace(*in.Title)
		if n.Title == "" {
			return note.Note{}, note.ErrEmptyTitle
		}
	}
	if in.Text != nil {
		n.Text = *in.Text
	}
	if in.Archived != nil {
		if *in.Archived {
			if err := n.ValidateArchive(); err != nil {
				return note.Note{}, err
			}
		} else if !n.IsActive() {
			if err := uc.ensureSlot(ctx, n.OwnerID); err != nil {
				return note.Note{}, err
			}
		}
		n.Archived = *in.Archived
	}
	return n, nil
}
