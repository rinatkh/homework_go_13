package memory

import (
	"context"
	"sync"
	"time"

	"github.com/rinatkh/homework_go_13/internal/note"
)

type NoteRepository struct {
	mu     sync.RWMutex
	nextID int64
	items  map[int64]note.Note
}

func NewNoteRepository() *NoteRepository {
	return &NoteRepository{nextID: 1, items: make(map[int64]note.Note)}
}

func (r *NoteRepository) Create(_ context.Context, value note.Note) (note.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	value.CreatedAt = time.Now().UTC()
	value.UpdatedAt = value.CreatedAt
	value.ID = r.nextID
	r.nextID++
	r.items[value.ID] = value
	return value, nil
}

func (r *NoteRepository) ListByOwner(_ context.Context, ownerID int64) ([]note.Note, error) {
	// TODO:
	// Под RLock собери только Notes с value.OwnerID == ownerID. Верни новый
	// slice и отсортируй его по ID, чтобы HTTP response был детерминированным.
	_ = r
	_ = ownerID
	return nil, note.ErrTODO
}

func (r *NoteRepository) Get(_ context.Context, id int64) (note.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	value, ok := r.items[id]
	if !ok {
		return note.Note{}, note.ErrNotFound
	}
	return value, nil
}

func (r *NoteRepository) Update(_ context.Context, value note.Note) (note.Note, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	old, ok := r.items[value.ID]
	if !ok {
		return note.Note{}, note.ErrNotFound
	}
	value.OwnerID = old.OwnerID
	value.CreatedAt = old.CreatedAt
	value.UpdatedAt = time.Now().UTC()
	r.items[value.ID] = value
	return value, nil
}

func (r *NoteRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[id]; !ok {
		return note.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *NoteRepository) CountActive(_ context.Context, ownerID int64) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := 0
	for _, v := range r.items {
		if v.OwnerID == ownerID && v.IsActive() {
			n++
		}
	}
	return n, nil
}
