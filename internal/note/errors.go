package note

import "errors"

var (
	ErrNoChanges      = errors.New("нет полей для изменения")
	ErrAlreadyArchive = errors.New("заметка уже в архиве")
	ErrActiveLimit    = errors.New("достигнут лимит активных заметок")
	ErrTODO           = errors.New("TODO: implement note ownership")
	ErrNotFound       = errors.New("note not found")
	ErrForbidden      = errors.New("access to note is forbidden")
	ErrEmptyTitle     = errors.New("title must not be empty")
)
