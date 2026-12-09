package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	_ "modernc.org/sqlite"
	"sii.local/announcement/internal/domain/event"
	"sii.local/announcement/internal/usecase/eventflow"
	"sii.local/announcement/migrations"
)

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, statement := range []string{"PRAGMA busy_timeout = 5000", migrations.CreateEvents} {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Create(ctx context.Context, r eventflow.Record, image []byte, mime string) error {
	draft, err := json.Marshal(r.Card)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO events
		(id, key_hash, revision, source, draft, review_source, image, mime)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, r.ID, r.KeyHash, r.Revision, r.SourceText, string(draft), r.ReviewSource, image, mime)
	return err
}

const columns = "id, key_hash, revision, published_revision, source, draft, review_source"

func readRecord(row *sql.Row, missing error) (eventflow.Record, error) {
	var r eventflow.Record
	var draft string
	err := row.Scan(&r.ID, &r.KeyHash, &r.Revision, &r.PublishedRevision, &r.SourceText, &draft, &r.ReviewSource)
	if errors.Is(err, sql.ErrNoRows) {
		return r, missing
	}
	if err != nil {
		return r, err
	}
	err = json.Unmarshal([]byte(draft), &r.Card)
	return r, err
}

func (s *Store) Read(ctx context.Context, id string) (eventflow.Record, error) {
	row := s.db.QueryRowContext(ctx, "SELECT "+columns+" FROM events WHERE id = ?", id)
	return readRecord(row, eventflow.ErrNotFound)
}

func (s *Store) SaveDraft(ctx context.Context, r eventflow.Record, expected int) (eventflow.Record, error) {
	draft, err := json.Marshal(r.Card)
	if err != nil {
		return eventflow.Record{}, err
	}
	row := s.db.QueryRowContext(ctx, `UPDATE events SET source = ?, draft = ?, review_source = ?, revision = revision + 1
		WHERE id = ? AND revision = ? RETURNING `+columns, r.SourceText, string(draft), r.ReviewSource, r.ID, expected)
	return readRecord(row, eventflow.ErrConflict)
}

func (s *Store) Publish(ctx context.Context, id string, expected int) (eventflow.Record, error) {
	row := s.db.QueryRowContext(ctx, `UPDATE events SET published = draft, published_revision = revision
		WHERE id = ? AND revision = ? RETURNING `+columns, id, expected)
	return readRecord(row, eventflow.ErrConflict)
}

func (s *Store) Public(ctx context.Context, id string) (event.Card, error) {
	var payload string
	err := s.db.QueryRowContext(ctx, "SELECT published FROM events WHERE id = ? AND published_revision > 0", id).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return event.Card{}, eventflow.ErrNotFound
	}
	if err != nil {
		return event.Card{}, err
	}
	var card event.Card
	err = json.Unmarshal([]byte(payload), &card)
	return card, err
}

func (s *Store) Cover(ctx context.Context, id string) ([]byte, string, error) {
	var payload []byte
	var mime string
	err := s.db.QueryRowContext(ctx, "SELECT image, mime FROM events WHERE id = ?", id).Scan(&payload, &mime)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", eventflow.ErrNotFound
	}
	return payload, mime, err
}
