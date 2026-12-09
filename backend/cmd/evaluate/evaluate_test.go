package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"sii.local/announcement/internal/domain/event"
)

func TestScoresKeepAllCasesAndRepeatedAmounts(t *testing.T) {
	first := event.Tariff{Label: "Общий", AmountMinor: 120000, Currency: "RUB"}
	second := event.Tariff{Label: "На двоих", AmountMinor: 120000, Currency: "RUB"}
	want := event.Card{Title: "Встреча", Tariffs: []event.Tariff{first, second}}
	got := want
	got.Tariffs = []event.Tariff{second, first}
	obs := compare(&got, &want, event.Missing(want), 0, "")
	if obs.Matches["tariffs"] || !obs.Amounts || !obs.NeedsMatch {
		t.Fatal(obs)
	}
	if sameAmounts([]event.Tariff{first}, want.Tariffs) {
		t.Fatal("пропущен повторяющийся тариф")
	}
	var sum totals
	sum.add(obs)
	sum.add(compare(nil, &want, nil, 0, "неполный ответ"))
	if sum.Cases != 2 || sum.InvalidOutputs != 1 || sum.MatchedFields != 5 || sum.ExactAmounts != 1 || sum.ExactCards != 0 {
		t.Fatal(sum)
	}
}

func TestModelCannotTurnOmittedPriceIntoFreeEntry(t *testing.T) {
	card := `{"title":"","date":"","time":"","timeZone":"","location":"","tariffs":%s}`
	for _, tariffs := range []string{
		`[{"label":"Вход","currency":"RUB","condition":""}]`,
		`[{"label":"Вход","amountMinor":null,"currency":"RUB","condition":""}]`,
		`null`,
	} {
		if _, err := parseCard([]byte(strings.Replace(card, "%s", tariffs, 1))); err == nil {
			t.Fatal(tariffs)
		}
	}
	valid := strings.Replace(card, "%s", `[{"label":"Вход","amountMinor":0,"currency":"RUB","condition":""}]`, 1)
	free, err := parseCard([]byte(valid))
	if err != nil || len(free.Tariffs) != 1 || free.Tariffs[0].AmountMinor != 0 {
		t.Fatal(free, err)
	}
}

func TestModelSeesOnlyNoticeAndPreviousCard(t *testing.T) {
	const privateLabel = "Уникальная эталонная формулировка"
	prev := event.Card{Title: "Прежняя встреча", Tariffs: []event.Tariff{}}
	want := event.Card{Title: privateLabel, Tariffs: []event.Tariff{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 {
			t.Error("неверный запрос", err)
			w.WriteHeader(400)
			return
		}
		var input struct {
			Text     string
			Previous event.Card
		}
		err := json.Unmarshal([]byte(req.Messages[1].Content), &input)
		if err != nil || input.Text != "Переносим встречу" || input.Previous.Title != prev.Title ||
			strings.Contains(req.Messages[0].Content+req.Messages[1].Content, privateLabel) {
			t.Error("вход модели отличается от исходных данных", err)
		}
		rawCard, _ := json.Marshal(prev)
		json.NewEncoder(w).Encode(map[string]any{"model": req.Model, "choices": []any{
			map[string]any{"finish_reason": "stop", "message": map[string]string{"content": string(rawCard)}},
		}})
	}))
	defer server.Close()
	port := server.Listener.Addr().(*net.TCPAddr).Port
	got, err := fromModel(port, "test-model", "Переносим встречу", &prev, &want, event.Missing(prev))
	if err != nil || got.Card == nil || got.Card.Title != prev.Title || got.Matches["title"] || !slices.Contains(got.Needs, "date") {
		t.Fatal(got, err)
	}
}
