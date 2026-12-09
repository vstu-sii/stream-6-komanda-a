package event

import (
	"strings"
	"time"
	_ "time/tzdata"
)

type Card struct {
	Title    string   `json:"title"`
	Date     string   `json:"date"`
	Time     string   `json:"time"`
	TimeZone string   `json:"timeZone"`
	Location string   `json:"location"`
	Tariffs  []Tariff `json:"tariffs"`
}

type Tariff struct {
	Label       string `json:"label"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency"`
	Condition   string `json:"condition"`
}

func Missing(card Card) []string {
	fields := []string{}
	if strings.TrimSpace(card.Title) == "" {
		fields = append(fields, "title")
	}
	if _, err := time.Parse(time.DateOnly, card.Date); err != nil {
		fields = append(fields, "date")
	}
	clock, err := time.Parse("15:04", card.Time)
	if err != nil || clock.Format("15:04") != card.Time {
		fields = append(fields, "time")
	}
	_, err = time.LoadLocation(card.TimeZone)
	if card.TimeZone == "" || card.TimeZone == "Local" || err != nil {
		fields = append(fields, "timeZone")
	}
	if strings.TrimSpace(card.Location) == "" {
		fields = append(fields, "location")
	}
	if !validTariffs(card.Tariffs) {
		fields = append(fields, "tariffs")
	}
	return fields
}

func validTariffs(tariffs []Tariff) bool {
	if len(tariffs) == 0 {
		return false
	}
	for _, tariff := range tariffs {
		if strings.TrimSpace(tariff.Label) == "" || tariff.AmountMinor < 0 || tariff.Currency != "RUB" {
			return false
		}
	}
	return true
}
