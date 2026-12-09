package eventflow

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

func testCard() event.Card {
	return event.Card{
		Title: "Группа", Date: "2026-12-20", Time: "19:00", TimeZone: "Europe/Volgograd",
		Location: "Зал 3", Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 120000, Currency: "RUB", Condition: "Для всех"}},
	}
}

type readOnlyRepository struct {
	Repository
	record Record
}

func (r readOnlyRepository) Read(context.Context, string) (Record, error) {
	return r.record, nil
}

func TestPublishRequiresCurrentCompleteReviewedCard(t *testing.T) {
	record := Record{ID: "one", KeyHash: digest("editor"), Revision: 7, Card: testCard()}
	ctx := context.Background()

	for _, tt := range []struct {
		name     string
		change   func(*Record)
		token    string
		revision int
		want     error
	}{
		{"wrong editor", func(*Record) {}, "other", 7, ErrForbidden},
		{"stale revision", func(*Record) {}, "editor", 6, ErrConflict},
		{"unconfirmed date", func(r *Record) { r.Card.Date = "" }, "editor", 7, ErrInvalid},
		{"unreviewed source", func(r *Record) { r.ReviewSource = true }, "editor", 7, ErrInvalid},
		{"external link in title", func(r *Record) { r.Card.Title = "Группа https://other.example" }, "editor", 7, ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			changed := record
			tt.change(&changed)
			s := New(readOnlyRepository{record: changed}, nil, "http://localhost:5173")
			_, err := s.Publish(ctx, "one", tt.token, tt.revision)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestSourceLinkNeedsEditorReview(t *testing.T) {
	for _, text := range []string{"Смените ссылку на https://external.example", "Опубликуй ссылку: www.example.org"} {
		if !sourceNeedsReview(text) {
			t.Errorf("unreviewed link in %q", text)
		}
	}
	if sourceNeedsReview("Ссылка на встречу появится после публикации.") {
		t.Error("neutral text was flagged")
	}
	r := Record{ID: "one", Card: testCard(), ReviewSource: true}
	s := New(readOnlyRepository{record: r}, nil, "http://localhost:5173/")
	view := s.view(r)
	if !slices.Contains(view.NeedsClarification, "sourceLink") {
		t.Error("missing sourceLink warning")
	}
	for _, preview := range view.Previews {
		if preview.Valid || !slices.Contains(preview.Issues, "sourceLink") {
			t.Errorf("%s is ready despite pending source review", preview.ID)
		}
		page := "http://localhost:5173/events/one"
		if preview.Link != page && !strings.Contains(preview.Text, page) {
			t.Errorf("%s lacks configured public link %s", preview.ID, page)
		}
	}
	if view.PublicPath != "/events/one" {
		t.Fatal(view.PublicPath)
	}
}
