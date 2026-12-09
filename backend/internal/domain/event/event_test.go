package event

import (
	"slices"
	"strings"
	"testing"
)

func sampleCard() Card {
	return Card{Title: "Встреча", Date: "2026-12-18", Time: "19:00", TimeZone: "Europe/Volgograd",
		Location: "Зал Ландыш", Tariffs: []Tariff{
			{Label: "Общий", AmountMinor: 250000, Currency: "RUB", Condition: "Для всех"},
			{Label: "Льготный", AmountMinor: 200050, Currency: "RUB", Condition: "По билету"},
		}}
}

func TestMissingRejectsInvalidOrUnpricedCards(t *testing.T) {
	card := sampleCard()
	if got := Missing(card); len(got) > 0 {
		t.Fatal(got)
	}
	card.Date, card.Time, card.TimeZone = "2026-02-29", "25:00", "Unknown/Zone"
	card.Tariffs[0].AmountMinor = -1
	if got := Missing(card); !slices.Equal(got, []string{"date", "time", "timeZone", "tariffs"}) {
		t.Fatal(got)
	}
	card.Tariffs = nil
	if !slices.Contains(Missing(card), "tariffs") {
		t.Fatal("missing tariff accepted")
	}
}

func TestRenderPreservesFactsAndSeparatesExternalLinkFields(t *testing.T) {
	card := sampleCard()
	link := "/events/42"
	previews := Render(card, link)
	if len(previews) != 5 {
		t.Fatal(previews)
	}
	for i, id := range []string{"tg-demo", "vk-demo", "mail-demo", "digest-demo", "calendar-demo"} {
		p := previews[i]
		if !p.Valid || p.ID != id || p.ImageMode == "" {
			t.Fatal(p)
		}
		rendered := p.Title + p.Text
		for _, fact := range []string{"Встреча", "18.12.2026", "19:00", "Зал Ландыш", "2500", "2000,50", "По билету"} {
			if !strings.Contains(rendered, fact) {
				t.Fatalf("%s: %q missing in %q", id, fact, rendered)
			}
		}
		if i < 2 && !strings.HasSuffix(p.Text, "\n"+link) {
			t.Fatal(p)
		}
		if i >= 2 && (p.Link != link || strings.Contains(p.Text, link)) {
			t.Fatal(p)
		}
	}
}

func TestLimitsUseCodePointsAndKeepLongFacts(t *testing.T) {
	card := sampleCard()
	card.Title = strings.Repeat("Я", 90)
	if !Render(card, "/events/1")[2].Valid {
		t.Fatal("90 Cyrillic characters must fit the mail subject")
	}
	card.Title += "Я"
	p := Render(card, "/events/1")[2]
	if p.Valid || len(p.Issues) == 0 || p.Title != card.Title {
		t.Fatal(p)
	}
	card.Location = strings.Repeat("🌿", 250)
	digest := Render(card, "/events/1")[3]
	if digest.Valid || !strings.Contains(digest.Text, card.Location) {
		t.Fatal(digest)
	}
}
