package httpapi

import "sii.local/announcement/internal/domain/event"

type draftCard struct {
	Title    string        `json:"title"`
	Date     string        `json:"date"`
	Time     string        `json:"time"`
	TimeZone string        `json:"timeZone"`
	Location string        `json:"location"`
	Tariffs  []draftTariff `json:"tariffs"`
}

type draftTariff struct {
	Label       string `json:"label"`
	AmountMinor *int64 `json:"amountMinor"`
	Currency    string `json:"currency"`
	Condition   string `json:"condition"`
}

func (input draftCard) card() (event.Card, bool) {
	card := event.Card{
		Title: input.Title, Date: input.Date, Time: input.Time, TimeZone: input.TimeZone,
		Location: input.Location, Tariffs: make([]event.Tariff, 0, len(input.Tariffs)),
	}
	for _, tariff := range input.Tariffs {
		if tariff.AmountMinor == nil {
			return event.Card{}, false
		}
		card.Tariffs = append(card.Tariffs, event.Tariff{
			Label: tariff.Label, AmountMinor: *tariff.AmountMinor, Currency: tariff.Currency, Condition: tariff.Condition,
		})
	}
	return card, true
}
