package extractor

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"sii.local/announcement/internal/domain/event"
)

const pendingValue = `(?:(?:пока|ещ[её]|будет)\s+)*(?:уточняется|уточним|уточняем|уточнить|неизвест|не\s+(?:определ|извест|согласован|уточн)|сообщим|объявим|согласуем)`
const sameValue = `(?:оста[её]тся\s+)?(?:прежн|без\s+изменений|не\s+меняется|та\s+же|тот\s+же|то\s+же)`
const placeName = `(?:место(?: проведения)?|адрес|площадка)`

var (
	titleField          = regexp.MustCompile(`(?im)^\s*(?:название|тема)\s*[:—-]\s*([^\n]+)`)
	eventTitle          = regexp.MustCompile(`(?i)(?:^|встреч[ауы]|мастерская|групп[ауы]|лекци[яию]|вебинар|курс|занятие|семинар|дискуссия|практикум)\s*[«"]([^»"\n]+)[»"]`)
	placeField          = regexp.MustCompile(`(?im)(?:^|[\s.;])` + placeName + `\s*[:—-]\s*([^\n;]+)`)
	pendingPlace        = regexp.MustCompile(`(?i)` + placeName + `\s*[:—-]?\s*` + pendingValue)
	unchangedPlace      = regexp.MustCompile(`(?i)^` + sameValue)
	meetAt              = regexp.MustCompile(`(?i)встречаемся\s+(?:в|на)\s+([^\n;]+)`)
	online              = regexp.MustCompile(`(?i)(?:^|[\s:,(—-])онлайн(?:$|[\s.,;)—-])`)
	sentenceStop        = regexp.MustCompile(`[.!?](?:\s|$)`)
	addressAbbreviation = regexp.MustCompile(`(?i)(?:^|\s)(?:ул|г|пр|пер|наб|ш|д|к|корп|им|пл|оф|ауд)$`)
	zoneName            = regexp.MustCompile(`\b(?:Europe|Asia|America|Australia|Pacific|Atlantic|Africa|Indian|Antarctica)/[A-Za-z_]+(?:/[A-Za-z_]+)?\b`)
	utcClock            = regexp.MustCompile(`(?i)(?:^|[\s(])UTC(?:[\s),.]|$)`)
)

func Extract(text string, previous *event.Card) event.Card {
	card := event.Card{Tariffs: []event.Tariff{}}
	if previous != nil {
		card = *previous
		card.Tariffs = append([]event.Tariff{}, previous.Tariffs...)
	}
	if title := titleField.FindStringSubmatch(text); title != nil {
		card.Title = strings.Trim(strings.TrimSpace(title[1]), "«»\"")
	} else if title := eventTitle.FindStringSubmatch(text); title != nil {
		card.Title = strings.TrimSpace(title[1])
	}
	if date, specified := extractDate(text); specified {
		card.Date = date
	}
	if clock, specified := extractTime(text); specified {
		card.Time = clock
	}
	if zone, specified := extractZone(text); specified {
		card.TimeZone = zone
	}
	switch {
	case pendingPlace.MatchString(text):
		card.Location = ""
	case placeField.MatchString(text):
		place := firstSentence(placeField.FindStringSubmatch(text)[1])
		if !unchangedPlace.MatchString(place) {
			card.Location = upperFirst(place)
		}
	case meetAt.MatchString(text):
		place := firstSentence(meetAt.FindStringSubmatch(text)[1])
		if strings.HasPrefix(strings.ToLower(place), "учебной студии") {
			place = "Учебная студия" + place[len("учебной студии"):]
		}
		card.Location = upperFirst(place)
	case online.MatchString(text):
		card.Location = "Онлайн"
	}
	if tariffs, specified := extractTariffs(text); specified {
		card.Tariffs = append(card.Tariffs[:0], tariffs...)
	}
	return card
}

func firstSentence(text string) string {
	for _, stop := range sentenceStop.FindAllStringIndex(text, -1) {
		if !addressAbbreviation.MatchString(text[:stop[0]]) {
			return strings.TrimSpace(text[:stop[0]])
		}
	}
	return strings.TrimSpace(text)
}

func upperFirst(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	first, n := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(first)) + text[n:]
}

func extractZone(text string) (string, bool) {
	low := strings.ToLower(text)
	zones := zoneName.FindAllString(text, -1)
	if strings.Contains(low, "волгоградскому времени") || strings.Contains(low, "время волгоградское") {
		zones = append(zones, "Europe/Volgograd")
	}
	if strings.Contains(low, "московскому времени") || strings.Contains(low, "мск") {
		zones = append(zones, "Europe/Moscow")
	}
	if utcClock.MatchString(text) {
		zones = append(zones, "UTC")
	}
	return unique(zones)
}

func unique(values []string) (string, bool) {
	if len(values) == 0 {
		return "", false
	}
	for _, value := range values[1:] {
		if value != values[0] {
			return "", true
		}
	}
	return values[0], true
}
