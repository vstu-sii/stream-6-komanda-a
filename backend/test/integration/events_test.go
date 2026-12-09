package integration

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"

	"sii.local/announcement/internal/adapters/outbound/sqlite"
	"sii.local/announcement/internal/domain/event"
	"sii.local/announcement/internal/usecase/eventflow"
)

func sampleCard() event.Card {
	return event.Card{
		Title: "Учебная встреча", Date: "2026-12-12", Time: "16:00", TimeZone: "Europe/Volgograd", Location: "Учебная студия",
		Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 150000, Currency: "RUB", Condition: "Для всех"}},
	}
}

func extract(text string, previous *event.Card) event.Card {
	if previous != nil {
		card := *previous
		card.Date = ""
		return card
	}
	return sampleCard()
}

func openService(t *testing.T, path string) (*sqlite.Store, *eventflow.Service) {
	t.Helper()
	store, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return store, eventflow.New(store, extract, "http://localhost:5173")
}

func TestPublishedSnapshotAndCoverSurviveRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "events.sqlite")
	store, s := openService(t, path)
	cover := []byte{1, 2, 3, 4}
	created, key, err := s.Create(ctx, "Первый текст", cover, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	if key == "" || key == created.ID || created.Revision != 1 || created.PublishedRevision != 0 {
		t.Fatal("invalid new record")
	}
	if _, err := s.Public(ctx, created.ID); !errors.Is(err, eventflow.ErrNotFound) {
		t.Fatalf("new draft is public: %v", err)
	}
	if _, _, err := s.Image(ctx, created.ID, ""); !errors.Is(err, eventflow.ErrNotFound) {
		t.Fatalf("new image is public: %v", err)
	}
	if _, err := s.Get(ctx, created.ID, "wrong"); !errors.Is(err, eventflow.ErrForbidden) {
		t.Fatalf("foreign editor: %v", err)
	}
	if _, err := s.Publish(ctx, created.ID, key, 1); err != nil {
		t.Fatal(err)
	}
	change, err := s.Reextract(ctx, created.ID, key, 1, "Перенесём встречу, дату уточним")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, created.ID, key, change.Revision); !errors.Is(err, eventflow.ErrInvalid) {
		t.Fatalf("unresolved date: %v", err)
	}
	fixed := change.Card
	fixed.Date = "2026-12-20"
	saved, err := s.Update(ctx, created.ID, key, change.Revision, fixed)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, s = openService(t, path)
	t.Cleanup(func() { store.Close() })
	public, err := s.Public(ctx, created.ID)
	if err != nil || public.Date != "2026-12-12" {
		t.Fatalf("public snapshot after restart: %v %+v", err, public)
	}
	loaded, err := s.Get(ctx, created.ID, key)
	if err != nil || loaded.Card.Date != fixed.Date || len(loaded.Previews) != 5 || loaded.PublicPath != created.PublicPath {
		t.Fatalf("draft after restart: %v %+v", err, loaded)
	}
	for range 2 {
		result, err := s.Publish(ctx, created.ID, key, saved.Revision)
		if err != nil || result.PublishedRevision != saved.Revision || result.Revision != saved.Revision {
			t.Fatalf("repeated publish: %v %+v", err, result)
		}
	}
	public, err = s.Public(ctx, created.ID)
	if err != nil || public.Date != fixed.Date {
		t.Fatalf("new snapshot: %v %+v", err, public)
	}
	b, mime, err := s.Image(ctx, created.ID, "")
	if err != nil || mime != "image/png" || !bytes.Equal(b, cover) {
		t.Fatalf("cover: %q, %v", mime, err)
	}
}

func TestOnlyOneConcurrentEditorUpdateSucceeds(t *testing.T) {
	ctx := context.Background()
	store, s := openService(t, filepath.Join(t.TempDir(), "events.sqlite"))
	t.Cleanup(func() { store.Close() })
	initial, key, err := s.Create(ctx, "Встреча", []byte{1}, "image/png")
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	start := make(chan struct{})
	for _, date := range []string{"2026-12-19", "2026-12-20"} {
		go func() {
			<-start
			changed := initial.Card
			changed.Date = date
			_, err := s.Update(ctx, initial.ID, key, initial.Revision, changed)
			results <- err
		}()
	}
	close(start)
	var successes, conflicts int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			successes++
		case errors.Is(err, eventflow.ErrConflict):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("success=%d conflict=%d", successes, conflicts)
	}
}
