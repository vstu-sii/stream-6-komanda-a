package integration

import (
	"os"
	"strings"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

func TestUnsavedPreviewLeavesDraftAndPublicationIntact(t *testing.T) {
	api := testHTTPHandler(t)
	image, err := os.ReadFile("../../../testdata/et-1/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	source := "Название: Мастерская\nДата: 2026-12-18\nВремя: 19:00 МСК\nМесто: онлайн\nУчастие бесплатное."
	created := asJSON[editorResponse](t, checkHTTP(t, api, eventUpload(t, source, image), 201))
	path := "/api/events/" + created.ID
	key := created.EditToken
	apiRequest(t, api, "POST", path+"/publish", key, map[string]int{"revision": created.Revision}, 200)
	edit := created.Card
	edit.Date = "2026-12-21"
	payload := map[string]any{"revision": created.Revision, "card": edit}
	previews := asJSON[[]event.Preview](t, apiRequest(t, api, "POST", path+"/preview", key, payload, 200))
	if len(previews) != 5 {
		t.Fatal(previews)
	}
	for _, preview := range previews {
		if !strings.Contains(preview.Text, "21.12.2026") || !preview.Valid {
			t.Fatalf("unsaved date missing in %s", preview.ID)
		}
	}
	apiRequest(t, api, "POST", path+"/preview", "", payload, 403)
	payload["revision"] = created.Revision + 1
	apiRequest(t, api, "POST", path+"/preview", key, payload, 409)
	view := asJSON[editorResponse](t, apiRequest(t, api, "GET", path, key, nil, 200))
	published := asJSON[event.Card](t, apiRequest(t, api, "GET", "/api/public/events/"+created.ID, "", nil, 200))
	if view.Revision != created.Revision || view.Card.Date != created.Card.Date || published.Date != created.Card.Date {
		t.Fatal("preview modified saved data")
	}
}
