package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"sii.local/announcement/internal/adapters/outbound/extractor"
	"sii.local/announcement/internal/domain/event"
)

type sample struct {
	ID                string      `json:"id"`
	Text              string      `json:"sourceText"`
	Expected          *event.Card `json:"expected"`
	Confirmed         *event.Card `json:"expectedConfirmed"`
	Previous          *event.Card `json:"previousPublished"`
	ClarificationText string      `json:"clarificationText"`
	Needs             []string    `json:"needsClarification"`
}

type observation struct {
	Card       *event.Card     `json:"card"`
	Invalid    string          `json:"invalid,omitempty"`
	MS         float64         `json:"elapsedMs"`
	Matches    map[string]bool `json:"matches"`
	Amounts    bool            `json:"amountsMatch"`
	Needs      []string        `json:"needsClarification"`
	NeedsMatch bool            `json:"clarificationsMatch"`
}

type row struct {
	Group    string                 `json:"group"`
	ID       string                 `json:"id"`
	Methods  map[string]observation `json:"methods"`
	FollowUp map[string]observation `json:"afterClarification,omitempty"`
}

type totals struct {
	Cases          int            `json:"cases"`
	MatchedFields  int            `json:"matchedFields"`
	ExactCards     int            `json:"exactCards"`
	ExactAmounts   int            `json:"exactAmounts"`
	ExactNeeds     int            `json:"exactClarifications"`
	InvalidOutputs int            `json:"invalidOutputs"`
	Fields         map[string]int `json:"fields"`
}

type report struct {
	Model  string                       `json:"model,omitempty"`
	Totals map[string]map[string]totals `json:"totals"`
	Rows   []row                        `json:"rows"`
}

func main() {
	root := flag.String("data", "../testdata", "папка с наборами et-1 и et-4")
	port := flag.Int("model-port", 0, "порт локального llama-server, 0 запускает только правила")
	model := flag.String("model", "qwen2.5-1.5b-instruct-q4_k_m", "alias модели llama-server")
	flag.Parse()
	result, err := evaluate(*root, *port, *model)
	if err == nil {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		err = encoder.Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func evaluate(root string, port int, model string) (report, error) {
	result := report{Totals: map[string]map[string]totals{}}
	if port < 0 || port > 65535 {
		return report{}, errors.New("порт модели должен быть в диапазоне 1–65535 или равен 0")
	}
	if port != 0 {
		if model == "" {
			return report{}, errors.New("для запроса нужен alias модели")
		}
		result.Model = model
	}
	for _, group := range []struct{ name, dir string }{{"control", "et-1"}, {"additional", "et-4"}} {
		data, err := os.ReadFile(filepath.Join(root, group.dir, "announcements.json"))
		if err != nil {
			return report{}, err
		}
		var set struct {
			Origin string   `json:"origin"`
			Cases  []sample `json:"cases"`
		}
		if err := json.Unmarshal(data, &set); err != nil {
			return report{}, err
		}
		if set.Origin != "synthetic" || len(set.Cases) == 0 {
			return report{}, fmt.Errorf("%s: нужен непустой учебный набор", group.name)
		}
		seen := map[string]bool{}
		sums := map[string]totals{}
		for _, s := range set.Cases {
			if seen[s.ID] || s.ID == "" || s.Text == "" || s.Needs == nil {
				return report{}, fmt.Errorf("%s: некорректный пример %q", group.name, s.ID)
			}
			seen[s.ID] = true
			r, err := evaluateSample(group.name, s, port, model)
			if err != nil {
				return report{}, fmt.Errorf("%s: %w", s.ID, err)
			}
			result.Rows = append(result.Rows, r)
			for method, obs := range r.Methods {
				v := sums[method]
				v.add(obs)
				sums[method] = v
			}
		}
		result.Totals[group.name] = sums
	}
	return result, nil
}

func evaluateSample(group string, s sample, port int, model string) (row, error) {
	want := s.Expected
	if want == nil {
		want = s.Confirmed
	}
	if s.ClarificationText != "" && s.Confirmed == nil {
		return row{}, errors.New("для уточнения отсутствует подтверждённая карточка")
	}
	if s.Previous != nil && s.Expected == nil {
		if !slices.Equal(s.Needs, []string{"date"}) {
			return row{}, errors.New("для такого обновления нужен явный эталон черновика")
		}
		pending := *s.Previous
		pending.Date = ""
		want = &pending
	}
	if want == nil {
		return row{}, errors.New("отсутствует эталонная карточка")
	}
	r := row{Group: group, ID: s.ID, Methods: map[string]observation{}}
	r.Methods["rules"] = fromRules(s.Text, s.Previous, want, s.Needs)
	if port != 0 {
		pred, err := fromModel(port, model, s.Text, s.Previous, want, s.Needs)
		if err != nil {
			return row{}, err
		}
		r.Methods["model"] = pred
	}
	if s.ClarificationText != "" {
		r.FollowUp = map[string]observation{"rules": fromRules(s.ClarificationText, r.Methods["rules"].Card, s.Confirmed, nil)}
		if prev, ok := r.Methods["model"]; ok && prev.Card != nil {
			obs, err := fromModel(port, model, s.ClarificationText, prev.Card, s.Confirmed, nil)
			if err != nil {
				return row{}, err
			}
			r.FollowUp["model"] = obs
		}
	}
	return r, nil
}

func fromRules(text string, previous, want *event.Card, needs []string) observation {
	start := time.Now()
	card := extractor.Extract(text, previous)
	return compare(&card, want, needs, time.Since(start), "")
}
