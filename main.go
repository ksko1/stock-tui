package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	store, err := NewPortfolioStore("portfolio.json")
	if err != nil {
		log.Fatalf("포트폴리오 초기화 실패: %v", err)
	}

	fetcher := NewNaverPriceFetcher()
	p := tea.NewProgram(newModel(store, fetcher), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("TUI 실행 실패: %v", err)
	}
}
