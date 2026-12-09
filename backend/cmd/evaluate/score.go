package main

import (
	"slices"
	"time"

	"sii.local/announcement/internal/domain/event"
)

var fieldNames = []string{"title", "date", "time", "timeZone", "location", "tariffs"}

func compare(card, expected *event.Card, needs []string, elapsed time.Duration, invalid string) observation {
	out := observation{Card: card, Invalid: invalid, MS: float64(elapsed.Microseconds()) / 1000}
	if card == nil {
		return out
	}
	out.Matches = map[string]bool{
		"title": card.Title == expected.Title, "date": card.Date == expected.Date,
		"time": card.Time == expected.Time, "timeZone": card.TimeZone == expected.TimeZone,
		"location": card.Location == expected.Location, "tariffs": slices.Equal(card.Tariffs, expected.Tariffs),
	}
	out.Amounts = sameAmounts(card.Tariffs, expected.Tariffs)
	out.Needs = event.Missing(*card)
	expectedNeeds := slices.Clone(needs)
	slices.Sort(expectedNeeds)
	actualNeeds := slices.Clone(out.Needs)
	slices.Sort(actualNeeds)
	out.NeedsMatch = slices.Equal(actualNeeds, expectedNeeds)
	return out
}

func sameAmounts(got, expected []event.Tariff) bool {
	if len(got) != len(expected) {
		return false
	}
	type price struct {
		currency string
		minor    int64
	}
	count := map[price]int{}
	for _, t := range expected {
		count[price{t.Currency, t.AmountMinor}]++
	}
	for _, t := range got {
		p := price{t.Currency, t.AmountMinor}
		if count[p] == 0 {
			return false
		}
		count[p]--
	}
	return true
}

func (v *totals) add(o observation) {
	v.Cases++
	if v.Fields == nil {
		v.Fields = map[string]int{}
		for _, k := range fieldNames {
			v.Fields[k] = 0
		}
	}
	if o.Card == nil {
		v.InvalidOutputs++
		return
	}
	matches := 0
	for _, k := range fieldNames {
		if o.Matches[k] {
			v.Fields[k]++
			matches++
		}
	}
	v.MatchedFields += matches
	if matches == len(fieldNames) {
		v.ExactCards++
	}
	if o.Amounts {
		v.ExactAmounts++
	}
	if o.NeedsMatch {
		v.ExactNeeds++
	}
}
