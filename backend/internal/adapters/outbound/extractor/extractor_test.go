package extractor

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

func TestET1Fixtures(t *testing.T) {
	var data struct {
		Cases []struct {
			ID                string
			SourceText        string
			ExpectedConfirmed event.Card
			PreviousPublished *event.Card
			ClarificationText string
		}
	}
	raw, err := os.ReadFile("../../../../../testdata/et-1/announcements.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	for _, c := range data.Cases {
		t.Run(c.ID, func(t *testing.T) {
			got := Extract(c.SourceText, c.PreviousPublished)
			if c.ClarificationText != "" {
				if got.Date != "" {
					t.Fatalf("unresolved date became %q", got.Date)
				}
				if got.Time != c.PreviousPublished.Time || got.Location != c.PreviousPublished.Location {
					t.Fatal(got)
				}
				got = Extract(c.ClarificationText, &got)
			}
			if !reflect.DeepEqual(got, c.ExpectedConfirmed) {
				t.Fatalf("got %#v, want %#v", got, c.ExpectedConfirmed)
			}
		})
	}
}

func TestStructuredInputAndUnknowns(t *testing.T) {
	raw := "Название: Дискуссия\nДата: 2027-01-04\nВремя: 09:15 МСК\nМесто: онлайн\nУчастие бесплатное."
	card := Extract(raw, nil)
	if len(event.Missing(card)) != 0 || card.Date != "2027-01-04" || card.TimeZone != "Europe/Moscow" ||
		card.Title != "Дискуссия" || card.Location != "Онлайн" || len(card.Tariffs) != 1 || card.Tariffs[0].AmountMinor != 0 {
		t.Fatal(card)
	}
	unknown := Extract("Приходите в субботу. Стоимость уточняется.", nil)
	if unknown.Date != "" || unknown.TimeZone != "" || len(unknown.Tariffs) != 0 {
		t.Fatal(unknown)
	}
	ambiguous := Extract("Встреча «Чтения» 04.01.2027 или 05.01.2027 в 12:00 или 13:15", nil)
	if ambiguous.Date != "" || ambiguous.Time != "" {
		t.Fatal(ambiguous)
	}
	invalid := Extract("Встреча «Чтения» 31 февраля 2027, в 28:64", nil)
	if invalid.Date != "" || invalid.Time != "" {
		t.Fatal(invalid)
	}
}

func TestRescheduleReadsTargetAndKeepsUnchangedValues(t *testing.T) {
	old := event.Card{Date: "2026-12-12", Time: "18:00", Location: "Онлайн"}
	got := Extract("Переносим с 12.12.2026 на 19.12.2026", &old)
	if got.Date != "2026-12-19" || got.Time != old.Time || got.Location != old.Location {
		t.Fatal(got)
	}
	got = Extract("Переносим с 12.12.2026 на следующую неделю", &old)
	if got.Date != "" {
		t.Fatal(got)
	}
}

func TestTimeOnlyCorrectionKeepsDate(t *testing.T) {
	old := event.Card{Date: "2026-12-12", Time: "18:00"}
	got := Extract("Переносим с 18:00 на 19:30", &old)
	if got.Date != old.Date || got.Time != "19:30" {
		t.Fatal(got)
	}
}

func TestDateClarificationOnPreviouslyPublishedCard(t *testing.T) {
	old := event.Card{Date: "2026-12-12", Time: "18:00", Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 120000, Currency: "RUB"}}}
	for _, tt := range []struct{ text, wantDate string }{
		{"Новая дата уточняется, время и стоимость прежние", ""},
		{"Прежняя дата 12.12.2026. Новую дату сообщим позже.", ""},
		{"День пока неизвестен. Остальное без изменений.", ""},
		{"Дата: прежняя, время и стоимость прежние.", old.Date},
		{"После переноса дата уточнена: 19.12.2026.", "2026-12-19"},
	} {
		t.Run(tt.text, func(t *testing.T) {
			got := Extract(tt.text, &old)
			if got.Date != tt.wantDate || got.Time != old.Time || !reflect.DeepEqual(got.Tariffs, old.Tariffs) {
				t.Fatalf("получена карточка %#v, ожидалась дата %q с прежними временем и тарифом", got, tt.wantDate)
			}
		})
	}
}

func TestUncertainPriceDoesNotBecomeAnExactTariff(t *testing.T) {
	old := event.Card{Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 100000, Currency: "RUB"}}}
	for _, raw := range []string{"Цена от 3000 ₽", "Цена от 1200 до 1800 рублей", "Новая цена: 50 EUR", "Участие не бесплатно"} {
		if got := Extract(raw, &old); len(got.Tariffs) != 0 {
			t.Errorf("%s: %#v", raw, got.Tariffs)
		}
	}
}

func TestShorthandDiscountAndDecimalPrice(t *testing.T) {
	got := Extract("Стоимость 2500,50₽ (для своих 2000)", nil)
	if len(got.Tariffs) != 2 || got.Tariffs[0].AmountMinor != 250050 || got.Tariffs[1].AmountMinor != 200000 || got.Tariffs[1].Condition != "Для своих" {
		t.Fatal(got)
	}
}

func TestUnresolvedPlaceClearsPreviouslyPublishedLocation(t *testing.T) {
	old := event.Card{Location: "Учебная студия"}
	for _, text := range []string{"Место: уточняется.", "Адрес пока неизвестен."} {
		if got := Extract(text, &old); got.Location != "" {
			t.Errorf("%s: %q", text, got.Location)
		}
	}
	if got := Extract("Место: прежнее.", &old); got.Location != old.Location {
		t.Fatal(got)
	}
}

func TestIncidentalFreebieIsNotAnAdmissionPrice(t *testing.T) {
	card := Extract("Общий тариф — 2500 ₽. Участникам бесплатно выдаём методичку.", nil)
	if len(card.Tariffs) != 1 || card.Tariffs[0].AmountMinor != 250000 {
		t.Fatal(card.Tariffs)
	}
	for _, text := range []string{"Вход свободный.", "Участие бесплатное.", "Стоимость: бесплатно."} {
		free := Extract(text, nil)
		if len(free.Tariffs) != 1 || free.Tariffs[0].AmountMinor != 0 {
			t.Errorf("%s: %#v", text, free.Tariffs)
		}
	}
}

func TestPriceRangeRequiresClarification(t *testing.T) {
	for _, raw := range []string{"Цена — 1500–2000 ₽", "Цена 1 500 - 2 000 рублей", "Тариф: 900—1 100 руб."} {
		if got := Extract(raw, nil); len(got.Tariffs) != 0 {
			t.Errorf("%s: %#v", raw, got.Tariffs)
		}
	}
}

func TestUnresolvedTariffsEncodeAsEmptyJSONArray(t *testing.T) {
	card := Extract("Стоимость уточняется.", nil)
	body, err := json.Marshal(card)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Tariffs json.RawMessage `json:"tariffs"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		t.Fatal(err)
	}
	if string(wire.Tariffs) != "[]" {
		t.Fatalf("tariffs = %s, want []", wire.Tariffs)
	}
}
