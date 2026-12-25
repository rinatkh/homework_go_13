package handler

import (
	"context"

	"github.com/rinatkh/homework_go_13/internal/note"
)

// Обработчик описывает только те действия, которые вызывает сам.
type NoteUseCase interface {
	Create(ctx context.Context, userID int64, input note.CreateInput) (note.Note, error)
	List(ctx context.Context, userID int64) ([]note.Note, error)
	Get(ctx context.Context, userID, noteID int64) (note.Note, error)
	Update(ctx context.Context, userID, noteID int64, input note.UpdateInput) (note.Note, error)
	Delete(ctx context.Context, userID, noteID int64) error
}
