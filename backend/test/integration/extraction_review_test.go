package integration

import (
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

const workshopDetails = "Название: Возвращаемся к хобби\nВремя: 18:30 UTC\nМесто: онлайн\n"

func createWorkshop(t *testing.T, notice string) (http.Handler, editorResponse) {
	t.Helper()
	api := testHTTPHandler(t)
	image, err := os.ReadFile("../../../testdata/et-1/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	body := checkHTTP(t, api, eventUpload(t, workshopDetails+notice, image), http.StatusCreated)
	return api, asJSON[editorResponse](t, body)
}

func TestExtractionReviewBeforePublication(t *testing.T) {
	confirmed := event.Card{
		Title: "Возвращаемся к хобби", Date: "2027-03-04", Time: "18:30", TimeZone: "UTC", Location: "Онлайн",
		Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 95000, Currency: "RUB"}},
	}
	for _, sample := range []struct {
		name, notice, issue string
	}{
		{
			"alternative dates",
			"Для мастерской „Возвращаемся к хобби“ выбираем между 3 и 4 марта 2027 года.\nОбщий тариф — 950 рублей.",
			"date",
		},
		{
			"previous price and unconfirmed current price",
			"Дата: 4 марта 2027 года.\nВ прошлом сезоне участие стоило 800 рублей. Стоимость именно этой встречи ещё согласуем.",
			"tariffs",
		},
	} {
		t.Run(sample.name, func(t *testing.T) {
			api, created := createWorkshop(t, sample.notice)
			private := "/api/events/" + created.ID
			public := "/api/public/events/" + created.ID
			if !slices.Equal(created.NeedsClarification, []string{sample.issue}) {
				t.Errorf("needsClarification = %v, want only %q", created.NeedsClarification, sample.issue)
			}
			corrected := created.Card
			switch sample.issue {
			case "date":
				if corrected.Date != "" {
					t.Errorf("ambiguous date was extracted as %q", corrected.Date)
				}
				corrected.Date = confirmed.Date
			case "tariffs":
				if len(corrected.Tariffs) != 0 {
					t.Errorf("unconfirmed current tariffs = %+v", corrected.Tariffs)
				}
				corrected.Tariffs = confirmed.Tariffs
			}
			if !reflect.DeepEqual(corrected, confirmed) {
				t.Fatalf("unrelated fields changed: got %+v, want %+v", corrected, confirmed)
			}
			apiRequest(t, api, "POST", private+"/publish", created.EditToken, map[string]int{"revision": created.Revision}, 422)
			apiRequest(t, api, "GET", public, "", nil, 404)
			fixed := asJSON[editorResponse](t, apiRequest(t, api, "PUT", private+"/draft", created.EditToken, map[string]any{
				"revision": created.Revision, "card": corrected,
			}, 200))
			if len(fixed.NeedsClarification) != 0 {
				t.Fatalf("confirmed card still needs clarification: %v", fixed.NeedsClarification)
			}
			apiRequest(t, api, "POST", private+"/publish", created.EditToken, map[string]int{"revision": fixed.Revision}, 200)
			published := asJSON[event.Card](t, apiRequest(t, api, "GET", public, "", nil, 200))
			if !reflect.DeepEqual(published, confirmed) {
				t.Errorf("public card = %+v, want %+v", published, confirmed)
			}
		})
	}
}

func TestExtractedPricesInAllFivePreviews(t *testing.T) {
	_, created := createWorkshop(t, "Дата: 8 февраля 2027 года.\n"+
		"При оплате до 4 февраля включительно билет стоит 1 800 рублей, в день встречи — 2 300.")
	if len(created.NeedsClarification) != 0 {
		t.Fatalf("unexpected clarification: %v", created.NeedsClarification)
	}
	if len(created.Card.Tariffs) != 2 || created.Card.Tariffs[0].AmountMinor != 180000 || created.Card.Tariffs[1].AmountMinor != 230000 {
		t.Errorf("tariffs = %+v, want 1800 and 2300 rubles", created.Card.Tariffs)
	}
	var formats []string
	for _, preview := range created.Previews {
		formats = append(formats, preview.ID)
		compactText := strings.Join(strings.Fields(preview.Text), "")
		if !preview.Valid || !strings.Contains(compactText, "1800₽") || !strings.Contains(compactText, "2300₽") {
			t.Errorf("%s: expected both prices in a valid preview, got %q with issues %v", preview.ID, preview.Text, preview.Issues)
		}
	}
	slices.Sort(formats)
	if !slices.Equal(formats, []string{"calendar-demo", "digest-demo", "mail-demo", "tg-demo", "vk-demo"}) {
		t.Errorf("unexpected formats: %v", formats)
	}
}
