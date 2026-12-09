package extractor

import (
	"regexp"
	"strconv"
	"strings"

	"sii.local/announcement/internal/domain/event"
)

const moneyNumber = `(?:\d{1,3}(?:[ \x{00a0}\x{202f}]\d{3})+|\d+)(?:[.,]\d{1,2})?`

var (
	money          = regexp.MustCompile(`(?i)(` + moneyNumber + `)\s*(?:₽|руб(?:лей|ля|ль)?|RUB)`)
	bareSecond     = regexp.MustCompile(`(?i)\(\s*(для\s+[а-яё -]+?)\s+(` + moneyNumber + `)\s*\)`)
	clauseStop     = regexp.MustCompile(`[;\n!?]|\.\s+|,\s+|[()]`)
	nameBefore     = regexp.MustCompile(`(?i)([а-яё-]+)\s+тариф`)
	nameAfter      = regexp.MustCompile(`(?i)тариф\s+[«"]([^»"]+)[»"]`)
	knownLabel     = regexp.MustCompile(`(?i)(?:^|\s)(студенческий|льготный|общий|обычный|базовый|ранний|семейный|детский)(?:\s|$)`)
	audience       = regexp.MustCompile(`(?i)для\s+(.+)`)
	withProof      = regexp.MustCompile(`(?i)при\s+(?:предъявлении|наличии|регистрации|покупке|оплате)\s+.+`)
	conditionEnd   = regexp.MustCompile(`(?i)\s+(?:(?:общий|льготный|студенческий|ранний)\s+тариф|прежн\p{L}*|стоит|цена|стоимость)|[:—–]`)
	freePrice      = regexp.MustCompile(`(?i)(?:участие|вход|встреча|мероприятие|стоимость|тариф)\s*[:—-]?\s*бесплатн|бесплатн(?:ое|ый|ая)\s+(?:участие|вход|встреча|мероприятие)|вход свободный|^\s*бесплатно[.\s]*$`)
	priceUnknown   = regexp.MustCompile(`(?i)(?:цен[ау]|стоимость|тариф)\s*[:—-]?\s*(?:уточн|неизвест|позже|объяв)`)
	priceUncertain = regexp.MustCompile(`(?i)(?:от|до|около)\s+\d[\d ,.\x{00a0}\x{202f}]*(?:₽|руб|RUB)|\d\s*(?:EUR|USD|[$€])|не\s+бесплатн`)
	priceRange     = regexp.MustCompile(`(?i)` + moneyNumber + `\s*[-–—]\s*` + moneyNumber + `\s*(?:₽|руб|RUB)`)
	space          = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "", ",", ".")
)

func extractTariffs(text string) ([]event.Tariff, bool) {
	if priceUnknown.MatchString(text) || priceUncertain.MatchString(text) || priceRange.MatchString(text) {
		return nil, true
	}
	if money.MatchString(text) {
		text = bareSecond.ReplaceAllString(text, "; ${1} — ${2} ₽;")
	}
	var result []event.Tariff
	for _, clause := range clauseStop.Split(text, -1) {
		matches := money.FindAllStringSubmatchIndex(clause, -1)
		if len(matches) > 1 {
			return nil, true
		}
		if len(matches) == 1 {
			m := matches[0]
			if m[0] > 0 && strings.ContainsAny(clause[m[0]-1:m[0]], "-0123456789.,") {
				return nil, true
			}
			minor, ok := minorUnits(clause[m[2]:m[3]])
			if !ok {
				return nil, true
			}
			label, condition := tariffTerms(clause[:m[0]], clause[m[1]:])
			result = append(result, event.Tariff{Label: label, AmountMinor: minor, Currency: "RUB", Condition: condition})
		} else if freePrice.MatchString(clause) {
			label, condition := tariffTerms(clause, "")
			result = append(result, event.Tariff{Label: label, Currency: "RUB", Condition: condition})
		}
	}
	return result, len(result) > 0
}

func minorUnits(raw string) (int64, bool) {
	integer, fraction, _ := strings.Cut(space.Replace(raw), ".")
	minor, err := strconv.ParseInt(integer+(fraction + "00")[:2], 10, 64)
	return minor, err == nil
}

func tariffTerms(prefix, suffix string) (label, condition string) {
	label = "Общий"
	switch {
	case nameAfter.MatchString(prefix):
		label = upperFirst(nameAfter.FindStringSubmatch(prefix)[1])
	case knownLabel.MatchString(prefix):
		label = upperFirst(knownLabel.FindStringSubmatch(prefix)[1])
	case nameBefore.MatchString(prefix):
		label = upperFirst(nameBefore.FindStringSubmatch(prefix)[1])
	}
	terms := prefix + " " + suffix
	if proof := withProof.FindString(terms); proof != "" {
		return label, upperFirst(strings.Trim(proof, " \t."))
	}
	if found := audience.FindString(terms); found != "" {
		found = conditionEnd.Split(found, 2)[0]
		condition = upperFirst(strings.Trim(found, " \t.,-"))
		if strings.EqualFold(condition, "Для всех") {
			condition = "Для всех участников"
		}
	}
	return label, condition
}
