package usecase

import (
	"context"

	"github.com/rinatkh/homework_go_13/internal/note"
)

var _ Repository = (*repositoryMock)(nil)

type repositoryMock struct {
	items  map[int64]note.Note
	nextID int64
}

func newRepositoryMock() *repositoryMock {
	return &repositoryMock{items: make(map[int64]note.Note), nextID: 1}
}

func (r *repositoryMock) Create(_ context.Context, value note.Note) (note.Note, error) {
	value.ID = r.nextID
	r.nextID++
	r.items[value.ID] = value
	return value, nil
}
func (r *repositoryMock) ListByOwner(_ context.Context, ownerID int64) ([]note.Note, error) {
	result := make([]note.Note, 0)
	for _, value := range r.items {
		if value.OwnerID == ownerID {
			result = append(result, value)
		}
	}
	return result, nil
}
func (r *repositoryMock) Get(_ context.Context, id int64) (note.Note, error) {
	value, ok := r.items[id]
	if !ok {
		return note.Note{}, note.ErrNotFound
	}
	return value, nil
}
func (r *repositoryMock) Update(_ context.Context, value note.Note) (note.Note, error) {
	r.items[value.ID] = value
	return value, nil
}
func (r *repositoryMock) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}

func (r *repositoryMock) CountActive(_ context.Context, ownerID int64) (int, error) {

	n := 0
	for _, v := range r.items {
		if v.OwnerID == ownerID && v.IsActive() {
			n++
		}
	}
	return n, nil
}
