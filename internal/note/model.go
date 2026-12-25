// Package note содержит модель заметки и её правила.
package note

import "time"

type Note struct {
	ID        int64
	OwnerID   int64
	Title     string
	Text      string
	Archived  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateInput struct {
	Title string
	Text  string
}

type UpdateInput struct {
	Title    *string
	Text     *string
	Archived *bool
}

func (n Note) IsActive() bool { return !n.Archived }
func (n Note) ValidateArchive() error {
	if n.Archived {
		return ErrAlreadyArchive
	}
	return nil
}
