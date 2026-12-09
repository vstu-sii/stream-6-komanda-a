package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"

	"sii.local/announcement/internal/domain/event"
	"sii.local/announcement/internal/usecase/eventflow"
)

type api struct {
	service *eventflow.Service
}

func New(service *eventflow.Service) http.Handler {
	a := api{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/events", a.create)
	mux.HandleFunc("GET /api/events/{id}", a.get)
	mux.HandleFunc("PUT /api/events/{id}/draft", a.update)
	mux.HandleFunc("POST /api/events/{id}/preview", a.preview)
	mux.HandleFunc("POST /api/events/{id}/extract", a.extract)
	mux.HandleFunc("POST /api/events/{id}/publish", a.publish)
	mux.HandleFunc("GET /api/events/{id}/image", a.privateImage)
	mux.HandleFunc("GET /api/public/events/{id}", a.public)
	mux.HandleFunc("GET /api/public/events/{id}/image", a.publicImage)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

func (a api) get(w http.ResponseWriter, r *http.Request) {
	view, err := a.service.Get(r.Context(), r.PathValue("id"), bearer(r))
	respond(w, view, err)
}

func readCard(w http.ResponseWriter, r *http.Request) (event.Card, int, bool) {
	var input struct {
		Revision int        `json:"revision"`
		Card     *draftCard `json:"card"`
	}
	if !readJSON(w, r, &input) {
		return event.Card{}, 0, false
	}
	if input.Revision < 1 || input.Card == nil {
		writeError(w, 400, "Нужны ревизия и карточка мероприятия")
		return event.Card{}, 0, false
	}
	card, ok := input.Card.card()
	if !ok {
		writeError(w, 422, "Укажите сумму для каждого тарифа. Для бесплатного участия укажите 0")
	}
	return card, input.Revision, ok
}

func (a api) update(w http.ResponseWriter, r *http.Request) {
	card, revision, ok := readCard(w, r)
	if !ok {
		return
	}
	view, err := a.service.Update(r.Context(), r.PathValue("id"), bearer(r), revision, card)
	respond(w, view, err)
}

func (a api) preview(w http.ResponseWriter, r *http.Request) {
	card, revision, ok := readCard(w, r)
	if !ok {
		return
	}
	previews, err := a.service.Preview(r.Context(), r.PathValue("id"), bearer(r), revision, card)
	respond(w, previews, err)
}

func (a api) extract(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Revision int    `json:"revision"`
		Text     string `json:"text"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.Revision < 1 || !validText(input.Text) {
		writeError(w, 400, "Нужны ревизия и исходный текст объёмом до 32 КиБ")
		return
	}
	view, err := a.service.Reextract(r.Context(), r.PathValue("id"), bearer(r), input.Revision, input.Text)
	respond(w, view, err)
}

func (a api) publish(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Revision int `json:"revision"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.Revision < 1 {
		writeError(w, 400, "Укажите ревизию карточки")
		return
	}
	view, err := a.service.Publish(r.Context(), r.PathValue("id"), bearer(r), input.Revision)
	respond(w, view, err)
}

func (a api) public(w http.ResponseWriter, r *http.Request) {
	card, err := a.service.Public(r.Context(), r.PathValue("id"))
	respond(w, card, err)
}

func (a api) privateImage(w http.ResponseWriter, r *http.Request) {
	token := bearer(r)
	if token == "" {
		fail(w, eventflow.ErrForbidden)
		return
	}
	a.image(w, r, token)
}

func (a api) publicImage(w http.ResponseWriter, r *http.Request) {
	a.image(w, r, "")
}

func (a api) image(w http.ResponseWriter, r *http.Request, token string) {
	data, contentType, err := a.service.Image(r.Context(), r.PathValue("id"), token)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(data)
}

func bearer(r *http.Request) string {
	kind, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(kind, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func readJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Ожидается application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		bodyError(w, err)
		return false
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		bodyError(w, err)
		return false
	}
	return true
}

func bodyError(w http.ResponseWriter, err error) {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		writeError(w, 413, "Размер запроса превышает лимит")
		return
	}
	writeError(w, 400, "Некорректное тело запроса")
}

func respond(w http.ResponseWriter, value any, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, 200, value)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, eventflow.ErrNotFound):
		writeError(w, 404, "Мероприятие не найдено")
	case errors.Is(err, eventflow.ErrForbidden):
		writeError(w, 403, "Нужен ключ редактора этого мероприятия")
	case errors.Is(err, eventflow.ErrConflict):
		writeError(w, 409, "Версия изменилась. Загрузите актуальную карточку")
	case errors.Is(err, eventflow.ErrInvalid):
		writeError(w, 422, "Проверьте поля и подтвердите исправления перед выпуском")
	default:
		log.Printf("event service: %v", err)
		writeError(w, 500, "Не удалось обработать мероприятие")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
