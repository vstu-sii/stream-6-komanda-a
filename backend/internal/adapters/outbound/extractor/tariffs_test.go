package extractor

import (
	"slices"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

func TestHistoricalTariffIsNotTheCurrentPrice(t *testing.T) {
	previous := &event.Card{Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 75000, Currency: "RUB"}}}
	for _, text := range []string{
		"В прошлом сезоне вход стоил 800 ₽. Текущую стоимость пока согласуем.",
		"В прошлом году участие было бесплатным, цену на этот сезон ещё не согласовали.",
		"В прошлом сезоне билет стоил 800 ₽, а новую цену ещё обсуждаем.",
		"Стоимость прошлого сезона — 800 ₽. Новую стоимость сообщим позже.",
	} {
		card := Extract(text, previous)
		if len(card.Tariffs) != 0 || !slices.Contains(event.Missing(card), "tariffs") {
			t.Errorf("%s: ожидался запрос цены, получено %#v", text, card.Tariffs)
		}
	}
	for _, text := range []string{
		"Прежняя цена — 800 ₽, новая цена — 950 ₽.",
		"Раньше билет стоил 800 ₽, а теперь — 950 ₽.",
		"Сейчас вход стоит 950 ₽ (в прошлом сезоне платили 800 ₽).",
		"В прошлом году вход стоил от 800 ₽. В этом сезоне вход стоит 950 ₽.",
		"Было 800 ₽, стало 950.",
	} {
		got := Extract(text, previous).Tariffs
		if len(got) != 1 || got[0].AmountMinor != 95000 {
			t.Errorf("%s: ожидалась только действующая цена 950 рублей, получено %#v", text, got)
		}
	}
}

func TestConditionalTariffsMayShareCurrency(t *testing.T) {
	for _, tt := range []struct{ text, first, second string }{
		{"Предварительная оплата до 4 февраля включительно — 1 800 рублей, в день встречи — 2 300.", "Предварительная оплата до 4 февраля включительно", "В день встречи"},
		{"По предоплате до понедельника: 1 800 ₽; при оплате на месте: 2 300.", "По предоплате до понедельника", "При оплате на месте"},
		{"До 4 февраля включительно — 1800 ₽, в день мероприятия — 2300.", "До 4 февраля включительно", "В день мероприятия"},
	} {
		got := Extract(tt.text, nil).Tariffs
		if len(got) != 2 || got[0].AmountMinor != 180000 || got[1].AmountMinor != 230000 ||
			got[0].Currency != "RUB" || got[1].Currency != "RUB" ||
			got[0].Condition != tt.first || got[1].Condition != tt.second {
			t.Errorf("%s: ожидались две условные цены, получено %#v", tt.text, got)
		}
	}
}

func TestBareNumberNeedsAnAdjacentTariffAndAPriceCondition(t *testing.T) {
	for _, text := range []string{
		"Участие — 1 800 рублей, в день встречи — 19:30.",
		"Участие — 1 800 рублей, в день встречи — 04.02.",
		"Участие — 1 800 рублей, в день встречи — 10 участников.",
		"Участие — 1 800 рублей, количество мест — 25.",
		"Участие — 1 800 рублей. Количество мест — 25 (для своих 10).",
		"Участие — 1 800 рублей, в день встречи начало в 20.",
	} {
		got := Extract(text, nil).Tariffs
		if len(got) != 1 || got[0].AmountMinor != 180000 {
			t.Errorf("%s: ожидался один тариф, получено %#v", text, got)
		}
	}
	if got := Extract("Предварительная оплата — 1800, в день встречи — 2300.", nil).Tariffs; len(got) != 0 {
		t.Fatalf("валюта не указана: %#v", got)
	}
}

func TestPriceContextIndependentWording(t *testing.T) {
	previous := &event.Card{Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 75000, Currency: "RUB"}}}
	if got := Extract("В прошлом сезоне было 800 ₽. Цену на эту встречу ещё не утвердили.", previous).Tariffs; len(got) != 0 {
		t.Errorf("ожидалось уточнение текущей цены, получено %#v", got)
	}
	for _, text := range []string{
		"Цена выросла с 800 до 950 рублей.",
		"Стоимость участия снизили с 1 200 ₽ до 950 ₽.",
	} {
		got := Extract(text, previous).Tariffs
		if len(got) != 1 || got[0].AmountMinor != 95000 {
			t.Errorf("%s: текущая стоимость 950 рублей, получено %#v", text, got)
		}
	}
	got := Extract("Участие — 1 200 ₽ при оплате наличными.", nil).Tariffs
	if len(got) != 1 || got[0].Condition != "При оплате наличными" {
		t.Errorf("условие тарифа потеряно: %#v", got)
	}
}

func TestAdjacentPriceClausesResolveEllipsis(t *testing.T) {
	previous := &event.Card{Tariffs: []event.Tariff{{Label: "Общий", AmountMinor: 75000, Currency: "RUB"}}}
	for _, text := range []string{
		"В прошлом сезоне цена была 800 ₽, новая пока неизвестна.",
		"Прежний тариф — 800 ₽, а нынешний ещё не согласовали.",
		"В прошлом году платили 800 ₽, в этом сезоне ещё обсуждаем.",
	} {
		card := Extract(text, previous)
		if len(card.Tariffs) != 0 || !slices.Contains(event.Missing(card), "tariffs") {
			t.Errorf("%s: текущая стоимость не подтверждена: %#v", text, card.Tariffs)
		}
	}
	for _, text := range []string{
		"Раньше вход стоил 800 ₽, а новый — 950.",
		"В прошлом году платили 800 ₽, в этом сезоне — 950.",
	} {
		got := Extract(text, previous).Tariffs
		if len(got) != 1 || got[0].AmountMinor != 95000 {
			t.Errorf("%s: ожидалась текущая цена 950 рублей: %#v", text, got)
		}
	}
	for _, text := range []string{
		"При оплате заранее — 1 800 ₽, а в день встречи — 2 300.",
		"При оплате заранее — 1 800 ₽, а в день встречи — 2 300 ₽.",
		"При оплате до 04.02 — 1 800 ₽, а в день встречи — 2 300.",
	} {
		got := Extract(text, nil).Tariffs
		if len(got) != 2 || got[0].AmountMinor != 180000 || got[1].AmountMinor != 230000 || got[1].Condition != "В день встречи" {
			t.Errorf("%s: ожидались две условные цены, получено %#v", text, got)
		}
	}
	got := Extract("Билет стоит 800 ₽. Предыдущую дату отменили, новая пока неизвестна.", previous).Tariffs
	if len(got) != 1 || got[0].AmountMinor != 80000 {
		t.Errorf("неопределённость даты изменила известную цену: %#v", got)
	}
}
