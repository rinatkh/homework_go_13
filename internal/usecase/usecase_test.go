package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/rinatkh/homework_go_13/internal/note"
)

func TestOwnerCanUpdateAndDelete(t *testing.T) {
	repository := newRepositoryMock()
	repository.items[1] = note.Note{ID: 1, OwnerID: 7, Title: "before"}
	uc := New(repository)

	title := "after"
	updated, err := uc.Update(context.Background(), 7, 1, note.UpdateInput{Title: &title})
	if err != nil || updated.Title != "after" {
		t.Fatalf("Update() = %+v, %v", updated, err)
	}
	if err := uc.Delete(context.Background(), 7, 1); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestAnotherUserGetsForbidden(t *testing.T) {
	repository := newRepositoryMock()
	repository.items[1] = note.Note{ID: 1, OwnerID: 7, Title: "private"}
	uc := New(repository)

	_, err := uc.Get(context.Background(), 8, 1)
	if !errors.Is(err, note.ErrForbidden) {
		t.Fatalf("Get() error = %v, want note.ErrForbidden", err)
	}
	if err := uc.Delete(context.Background(), 8, 1); !errors.Is(err, note.ErrForbidden) {
		t.Fatalf("Delete() error = %v, want note.ErrForbidden", err)
	}
	if _, ok := repository.items[1]; !ok {
		t.Fatal("foreign note was deleted")
	}
}

func TestListContainsOnlyOwnerNotes(t *testing.T) {
	repository := newRepositoryMock()
	repository.items[1] = note.Note{ID: 1, OwnerID: 7, Title: "mine"}
	repository.items[2] = note.Note{ID: 2, OwnerID: 8, Title: "foreign"}
	uc := New(repository)

	result, err := uc.List(context.Background(), 7)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(result) != 1 || result[0].OwnerID != 7 {
		t.Fatalf("List() = %+v", result)
	}
}
