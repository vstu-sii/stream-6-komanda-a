package eventflow

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"regexp"
	"strings"

	"sii.local/announcement/internal/domain/event"
)

var (
	ErrNotFound  = errors.New("мероприятие не найдено")
	ErrForbidden = errors.New("нет доступа к черновику")
	ErrConflict  = errors.New("версия карточки изменилась")
	ErrInvalid   = errors.New("требуется проверка данных")
)

type Record struct {
	ID                string
	KeyHash           []byte
	Revision          int
	PublishedRevision int
	SourceText        string
	Card              event.Card
	ReviewSource      bool
}

type Repository interface {
	Create(context.Context, Record, []byte, string) error
	Read(context.Context, string) (Record, error)
	SaveDraft(context.Context, Record, int) (Record, error)
	Publish(context.Context, string, int) (Record, error)
	Public(context.Context, string) (event.Card, error)
	Cover(context.Context, string) ([]byte, string, error)
}

type View struct {
	ID                 string          `json:"id"`
	Revision           int             `json:"revision"`
	PublishedRevision  int             `json:"publishedRevision"`
	SourceText         string          `json:"sourceText"`
	Card               event.Card      `json:"card"`
	NeedsClarification []string        `json:"needsClarification"`
	Previews           []event.Preview `json:"previews"`
	PublicPath         string          `json:"publicPath"`
}

type Service struct {
	repo       Repository
	extract    func(string, *event.Card) event.Card
	publicBase string
}

func New(repo Repository, extract func(string, *event.Card) event.Card, publicBase string) *Service {
	return &Service{repo: repo, extract: extract, publicBase: strings.TrimRight(publicBase, "/")}
}

func digest(key string) []byte {
	hash := sha256.Sum256([]byte(key))
	return hash[:]
}

var linkSyntax = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://|www\.|mailto:|<a[[:space:]]|\[[^]]+\]\()`)
var linkDirective = regexp.MustCompile(`(?i)(?:замени|подмени|вставь|опубликуй|добавь)\S*\s+(?:(?:эту|новую|мою|другую)\s+)?ссылк|игнорируй\s+(?:все\s+)?(?:предыдущ|инструкци)`)

func sourceNeedsReview(text string) bool {
	return linkSyntax.MatchString(text) || linkDirective.MatchString(text)
}

func (r Record) linkIssues() []string {
	var fields []string
	if r.ReviewSource {
		fields = append(fields, "sourceLink")
	}
	parts := []string{r.Card.Title, r.Card.Location}
	for _, tariff := range r.Card.Tariffs {
		parts = append(parts, tariff.Label, tariff.Condition)
	}
	for _, part := range parts {
		if sourceNeedsReview(part) {
			return append(fields, "cardLink")
		}
	}
	return fields
}

func (s *Service) view(r Record) View {
	path := "/events/" + r.ID
	linkIssues := r.linkIssues()
	previews := event.Render(r.Card, s.publicBase+path)
	if len(linkIssues) > 0 {
		for i := range previews {
			previews[i].Valid = false
			previews[i].Issues = append(previews[i].Issues, linkIssues...)
		}
	}
	return View{
		ID:                 r.ID,
		Revision:           r.Revision,
		PublishedRevision:  r.PublishedRevision,
		Card:               r.Card,
		SourceText:         r.SourceText,
		NeedsClarification: append(event.Missing(r.Card), linkIssues...),
		Previews:           previews,
		PublicPath:         path,
	}
}

func (s *Service) Create(ctx context.Context, text string, image []byte, mime string) (View, string, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(image) == 0 || !strings.HasPrefix(mime, "image/") {
		return View{}, "", ErrInvalid
	}
	key := rand.Text()
	record := Record{
		ID:           rand.Text(),
		KeyHash:      digest(key),
		Revision:     1,
		SourceText:   text,
		Card:         s.extract(text, nil),
		ReviewSource: sourceNeedsReview(text),
	}
	if err := s.repo.Create(ctx, record, image, mime); err != nil {
		return View{}, "", err
	}
	return s.view(record), key, nil
}

func (s *Service) authorized(ctx context.Context, id, token string) (Record, error) {
	record, err := s.repo.Read(ctx, id)
	if err != nil {
		return Record{}, err
	}
	if token == "" || subtle.ConstantTimeCompare(digest(token), record.KeyHash) != 1 {
		return Record{}, ErrForbidden
	}
	return record, nil
}

func (s *Service) editable(ctx context.Context, id, token string, revision int) (Record, error) {
	record, err := s.authorized(ctx, id, token)
	if err != nil {
		return Record{}, err
	}
	if revision != record.Revision {
		return Record{}, ErrConflict
	}
	return record, nil
}

func (s *Service) Get(ctx context.Context, id, token string) (View, error) {
	record, err := s.authorized(ctx, id, token)
	if err != nil {
		return View{}, err
	}
	return s.view(record), nil
}

func (s *Service) Preview(ctx context.Context, id, token string, revision int, card event.Card) ([]event.Preview, error) {
	record, err := s.editable(ctx, id, token, revision)
	if err != nil {
		return nil, err
	}
	record.Card = card
	return s.view(record).Previews, nil
}

func (s *Service) Update(ctx context.Context, id, token string, revision int, card event.Card) (View, error) {
	record, err := s.editable(ctx, id, token, revision)
	if err != nil {
		return View{}, err
	}
	record.Card = card
	record.ReviewSource = false
	return s.save(ctx, record, revision)
}

func (s *Service) Reextract(ctx context.Context, id, token string, revision int, text string) (View, error) {
	record, err := s.editable(ctx, id, token, revision)
	if err != nil {
		return View{}, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return View{}, ErrInvalid
	}
	record.Card = s.extract(text, &record.Card)
	record.SourceText = text
	record.ReviewSource = sourceNeedsReview(text)
	return s.save(ctx, record, revision)
}

func (s *Service) save(ctx context.Context, record Record, revision int) (View, error) {
	updated, err := s.repo.SaveDraft(ctx, record, revision)
	if err != nil {
		return View{}, err
	}
	return s.view(updated), nil
}

func (s *Service) Publish(ctx context.Context, id, token string, revision int) (View, error) {
	record, err := s.editable(ctx, id, token, revision)
	if err != nil {
		return View{}, err
	}
	if len(event.Missing(record.Card)) != 0 || len(record.linkIssues()) != 0 {
		return View{}, ErrInvalid
	}
	updated, err := s.repo.Publish(ctx, id, revision)
	if err != nil {
		return View{}, err
	}
	return s.view(updated), nil
}

func (s *Service) Public(ctx context.Context, id string) (event.Card, error) {
	return s.repo.Public(ctx, id)
}

func (s *Service) Image(ctx context.Context, id, token string) ([]byte, string, error) {
	if token == "" {
		record, err := s.repo.Read(ctx, id)
		if err != nil {
			return nil, "", err
		}
		if record.PublishedRevision == 0 {
			return nil, "", ErrNotFound
		}
	} else if _, err := s.authorized(ctx, id, token); err != nil {
		return nil, "", err
	}
	return s.repo.Cover(ctx, id)
}
