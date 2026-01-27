package services

import (
	"context"
	"log/slog"

	"github.com/DevKayoS/go-notePad/internal/errors"
	"github.com/DevKayoS/go-notePad/internal/store/pgstore"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NoteServices struct {
	repository NotepadRepository
}

type NoteCreateRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type NotepadRepository interface {
	CreateNote(ctx context.Context, arg pgstore.CreateNoteParams) (int64, error)
	ListNotes(ctx context.Context) ([]pgstore.Notepad, error)
	GetNoteById(ctx context.Context, id int64) (pgstore.Notepad, error)
}

func NewNoteService(pool *pgxpool.Pool) *NoteServices {
	return &NoteServices{repository: pgstore.New(pool)}
}

func (ns *NoteServices) Create(ctx context.Context, body NoteCreateRequest) error {
	if body.Title == "" {
		return errors.BadRequest("Title can not be empty")
	}

	if len(body.Title) <= 3 {
		return errors.BadRequest("Title is too short")
	}

	if len(body.Title) >= 500 {
		return errors.BadRequest("Title is too long")
	}

	_, err := ns.repository.CreateNote(ctx, pgstore.CreateNoteParams{
		Title:   body.Title,
		Content: body.Content,
	})
	if err != nil {
		return errors.Internal("something went wrong", err)
	}

	return nil
}

func (ns *NoteServices) List(ctx context.Context) ([]pgstore.Notepad, error) {
	notePads, err := ns.repository.ListNotes(ctx)
	if err != nil {
		slog.Error("[NoteServices.list]: algo deu errado", err)
		return nil, errors.Internal("something went wrong", err)
	}

	return notePads, nil
}
