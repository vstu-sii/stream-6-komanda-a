package extractor

import (
	"regexp"
	"strconv"
	"strings"

	"sii.local/announcement/internal/domain/event"
)

const integerPrice = `(?:\d{1,3}(?:[ \x{00a0}\x{202f}]\d{3})+|\d+)`
const moneyNumber = integerPrice + `(?:[.,]\d{1,2})?`
const rubleUnit = `(?:₽|руб(?:лей|ля|ль)?|RUB)`
const priceNoun = `(?:цен[ауы]|стоимость|тариф(?:ы)?)`
const priceScope = `(?:(?:именно\s+)?(?:этой\s+встречи|этого\s+мероприятия)|участия|билета|на\s+(?:эту|новую|текущую)\s+встречу|на\s+(?:этот|новый|текущий)\s+(?:сезон|год))`
const pendingPrice = `(?:(?:пока|ещ[её]|будет)\s+)*(?:согласу|согласовыва|обсужда|уточним|уточня|уточнить|неизвест|позже|объяв|сообщим|не\s+(?:определ|извест|согласова|утвер[дж]|подтверж|уточн))`
const dayOfEvent = `в\s+день\s+(?:встречи|мероприятия|занятия|события|проведения)`
const deadline = `(?:до|по)\s+(?:\d{1,2}\s+(?:` + monthNames + `)(?:\s+\d{4}(?:\s+года)?)?|\d{1,2}[./]\d{1,2}(?:[./]\d{4})?|понедельника|вторника|среды|четверга|пятницы|субботы|воскресенья)(?:\s+включительно)?`
const paymentTiming = `(?:на\s+месте|заранее|` + dayOfEvent + `|` + deadline + `)`
const paymentMoment = `(?:(?:предварительная\s+оплата|по\s+предоплате|предоплата)(?:\s+` + paymentTiming + `)?|при\s+(?:предварительной\s+)?оплате\s+` + paymentTiming + `|` + paymentTiming + `)`
const currentPriceSubject = `(?:теперь|сейчас|стало|в\s+этом\s+(?:сезоне|году)|в\s+этот\s+раз|(?:нов(?:ая|ую|ый)|нынешн(?:яя|юю|ий)|текущ(?:ая|ую|ий))(?:\s+` + priceNoun + `)?)`
const bareAmount = `(` + integerPrice + `(?:,\d{1,2})?)\.?$`

var (
	money              = regexp.MustCompile(`(?i)(` + moneyNumber + `)\s*` + rubleUnit)
	changedPrice       = regexp.MustCompile(`(?i)(` + priceNoun + `(?:\s+участия)?)\s+(?:выросла?|повысили|снизили|снизилась|повысилась|изменил(?:ась|ся|и))\s+с\s+` + moneyNumber + `\s*(?:` + rubleUnit + `)?\s+до\s+(` + moneyNumber + `\s*` + rubleUnit + `)`)
	clauseStop         = regexp.MustCompile(`[;\n!?]|\.\s+|,\s+|[()]`)
	leadingConjunction = regexp.MustCompile(`(?i)^(?:а|и|но)\s+`)
	currentTurn        = regexp.MustCompile(`(?i)\s+(?:а|но)\s+(` + currentPriceSubject + `|` + paymentMoment + `)`)
	pendingCurrent     = regexp.MustCompile(`(?i)^` + currentPriceSubject + `\s*[:—–-]?\s*` + pendingPrice)
	historicalPrice    = regexp.MustCompile(`(?i)(?:^|\s)(?:раньше|ранее|в\s+прошл(?:ом\s+(?:сезоне|году)|ый\s+раз)|прошлый\s+сезон|(?:прежн(?:яя|ий)|стар(?:ая|ый)|прошлогодн(?:яя|ий))\s+` + priceNoun + `|` + priceNoun + `\s+прошлого\s+(?:сезона|года)|стоил[аои]?\s+(?:от\s+)?\d|было\s+\d)`)
	bareTimedPrice     = regexp.MustCompile(`(?i)^(` + paymentMoment + `)\s*[:—–-]\s*` + bareAmount)
	bareAudiencePrice  = regexp.MustCompile(`(?i)^(для\s+[\p{L} -]+?)\s*[:—–-]?\s+` + bareAmount)
	bareCurrentPrice   = regexp.MustCompile(`(?i)^` + currentPriceSubject + `(?:\s+стоит)?\s*[:—–-]?\s*` + bareAmount)
	priceCondition     = regexp.MustCompile(`(?i)^(` + paymentMoment + `)(?:$|[\s:—–-])`)
	nameBefore         = regexp.MustCompile(`(?i)([а-яё-]+)\s+тариф`)
	nameAfter          = regexp.MustCompile(`(?i)тариф\s+[«"]([^»"]+)[»"]`)
	knownLabel         = regexp.MustCompile(`(?i)(?:^|\s)(студенческий|льготный|общий|обычный|базовый|ранний|семейный|детский)(?:\s|$)`)
	audience           = regexp.MustCompile(`(?i)для\s+(.+)`)
	withProof          = regexp.MustCompile(`(?i)при\s+(?:предъявлении|наличии|регистрации|покупке|оплате)\s+.+`)
	conditionEnd       = regexp.MustCompile(`(?i)\s+(?:(?:общий|льготный|студенческий|ранний)\s+тариф|прежн\p{L}*|стоит|цена|стоимость)|[:—–]`)
	freePrice          = regexp.MustCompile(`(?i)(?:участие|вход|встреча|мероприятие|стоимость|тариф)\s*[:—-]?\s*бесплатн|бесплатн(?:ое|ый|ая)\s+(?:участие|вход|встреча|мероприятие)|вход свободный|^\s*бесплатно[.\s]*$`)
	priceUnknown       = regexp.MustCompile(`(?i)` + priceNoun + `(?:\s+` + priceScope + `)*\s*[:—–-]?\s*` + pendingPrice)
	priceUncertain     = regexp.MustCompile(`(?i)(?:от|до|около)\s+\d[\d ,.\x{00a0}\x{202f}]*(?:₽|руб|RUB)|\d\s*(?:EUR|USD|[$€])|не\s+бесплатн`)
	priceRange         = regexp.MustCompile(`(?i)` + moneyNumber + `\s*[-–—]\s*` + moneyNumber + `\s*(?:₽|руб|RUB)`)
	space              = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "", ",", ".")
)

func extractTariffs(text string) ([]event.Tariff, bool) {
	var result []event.Tariff
	previousCurrency := false
	previousHistorical := false
	for _, clause := range clauseStop.Split(currentTurn.ReplaceAllString(text, "; $1"), -1) {
		clause = leadingConjunction.ReplaceAllString(strings.TrimSpace(clause), "")
		if clause == "" {
			continue
		}
		clause = changedPrice.ReplaceAllString(clause, "$1 $2")
		hasCurrency := money.MatchString(clause)
		if historicalPrice.MatchString(clause) {
			previousCurrency = hasCurrency
			previousHistorical = hasCurrency || strings.Contains(strings.ToLower(clause), "бесплатн")
			continue
		}
		if priceUnknown.MatchString(clause) || (previousHistorical && pendingCurrent.MatchString(clause)) {
			return nil, true
		}
		previousHistorical = false
		amountClause := clause
		if condition := priceCondition.FindStringIndex(clause); condition != nil {
			amountClause = clause[condition[1]:]
		}
		if priceUncertain.MatchString(amountClause) || priceRange.MatchString(amountClause) {
			return nil, true
		}
		if previousCurrency && !hasCurrency {
			if inferred := sharedPrice(clause); inferred != "" {
				clause = inferred + " ₽"
			}
		}
		previousCurrency = hasCurrency
		matches := money.FindAllStringSubmatchIndex(clause, 2)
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

func sharedPrice(clause string) string {
	for _, pattern := range []*regexp.Regexp{bareTimedPrice, bareAudiencePrice} {
		if match := pattern.FindStringSubmatch(clause); match != nil {
			return match[1] + " — " + match[2]
		}
	}
	if match := bareCurrentPrice.FindStringSubmatch(clause); match != nil {
		return match[1]
	}
	return ""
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
	for _, side := range []string{prefix, suffix} {
		if match := priceCondition.FindStringSubmatch(strings.TrimSpace(side)); match != nil {
			return label, upperFirst(match[1])
		}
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
