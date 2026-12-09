package event

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Preview struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Text      string   `json:"text"`
	Title     string   `json:"title,omitempty"`
	Link      string   `json:"link,omitempty"`
	ImageMode string   `json:"imageMode"`
	Valid     bool     `json:"valid"`
	Issues    []string `json:"issues"`
}

type profile struct {
	id, label, imageMode  string
	titleLimit, textLimit int
}

var profiles = []profile{
	{"tg-demo", "Telegram · учебный", "attachment", 0, 700},
	{"vk-demo", "ВКонтакте · учебный", "attachment", 0, 900},
	{"mail-demo", "Письмо · учебное", "before-text", 90, 1200},
	{"digest-demo", "Дайджест · учебный", "none", 0, 240},
	{"calendar-demo", "Календарь · учебный", "thumbnail", 100, 400},
}

func Render(card Card, pageURL string) []Preview {
	date := card.Date
	if parsed, err := time.Parse(time.DateOnly, date); err == nil {
		date = parsed.Format("02.01.2006")
	}
	when := strings.TrimSpace(strings.Join([]string{date, card.Time, card.TimeZone}, " "))
	facts := []string{when, card.Location}
	for _, tariff := range card.Tariffs {
		amount := strconv.FormatInt(tariff.AmountMinor/100, 10)
		if cents := tariff.AmountMinor % 100; cents != 0 {
			amount += fmt.Sprintf(",%02d", cents)
		}
		line := tariff.Label + " — " + amount + " ₽"
		if strings.TrimSpace(tariff.Condition) != "" {
			line += " (" + tariff.Condition + ")"
		}
		facts = append(facts, line)
	}
	body := strings.Join(facts, "\n")
	required := Missing(card)
	items := make([]Preview, 0, len(profiles))
	for _, format := range profiles {
		p := Preview{ID: format.id, Label: format.label, ImageMode: format.imageMode, Issues: append([]string{}, required...)}
		switch format.id {
		case "tg-demo":
			p.Text = card.Title + "\n" + body + "\n" + pageURL
		case "vk-demo":
			p.Text = card.Title + "\n\nКогда и где\n" + strings.Join(facts[:2], "\n") + "\n\nУсловия участия\n" + strings.Join(facts[2:], "\n") + "\n" + pageURL
		case "mail-demo":
			p.Title, p.Text, p.Link = card.Title, "Приглашаем на встречу «"+card.Title+"».\n\n"+body, pageURL
		case "digest-demo":
			p.Text, p.Link = card.Title+" · "+strings.Join(facts, " · "), pageURL
		case "calendar-demo":
			p.Title, p.Text, p.Link = card.Title, body, pageURL
		}
		p.Text, p.Title = normalizeLines(p.Text), normalizeLines(p.Title)
		if utf8.RuneCountInString(p.Title) > format.titleLimit || utf8.RuneCountInString(p.Text) > format.textLimit {
			p.Issues = append(p.Issues, "length")
		}
		p.Valid = len(p.Issues) == 0
		items = append(items, p)
	}
	return items
}

func normalizeLines(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}
