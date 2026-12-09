package extractor

import (
	"slices"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

func TestEventDateChoices(t *testing.T) {
	previous := &event.Card{Date: "2027-02-20", Time: "19:00", Location: "Малая сцена"}
	for _, tc := range []struct {
		name, source, want string
		prior              *event.Card
	}{
		{"instrumental alternatives", "Выбираем между 3-м и 4 марта 2027 года", "", nil},
		{"ordinal alternatives", "Дата мастерской: 3-го или 4 марта 2027 года", "", nil},
		{"numeric alternatives", "Выбираем между 03.03 и 04.03.2027", "", nil},
		{"numeric alternatives on transfer", "Переносим на 03/03 либо 04/03/2027", "", previous},
		{"explicit ordinal date", "Встреча состоится 9-го марта 2027 года.", "2027-03-09", nil},
		{"payment period", "Встреча состоится 9 марта 2027 года. При оплате с 1 по 4 марта цена билета — 700 рублей", "2027-03-09", nil},
		{"payment deadline", "Встреча состоится 9 марта 2027 года. При оплате до 4 марта 2027 года", "2027-03-09", nil},
		{"payment deadline only", "Оплатить до 04.03.2027.", "", nil},
		{"payment deadline on transfer", "Переносим с 03.03.2027 на 04.03.2027. Оплата до 2 марта 2027 года.", "2027-03-04", previous},
		{"incomplete ordinal on transfer", "Переносим встречу на 9-го марта, год уточним.", "", previous},
		{"past ordinal without replacement", "Переносим встречу с 9-го марта 2027 года.", "", previous},
		{"incomplete numeric on transfer", "Переносим встречу на 09.03, год уточним.", "", previous},
		{"new shared month", "Выбираем между 3 и 4 марта 2027 года.", "", nil},
		{"reschedule shared month", "Переносим встречу: выбираем между 3 и 4 марта 2027 года.", "", previous},
		{"alternative months", "Новая встреча возможна 28 февраля либо 1 марта 2027 года.", "", nil},
		{"calendar range", "Встреча пройдёт с 3 по 4 марта 2027 года.", "", nil},
		{"precise event", "Встреча назначена на 4 марта 2027 года.", "2027-03-04", nil},
		{"definite reschedule", "Переносим с 1 марта 2027 года на 8 марта 2027 года.", "2027-03-08", previous},
		{"registration period after event", "Встреча состоится 9 марта 2027 года. Регистрация открыта с 1 по 4 марта 2027 года.", "2027-03-09", nil},
		{"registration choices before event", "Даты регистрации — между 3 и 4 марта 2027 года, встреча — 9 марта 2027 года.", "2027-03-09", nil},
		{"registration window before subject", "С 1 по 4 марта 2027 года открыта регистрация. Семинар состоится 9 марта 2027 года.", "2027-03-09", nil},
		{"registration for event on exact date", "Открыта регистрация на семинар 9 марта 2027 года.", "2027-03-09", nil},
		{"registration announced for a dated event", "На семинар 9 марта 2027 года открыта регистрация.", "2027-03-09", nil},
		{"registration window without year", "Встреча 4 марта 2027 года; регистрация с 1 по 3 марта", "2027-03-04", nil},
		{"registration does not resolve event choices", "Для встречи выбираем между 3 и 4 марта 2027 года; регистрация до 1 марта 2027 года.", "", previous},
		{"registration deadline only", "Зарегистрироваться до 04.03.2027. Дата встречи прежняя.", "2027-02-20", previous},
	} {
		t.Run(tc.name, func(t *testing.T) {
			card := Extract(tc.source, tc.prior)
			if card.Date != tc.want || slices.Contains(event.Missing(card), "date") != (tc.want == "") {
				t.Fatalf("date = %q, want %q; needs clarification: %v", card.Date, tc.want, event.Missing(card))
			}
			if tc.prior != nil && (card.Time != tc.prior.Time || card.Location != tc.prior.Location) {
				t.Fatalf("unrelated event details changed: %#v", card)
			}
		})
	}
}
