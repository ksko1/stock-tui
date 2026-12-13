package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type stubFetcher struct {
	quotes map[string]Quote
}

func (s *stubFetcher) FetchQuote(_ context.Context, code string) (Quote, error) {
	q, ok := s.quotes[code]
	if !ok {
		return Quote{}, ErrStockNotFound
	}
	return q, nil
}

func TestFormatComma(t *testing.T) {
	tests := []struct {
		in   int64
		want string
	}{
		{0, "0"},
		{500, "500"},
		{1000, "1,000"},
		{179500, "179,500"},
		{-7400, "-7,400"},
	}
	for _, tc := range tests {
		if got := formatComma(tc.in); got != tc.want {
			t.Fatalf("formatComma(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTUIModelFlow(t *testing.T) {
	store, err := NewPortfolioStore(filepath.Join(t.TempDir(), "portfolio.json"))
	if err != nil {
		t.Fatalf("NewPortfolioStore error = %v", err)
	}

	fetcher := &stubFetcher{
		quotes: map[string]Quote{
			"005930": {
				Code:       "005930",
				Name:       "삼성전자",
				Market:     "KOSPI",
				Price:      80000,
				Change:     1500,
				ChangeRate: 1.91,
			},
		},
	}

	m := newModel(store, fetcher)

	// Open form with 'a'
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = next.(model)
	if m.mode != modeForm {
		t.Fatalf("expected modeForm, got %v", m.mode)
	}

	// Fill inputs and submit
	m.inputs[0].SetValue("005930")
	m.inputs[1].SetValue("10")
	m.inputs[2].SetValue("70000")

	next, cmd := m.submitForm()
	m = next.(model)
	if cmd == nil {
		t.Fatal("expected save command, got nil")
	}

	savedMsg := cmd()
	next, cmd = m.Update(savedMsg)
	m = next.(model)
	if m.mode != modeList {
		t.Fatalf("expected return to modeList, got %v", m.mode)
	}
	if cmd == nil {
		t.Fatal("expected dashboard refresh command, got nil")
	}

	loadedMsg := cmd()
	next, _ = m.Update(loadedMsg)
	m = next.(model)

	view := m.View()
	if !strings.Contains(view, "삼성전자") || !strings.Contains(view, "80,000원") {
		t.Fatalf("expected view to contain 삼성전자 and 80,000원, got:\n%s", view)
	}
}
