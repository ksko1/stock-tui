package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

type viewMode int

const (
	modeList viewMode = iota
	modeForm
)

type dashboardLoadedMsg struct {
	dashboard DashboardResponse
}

type holdingSavedMsg struct {
	holding Holding
}

type holdingDeletedMsg struct {
	code string
}

type actionErrorMsg struct {
	err error
}

type model struct {
	store      *PortfolioStore
	fetcher    PriceFetcher
	dashboard  DashboardResponse
	mode       viewMode
	cursor     int
	inputs     []textinput.Model
	focusIndex int
	loading    bool
	statusMsg  string
	statusErr  bool
	width      int
	height     int
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F9FAFB")).
			Background(lipgloss.Color("#1E293B")).
			Padding(0, 2)

	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9CA3AF"))

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#334155")).
			Padding(0, 2).
			Width(23)

	formBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#6366F1")).
			Padding(1, 2).
			Width(64)

	upStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F87171")).
		Bold(true)

	downStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#60A5FA")).
			Bold(true)

	flatStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D1D5DB"))

	okStatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#34D399"))

	errStatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F87171"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))
)

func newModel(store *PortfolioStore, fetcher PriceFetcher) model {
	inputs := make([]textinput.Model, 3)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "예: 005930"
	inputs[0].CharLimit = 6
	inputs[0].Width = 24
	inputs[0].Prompt = ""

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "예: 10"
	inputs[1].CharLimit = 12
	inputs[1].Width = 24
	inputs[1].Prompt = ""

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "예: 70000 (생략 시 0)"
	inputs[2].CharLimit = 12
	inputs[2].Width = 24
	inputs[2].Prompt = ""

	return model{
		store:     store,
		fetcher:   fetcher,
		mode:      modeList,
		inputs:    inputs,
		loading:   true,
		statusMsg: "현재가를 불러오는 중...",
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.fetchDashboardCmd(), textinput.Blink)
}

func (m model) fetchDashboardCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		dash := BuildDashboard(ctx, m.store, m.fetcher)
		return dashboardLoadedMsg{dashboard: dash}
	}
}

func (m model) saveHoldingCmd(code string, qty, avgPrice int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		quote, err := m.fetcher.FetchQuote(ctx, code)
		if err != nil {
			return actionErrorMsg{err: err}
		}

		holding := Holding{
			Code:     quote.Code,
			Name:     quote.Name,
			Quantity: qty,
			AvgPrice: avgPrice,
		}
		if err := m.store.Upsert(holding); err != nil {
			return actionErrorMsg{err: err}
		}
		return holdingSavedMsg{holding: holding}
	}
}

func (m model) deleteHoldingCmd(code string) tea.Cmd {
	return func() tea.Msg {
		if err := m.store.Delete(code); err != nil {
			return actionErrorMsg{err: err}
		}
		return holdingDeletedMsg{code: code}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case dashboardLoadedMsg:
		m.dashboard = msg.dashboard
		m.loading = false
		if m.cursor >= len(m.dashboard.Holdings) && len(m.dashboard.Holdings) > 0 {
			m.cursor = len(m.dashboard.Holdings) - 1
		}
		if len(m.dashboard.Holdings) == 0 {
			m.cursor = 0
		}
		if m.statusMsg == "현재가를 불러오는 중..." {
			m.statusMsg = ""
			m.statusErr = false
		}
		return m, nil

	case holdingSavedMsg:
		m.mode = modeList
		m.loading = true
		m.statusMsg = fmt.Sprintf("%s (%s) %s주 저장 완료!", msg.holding.Name, msg.holding.Code, formatComma(msg.holding.Quantity))
		m.statusErr = false
		return m, m.fetchDashboardCmd()

	case holdingDeletedMsg:
		m.loading = true
		m.statusMsg = fmt.Sprintf("%s 종목을 삭제했습니다.", msg.code)
		m.statusErr = false
		return m, m.fetchDashboardCmd()

	case actionErrorMsg:
		m.loading = false
		m.statusMsg = msg.err.Error()
		m.statusErr = true
		return m, nil

	case tea.KeyMsg:
		if m.mode == modeForm {
			return m.updateForm(msg)
		}
		return m.updateList(msg)
	}

	return m, nil
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.dashboard.Holdings)-1 {
			m.cursor++
		}

	case "r":
		m.loading = true
		m.statusMsg = "현재가를 불러오는 중..."
		m.statusErr = false
		return m, m.fetchDashboardCmd()

	case "a":
		return m.openForm("", "", ""), textinput.Blink

	case "e":
		if len(m.dashboard.Holdings) == 0 {
			return m, nil
		}
		h := m.dashboard.Holdings[m.cursor]
		return m.openForm(h.Code, strconv.FormatInt(h.Quantity, 10), strconv.FormatInt(h.AvgPrice, 10)), textinput.Blink

	case "d":
		if len(m.dashboard.Holdings) == 0 {
			return m, nil
		}
		h := m.dashboard.Holdings[m.cursor]
		m.loading = true
		m.statusMsg = fmt.Sprintf("%s 삭제 중...", h.Code)
		m.statusErr = false
		return m, m.deleteHoldingCmd(h.Code)
	}

	return m, nil
}

func (m model) openForm(code, qty, avg string) model {
	m.mode = modeForm
	m.focusIndex = 0
	m.inputs[0].SetValue(code)
	m.inputs[1].SetValue(qty)
	m.inputs[2].SetValue(avg)
	m.statusMsg = ""
	m.statusErr = false
	for i := range m.inputs {
		if i == 0 {
			m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	return m
}

func (m model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "esc":
		m.mode = modeList
		m.statusMsg = ""
		m.statusErr = false
		return m, nil

	case "tab", "down":
		m.focusIndex = (m.focusIndex + 1) % len(m.inputs)
		return m.syncFocus(), textinput.Blink

	case "shift+tab", "up":
		m.focusIndex = (m.focusIndex - 1 + len(m.inputs)) % len(m.inputs)
		return m.syncFocus(), textinput.Blink

	case "enter":
		if m.focusIndex < len(m.inputs)-1 {
			m.focusIndex++
			return m.syncFocus(), textinput.Blink
		}
		return m.submitForm()
	}

	var cmd tea.Cmd
	m.inputs[m.focusIndex], cmd = m.inputs[m.focusIndex].Update(msg)
	return m, cmd
}

func (m model) syncFocus() model {
	for i := range m.inputs {
		if i == m.focusIndex {
			m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	return m
}

func (m model) submitForm() (tea.Model, tea.Cmd) {
	code := strings.TrimSpace(m.inputs[0].Value())
	if !IsValidStockCode(code) {
		m.statusMsg = ErrInvalidStockCode.Error()
		m.statusErr = true
		return m, nil
	}

	qty, err := strconv.ParseInt(strings.TrimSpace(m.inputs[1].Value()), 10, 64)
	if err != nil || qty <= 0 {
		m.statusMsg = ErrInvalidQuantity.Error()
		m.statusErr = true
		return m, nil
	}

	avgStr := strings.TrimSpace(m.inputs[2].Value())
	var avgPrice int64
	if avgStr != "" {
		avgPrice, err = strconv.ParseInt(avgStr, 10, 64)
		if err != nil || avgPrice < 0 {
			m.statusMsg = ErrInvalidAvgPrice.Error()
			m.statusErr = true
			return m, nil
		}
	}

	m.loading = true
	m.statusMsg = "종목 확인 및 저장 중..."
	m.statusErr = false
	return m, m.saveHoldingCmd(code, qty, avgPrice)
}

func (m model) View() string {
	var sections []string

	fetched := m.dashboard.FetchedAt
	if fetched == "" {
		fetched = "-"
	}
	headerRight := mutedStyle.Render("마지막 조회: " + fetched)
	if m.loading {
		headerRight = okStatusStyle.Render("● 조회 중...")
	}
	header := lipgloss.JoinHorizontal(
		lipgloss.Center,
		titleStyle.Render("국내 주식 포트폴리오 (Bubble Tea)"),
		"  ",
		headerRight,
	)
	sections = append(sections, header, m.renderSummaryCards())

	if m.mode == modeForm {
		sections = append(sections, m.renderForm())
	} else {
		sections = append(sections, m.renderTable())
	}

	if m.statusMsg != "" {
		if m.statusErr {
			sections = append(sections, errStatusStyle.Render("⚠ "+m.statusMsg))
		} else {
			sections = append(sections, okStatusStyle.Render("✓ "+m.statusMsg))
		}
	}

	if m.mode == modeForm {
		sections = append(sections, helpStyle.Render("Tab/↑/↓: 칸 이동   Enter: 다음/저장   Esc: 취소"))
	} else {
		sections = append(sections, helpStyle.Render("↑/↓(j/k): 선택   a: 등록   e: 수정   d: 삭제   r: 새로고침   q: 종료"))
	}

	return lipgloss.NewStyle().Padding(1, 2).Render(strings.Join(sections, "\n\n"))
}

func (m model) renderSummaryCards() string {
	s := m.dashboard.Summary

	buyVal := "-"
	profitVal := "-"
	rateVal := "-"
	if s.TotalBuyAmount > 0 {
		buyVal = formatWon(s.TotalBuyAmount)
		profitVal = styleSigned(s.TotalProfitLoss, formatSignedWon(s.TotalProfitLoss))
		rateVal = styleSignedFloat(s.TotalProfitRate, fmt.Sprintf("%+.2f%%", s.TotalProfitRate))
	}

	cards := []string{
		cardStyle.Render(mutedStyle.Render("총 매수금액") + "\n" + lipgloss.NewStyle().Bold(true).Render(buyVal)),
		cardStyle.Render(mutedStyle.Render("총 평가금액") + "\n" + lipgloss.NewStyle().Bold(true).Render(formatWon(s.TotalEvalAmount))),
		cardStyle.Render(mutedStyle.Render("총 평가손익") + "\n" + profitVal),
		cardStyle.Render(mutedStyle.Render("총 수익률") + "\n" + rateVal),
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cards...)
}

func (m model) renderTable() string {
	holdings := m.dashboard.Holdings
	if len(holdings) == 0 {
		return cardStyle.Width(76).Render("등록된 주식이 없습니다.\n[a] 키를 눌러 보유 주식을 등록해 보세요! (예: 005930 삼성전자)")
	}

	rows := make([][]string, 0, len(holdings))
	for i, h := range holdings {
		prefix := "  "
		if i == m.cursor {
			prefix = "▶ "
		}

		nameCell := prefix + h.Name
		if h.Market != "" {
			nameCell += " (" + h.Market + ")"
		}

		if h.QuoteError != "" {
			rows = append(rows, []string{
				nameCell,
				h.Code,
				"조회실패",
				"-",
				formatComma(h.Quantity) + "주",
				"-",
				"-",
				"-",
			})
			continue
		}

		avgCell := "-"
		profitCell := "-"
		if h.AvgPrice > 0 {
			avgCell = formatWon(h.AvgPrice)
			profitCell = styleSigned(h.ProfitLoss, fmt.Sprintf("%s (%+.2f%%)", formatSignedWon(h.ProfitLoss), h.ProfitRate))
		}

		changeCell := styleSigned(h.Change, fmt.Sprintf("%s (%+.2f%%)", formatSignedWon(h.Change), h.ChangeRate))

		rows = append(rows, []string{
			nameCell,
			h.Code,
			formatWon(h.CurrentPrice),
			changeCell,
			formatComma(h.Quantity) + "주",
			avgCell,
			formatWon(h.EvalAmount),
			profitCell,
		})
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("#475569"))).
		Headers("종목명", "코드", "현재가", "전일대비", "수량", "평균매수가", "평가금액", "평가손익").
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E2E8F0")).Padding(0, 1)
			}
			s := lipgloss.NewStyle().Padding(0, 1)
			if row == m.cursor {
				s = s.Background(lipgloss.Color("#1E293B")).Bold(true)
			}
			return s
		})

	return t.Render()
}

func (m model) renderForm() string {
	labels := []string{
		"1. 종목코드 (6자리)",
		"2. 보유 수량 (주)",
		"3. 평균 매수가 (원, 선택)",
	}

	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("보유 주식 등록 / 수정"))
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render("인기 코드: 005930 삼성전자 · 000660 SK하이닉스 · 035420 NAVER · 069500 KODEX 200"))
	b.WriteString("\n\n")

	for i, label := range labels {
		prefix := "  "
		labelStyle := mutedStyle
		if i == m.focusIndex {
			prefix = "▶ "
			labelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#A5B4FC"))
		}
		b.WriteString(labelStyle.Render(prefix + label))
		b.WriteString("\n  ")
		b.WriteString(m.inputs[i].View())
		b.WriteString("\n\n")
	}

	return formBoxStyle.Render(strings.TrimRight(b.String(), "\n"))
}

func styleSigned(val int64, text string) string {
	switch {
	case val > 0:
		return upStyle.Render(text)
	case val < 0:
		return downStyle.Render(text)
	default:
		return flatStyle.Render(text)
	}
}

func styleSignedFloat(val float64, text string) string {
	switch {
	case val > 0:
		return upStyle.Render(text)
	case val < 0:
		return downStyle.Render(text)
	default:
		return flatStyle.Render(text)
	}
}

func formatWon(n int64) string {
	return formatComma(n) + "원"
}

func formatSignedWon(n int64) string {
	if n > 0 {
		return "+" + formatComma(n) + "원"
	}
	return formatComma(n) + "원"
}

func formatComma(n int64) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return sign + s
	}

	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
	}
	for i := rem; i < len(s); i += 3 {
		if len(out) > 0 {
			out = append(out, ',')
		}
		out = append(out, s[i:i+3]...)
	}
	return sign + string(out)
}
