package extractor

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const monthNames = "января|февраля|марта|апреля|мая|июня|июля|августа|сентября|октября|ноября|декабря"
const dateSubject = `(?i)(?:дат[ау]|день)\s*[:—-]?\s*`

var (
	months        = strings.Split(monthNames, "|")
	dateWords     = regexp.MustCompile(`(?i)\b(\d{1,2})\s+(` + monthNames + `)\s+(\d{4})\b`)
	datesISO      = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
	datesDMY      = regexp.MustCompile(`\b(\d{1,2})[./](\d{1,2})[./](\d{4})\b`)
	dateRange     = regexp.MustCompile(`(?i)\b\d{1,2}\s*(?:или|либо|[–—-])\s*\d{1,2}\s+(?:` + monthNames + `)`)
	relativeDate  = regexp.MustCompile(`(?i)(?:завтра|сегодня|послезавтра|выходн|суббот|воскресен|понедельник|вторник|среду|четверг|пятниц|следующ\p{L}* недел|дат[ау]\s*[:—-]|\b\d{1,2}\s+(?:` + monthNames + `))`)
	pendingDate   = regexp.MustCompile(dateSubject + pendingValue)
	unchangedDate = regexp.MustCompile(dateSubject + sameValue)
	dateFromTo    = regexp.MustCompile(`(?i)(?:^|\s)с\s+\d[\d\s\p{L}./-]{0,55}?\s+на\s+`)
	transferFrom  = regexp.MustCompile(`(?i)перено\p{L}*[^\n]*?\sс\s+(?:\d{4}-|\d{1,2}(?:[./]|\s+(?:` + monthNames + `)))`)
	clockFromTo   = regexp.MustCompile(`(?i)(?:^|\s)с\s+\d{1,2}:\d{2}\s+на\s+`)
	clockPattern  = regexp.MustCompile(`\b\d{1,2}:\d{2}\b`)
	unknownTime   = regexp.MustCompile(`(?i)(?:время|начало)\s*(?:[:—-]|уточн|неизвест)`)
)

func extractDate(text string) (string, bool) {
	if pendingDate.MatchString(text) {
		return "", true
	}
	if index := dateFromTo.FindStringIndex(text); index != nil {
		text = text[index[1]:]
	} else if transferFrom.MatchString(text) {
		return "", true
	}
	if dateRange.MatchString(text) {
		return "", true
	}
	dates := datesISO.FindAllString(text, -1)
	for _, match := range datesDMY.FindAllStringSubmatch(text, -1) {
		day, _ := strconv.Atoi(match[1])
		month, _ := strconv.Atoi(match[2])
		dates = append(dates, fmt.Sprintf("%s-%02d-%02d", match[3], month, day))
	}
	for _, match := range dateWords.FindAllStringSubmatch(text, -1) {
		for i, name := range months {
			if strings.EqualFold(match[2], name) {
				day, _ := strconv.Atoi(match[1])
				dates = append(dates, fmt.Sprintf("%s-%02d-%02d", match[3], i+1, day))
				break
			}
		}
	}
	result, specified := unique(dates)
	if !specified {
		return "", relativeDate.MatchString(text) && !unchangedDate.MatchString(text)
	}
	if _, err := time.Parse(time.DateOnly, result); err != nil {
		result = ""
	}
	return result, true
}

func extractTime(text string) (string, bool) {
	if bounds := clockFromTo.FindStringIndex(text); bounds != nil {
		text = text[bounds[1]:]
	}
	matches := clockPattern.FindAllString(text, -1)
	clocks := make([]string, 0, len(matches))
	for _, match := range matches {
		parsed, err := time.Parse("15:04", match)
		if err != nil {
			return "", true
		}
		clocks = append(clocks, parsed.Format("15:04"))
	}
	value, specified := unique(clocks)
	return value, specified || unknownTime.MatchString(text)
}
