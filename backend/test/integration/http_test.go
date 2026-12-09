package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"sii.local/announcement/internal/adapters/inbound/httpapi"
	"sii.local/announcement/internal/adapters/outbound/extractor"
	"sii.local/announcement/internal/adapters/outbound/sqlite"
	"sii.local/announcement/internal/domain/event"
	"sii.local/announcement/internal/usecase/eventflow"
)

type editorResponse struct {
	eventflow.View
	EditToken string `json:"editToken"`
}

func testHTTPHandler(t *testing.T) http.Handler {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "events.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return httpapi.New(eventflow.New(store, extractor.Extract, "http://localhost:5173"))
}

func eventUpload(t *testing.T, text string, image []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("text", text); err != nil {
		t.Fatal(err)
	}
	if image != nil {
		file, err := writer.CreateFormFile("image", "cover.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(image); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/events", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func checkHTTP(t *testing.T, handler http.Handler, req *http.Request, status int) []byte {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s %s returned %d, want %d", req.Method, req.URL.Path, rec.Code, status)
	}
	return rec.Body.Bytes()
}

func apiRequest(t *testing.T, handler http.Handler, method, path, token string, payload any, status int) []byte {
	t.Helper()
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, body)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return checkHTTP(t, handler, req, status)
}

func asJSON[T any](t *testing.T, data []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestUploadRejectsMissingInvalidAndOversizedImages(t *testing.T) {
	api := testHTTPHandler(t)
	cover, err := os.ReadFile("../../../testdata/et-1/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		name   string
		image  []byte
		status int
	}{
		{"missing image", nil, 400},
		{"wrong file content", []byte("not an image"), 422},
		{"incomplete image", cover[:len(cover)/2], 422},
		{"image over limit", bytes.Repeat([]byte{0}, (4<<20)+1), 413},
	} {
		t.Run(sample.name, func(t *testing.T) {
			checkHTTP(t, api, eventUpload(t, "Учебная встреча", sample.image), sample.status)
		})
	}
}

func TestEditorHTTPKeepsPublishedVersionUntilRelease(t *testing.T) {
	api := testHTTPHandler(t)
	image, err := os.ReadFile("../../../testdata/et-1/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../../testdata/et-1/announcements.json")
	if err != nil {
		t.Fatal(err)
	}
	samples := asJSON[struct {
		Cases []struct {
			ID                string     `json:"id"`
			SourceText        string     `json:"sourceText"`
			PreviousPublished event.Card `json:"previousPublished"`
			ExpectedConfirmed event.Card `json:"expectedConfirmed"`
		}
	}](t, data)
	ordinary := ""
	var transferText string
	var before, after event.Card
	for _, sample := range samples.Cases {
		switch sample.ID {
		case "ordinary":
			ordinary = sample.SourceText
		case "reschedule":
			transferText, before, after = sample.SourceText, sample.PreviousPublished, sample.ExpectedConfirmed
		}
	}
	if ordinary == "" || transferText == "" {
		t.Fatal("missing ET-1 fixtures")
	}
	created := asJSON[editorResponse](t, checkHTTP(t, api, eventUpload(t, ordinary, image), 201))
	if created.EditToken == "" || created.ID == "" {
		t.Fatal("missing editor credentials")
	}
	private := "/api/events/" + created.ID
	public := "/api/public/events/" + created.ID
	key := created.EditToken
	apiRequest(t, api, "GET", private, "another-editor", nil, 403)
	apiRequest(t, api, "GET", public+"/image", "", nil, 404)

	for _, invalid := range []string{
		`{"revision":1,"unexpected":true}`,
		`{"revision":1} {"revision":1}`,
	} {
		req := httptest.NewRequest(http.MethodPost, private+"/publish", bytes.NewBufferString(invalid))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key)
		checkHTTP(t, api, req, 400)
	}
	saved := asJSON[editorResponse](t, apiRequest(t, api, "PUT", private+"/draft", key, map[string]any{
		"revision": created.Revision, "card": before,
	}, 200))
	if saved.EditToken != "" {
		t.Fatal("save reissued editToken")
	}
	apiRequest(t, api, "POST", private+"/publish", key, map[string]int{"revision": saved.Revision}, 200)
	draft := asJSON[editorResponse](t, apiRequest(t, api, "POST", private+"/extract", key, map[string]any{
		"revision": saved.Revision, "text": transferText,
	}, 200))
	if !slices.Contains(draft.NeedsClarification, "date") {
		t.Fatal("ambiguous transfer did not require a date")
	}
	apiRequest(t, api, "POST", private+"/publish", key, map[string]int{"revision": draft.Revision}, 422)
	apiRequest(t, api, "PUT", private+"/draft", key, map[string]any{"revision": saved.Revision, "card": after}, 409)
	fixed := asJSON[editorResponse](t, apiRequest(t, api, "PUT", private+"/draft", key, map[string]any{
		"revision": draft.Revision, "card": after,
	}, 200))
	if got := asJSON[event.Card](t, apiRequest(t, api, "GET", public, "", nil, 200)); got.Date != before.Date {
		t.Fatalf("public date before release = %s, want %s", got.Date, before.Date)
	}
	apiRequest(t, api, "POST", private+"/publish", key, map[string]int{"revision": fixed.Revision}, 200)
	if got := asJSON[event.Card](t, apiRequest(t, api, "GET", public, "", nil, 200)); got.Date != after.Date {
		t.Fatalf("public date after release = %s, want %s", got.Date, after.Date)
	}
}

func TestPriceMustBeExplicitEvenWhenFree(t *testing.T) {
	api := testHTTPHandler(t)
	image, err := os.ReadFile("../../../testdata/et-1/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	created := asJSON[editorResponse](t, checkHTTP(t, api, eventUpload(t, "Встреча", image), 201))
	path := "/api/events/" + created.ID
	card := map[string]any{"title": "Встреча", "date": "2026-12-18", "time": "19:00", "timeZone": "UTC", "location": "Онлайн"}
	tariff := map[string]any{"label": "Общий", "currency": "RUB"}
	card["tariffs"] = []any{tariff}
	payload := map[string]any{"revision": created.Revision, "card": card}
	apiRequest(t, api, "PUT", path+"/draft", created.EditToken, payload, 422)
	tariff["amountMinor"] = nil
	apiRequest(t, api, "PUT", path+"/draft", created.EditToken, payload, 422)
	tariff["amountMinor"] = 0
	view := asJSON[editorResponse](t, apiRequest(t, api, "PUT", path+"/draft", created.EditToken, payload, 200))
	apiRequest(t, api, "POST", path+"/publish", created.EditToken, map[string]int{"revision": view.Revision}, 200)
}
