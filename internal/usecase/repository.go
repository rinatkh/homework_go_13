package usecase

import (
	"context"

	"github.com/rinatkh/homework_go_13/internal/note"
)

type ActiveCounter interface {
	CountActive(ctx context.Context, ownerID int64) (int, error)
}
type Repository interface {
	ActiveCounter
	Create(ctx context.Context, value note.Note) (note.Note, error)
	ListByOwner(ctx context.Context, ownerID int64) ([]note.Note, error)
	Get(ctx context.Context, id int64) (note.Note, error)
	Update(ctx context.Context, value note.Note) (note.Note, error)
	Delete(ctx context.Context, id int64) error
}
