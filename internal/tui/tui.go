package tui

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yuranqiu/cfpctl/internal/model"
	"github.com/yuranqiu/cfpctl/internal/store"
	"github.com/yuranqiu/cfpctl/internal/watchlist"
)

// Styles
var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7C3AED"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#7C3AED"))
	normalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#D1D5DB"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
	ccfAStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EF4444"))
	ccfBStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F59E0B"))
	ccfCStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#10B981"))
	urgentStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#EF4444"))
	soonStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F59E0B"))
	safeStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#10B981"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#6B7280"))
	searchStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#06B6D4"))
)

type confItem struct {
	conf     model.Conference
	deadline *model.ParsedTrack
	daysLeft int
}

type sortMode int

const (
	sortByName sortMode = iota
	sortByDeadline
	sortByCCF
)

type viewMode int

const (
	viewAll viewMode = iota
	viewWatchlist
)

type Model struct {
	message      string
	detailOffset int
	fields       []string
	items        []confItem
	filtered     []confItem
	cursor       int
	search       string
	searching    bool
	width        int
	height       int
	watchlist    *watchlist.WatchList
	showDetail   bool
	detailConf   *model.Conference
	sortMode     sortMode
	viewMode     viewMode
	fieldFilter  string
}

func NewModel() (Model, error) {
	s, err := store.New()
	if err != nil {
		return Model{}, err
	}
	wl, err := watchlist.Load()
	if err != nil {
		return Model{}, fmt.Errorf("loading watchlist: %w", err)
	}

	m := Model{
		sortMode:  sortByDeadline,
		fields:    []string{""},
		watchlist: wl,
		width:     80,
		height:    24,
	}

	now := time.Now()
	seen := map[string]bool{}
	for _, c := range s.All() {
		for _, field := range c.Fields {
			if !seen[field] {
				seen[field] = true
				m.fields = append(m.fields, field)
			}
		}
		item := confItem{conf: c}
		if nd := c.NextDeadline(now); nd != nil {
			item.deadline = nd
			item.daysLeft = model.DaysRemaining(nd.Deadline, now)
		}
		m.items = append(m.items, item)
	}
	sort.Strings(m.fields)
	m.applyFilter()

	return m, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.message = ""
		if m.showDetail {
			return m.updateDetail(msg)
		}
		if m.searching {
			return m.updateSearch(msg)
		}
		return m.updateList(msg)
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "/":
		m.searching = true
		m.search = ""
		m.applyFilter()
		return m, nil
	case "enter":
		if len(m.filtered) > 0 {
			m.detailConf = &m.filtered[m.cursor].conf
			m.showDetail = true
			m.detailOffset = 0
		}
		return m, nil
	case "w":
		if len(m.filtered) > 0 {
			slug := m.filtered[m.cursor].conf.Slug
			if m.watchlist.Contains(slug) {
				m.watchlist.Remove(slug)
			} else {
				m.watchlist.Add(slug)
			}
			if err := m.watchlist.Save(); err != nil {
				m.message = "Cannot save watchlist: " + err.Error()
				if wl, loadErr := watchlist.Load(); loadErr == nil {
					m.watchlist = wl
				} else if m.watchlist.Contains(slug) {
					m.watchlist.Remove(slug)
				} else {
					m.watchlist.Add(slug)
				}
			}
			if m.viewMode == viewWatchlist || m.message != "" {
				cursor := m.cursor
				m.applyFilter()
				m.cursor = max(0, min(cursor, len(m.filtered)-1))
			}
		}
		return m, nil
	case "tab":
		// Toggle view: All → Watchlist → All
		if m.viewMode == viewAll {
			m.viewMode = viewWatchlist
		} else {
			m.viewMode = viewAll
		}
		m.applyFilter()
		return m, nil
	case "s":
		// Cycle sort mode
		m.sortMode = (m.sortMode + 1) % 3
		m.applySort()
		return m, nil
	case "f":
		// Quick field filter cycle
		fields := m.fields
		idx := 0
		for i, f := range fields {
			if f == m.fieldFilter {
				idx = i
				break
			}
		}
		m.fieldFilter = fields[(idx+1)%len(fields)]
		m.applyFilter()
		return m, nil
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
	case "g":
		m.cursor = 0
	case "G":
		m.cursor = max(0, len(m.filtered)-1)
	}
	return m, nil
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searching = false
		m.search = ""
		m.applyFilter()
		return m, nil
	case "enter":
		m.searching = false
		return m, nil
	case "backspace":
		if len(m.search) > 0 {
			_, size := utf8.DecodeLastRuneInString(m.search)
			m.search = m.search[:len(m.search)-size]
			m.applyFilter()
		}
	default:
		if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
			m.search += string(msg.Runes)
			m.applyFilter()
		}
	}
	return m, nil
}

func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "j", "down":
		m.detailOffset = min(m.detailOffset+1, max(0, strings.Count(m.renderDetail(), "\n")+2-m.height))
	case "k", "up":
		m.detailOffset = max(0, m.detailOffset-1)
	case "q", "esc", "backspace":
		m.showDetail = false
		m.detailConf = nil
	}
	return m, nil
}

func (m *Model) applyFilter() {
	var result []confItem

	// Start with all items or watchlist only
	if m.viewMode == viewWatchlist {
		for _, item := range m.items {
			if m.watchlist.Contains(item.conf.Slug) {
				result = append(result, item)
			}
		}
	} else {
		result = make([]confItem, len(m.items))
		copy(result, m.items)
	}

	// Apply field filter
	if m.fieldFilter != "" {
		var f []confItem
		for _, item := range result {
			for _, field := range item.conf.Fields {
				if strings.EqualFold(field, m.fieldFilter) {
					f = append(f, item)
					break
				}
			}
		}
		result = f
	}

	// Apply search filter
	kw := strings.ToLower(m.search)
	if kw != "" {
		var f []confItem
		for _, item := range result {
			if strings.Contains(strings.ToLower(item.conf.Name), kw) ||
				strings.Contains(strings.ToLower(item.conf.Slug), kw) {
				f = append(f, item)
			}
		}
		result = f
	}

	m.filtered = result
	m.applySort()
	m.cursor = 0
}

func (m *Model) applySort() {
	switch m.sortMode {
	case sortByName:
		sort.Slice(m.filtered, func(i, j int) bool {
			return strings.ToLower(m.filtered[i].conf.Name) < strings.ToLower(m.filtered[j].conf.Name)
		})
	case sortByDeadline:
		sort.Slice(m.filtered, func(i, j int) bool {
			a, b := m.filtered[i], m.filtered[j]
			if a.deadline == nil {
				return false
			}
			return b.deadline == nil || a.deadline.Deadline.Before(b.deadline.Deadline)
		})
	case sortByCCF:
		sort.Slice(m.filtered, func(i, j int) bool {
			ci := ccfRank(m.filtered[i].conf.Rank.CCF)
			cj := ccfRank(m.filtered[j].conf.Rank.CCF)
			if ci != cj {
				return ci < cj
			}
			return m.filtered[i].conf.Name < m.filtered[j].conf.Name
		})
	}
}

func ccfRank(r string) int {
	switch r {
	case "A":
		return 0
	case "B":
		return 1
	case "C":
		return 2
	default:
		return 3
	}
}

func (m Model) View() string {
	if m.showDetail && m.detailConf != nil {
		lines := strings.Split(m.renderDetail(), "\n")
		height := max(1, m.height-1)
		start := min(m.detailOffset, max(0, len(lines)-height))
		return m.fit(strings.Join(lines[start:min(len(lines), start+height)], "\n") + "\n[↑/↓] Scroll  [Esc/q] Back")
	}
	return m.fit(m.renderList())
}

func (m Model) fit(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(1, m.width), "…")
	}
	return strings.Join(lines[:min(len(lines), max(1, m.height))], "\n")
}

func (m Model) renderList() string {
	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("  📋 cfpctl — Conference Explorer"))
	b.WriteString("\n")

	// Search bar / filter info
	if m.message != "" {
		b.WriteString(urgentStyle.Render(m.message))
	} else if m.searching {
		b.WriteString(searchStyle.Render(fmt.Sprintf("  🔍 %s█", m.search)))
	} else {
		b.WriteString(dimStyle.Render("  [/] Search  [Enter] Detail  [w] Watch  [Tab] View  [s] Sort  [f] Field  [q] Quit"))
	}
	b.WriteString("\n")

	// Active filters/status bar
	var statusParts []string
	if m.viewMode == viewWatchlist {
		statusParts = append(statusParts, "👁 Watchlist")
	}
	if m.search != "" && !m.searching {
		statusParts = append(statusParts, "/"+m.search)
	}
	if m.fieldFilter != "" {
		statusParts = append(statusParts, fmt.Sprintf("📂 %s", m.fieldFilter))
	}
	sortLabels := []string{"Name", "Deadline", "CCF"}
	statusParts = append(statusParts, fmt.Sprintf("↕ %s", sortLabels[m.sortMode]))
	if len(statusParts) > 0 {
		b.WriteString(searchStyle.Render("  " + strings.Join(statusParts, "  │  ")))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// List
	listHeight := m.height - 6
	listHeight = max(1, listHeight)

	startIdx := 0
	if m.cursor >= listHeight {
		startIdx = m.cursor - listHeight + 1
	}

	for i := startIdx; i < len(m.filtered) && i < startIdx+listHeight; i++ {
		item := m.filtered[i]
		name := item.conf.Name
		ccf := item.conf.Rank.CCF
		left := "-"

		if item.deadline != nil {
			left = fmt.Sprintf("%dd", item.daysLeft)
		}

		watched := ""
		if m.watchlist.Contains(item.conf.Slug) {
			watched = " 👁"
		}

		line := fmt.Sprintf("  %-28s %-5s %6s%s", name, ccf, left, watched)

		if i == m.cursor {
			b.WriteString(selectedStyle.Render(fmt.Sprintf("▸ %s", line)))
		} else {
			b.WriteString(normalStyle.Render(fmt.Sprintf("  %s", line)))
		}
		b.WriteString("\n")
	}

	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("  No conferences found."))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n")
	b.WriteString(helpStyle.Render(fmt.Sprintf("  %d/%d conferences", len(m.filtered), len(m.items))))

	return b.String()
}

func (m Model) renderDetail() string {
	c := m.detailConf
	now := time.Now()
	var b strings.Builder

	b.WriteString(titleStyle.Render(fmt.Sprintf("  %s", strings.ToUpper(c.Name))))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("  " + strings.Repeat("─", 50)))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("  CCF: %s  |  Field: %s\n", styleCCF(c.Rank.CCF), strings.Join(c.Fields, ", ")))
	if c.Verified {
		b.WriteString("  Status: ✓ Verified\n")
	} else {
		b.WriteString("  Status: ⚠ Unverified\n")
	}
	b.WriteString("\n")

	for _, cyc := range c.Cycles {
		pc, err := model.ParseCycle(cyc)
		if err != nil || len(pc.Tracks) == 0 {
			continue
		}
		cycleName := pc.Name
		if cycleName == "" {
			cycleName = "Default"
		}
		b.WriteString(searchStyle.Render(fmt.Sprintf("  ▸ %s", cycleName)))
		b.WriteString("\n")

		for _, t := range pc.Tracks {
			label := t.Name
			if label == "" {
				label = "Main"
			}
			b.WriteString(fmt.Sprintf("    └─ %s\n", label))
			if t.Abstract != nil {
				b.WriteString(fmt.Sprintf("       Abstract:     %s\n", t.Abstract.Format(time.RFC3339)))
			}
			remaining := t.Deadline.Sub(now)
			if remaining > 0 {
				b.WriteString(fmt.Sprintf("       Submission:   %s  (%s)\n",
					t.Deadline.Format(time.RFC3339), model.FormatDuration(remaining)))
			} else {
				b.WriteString(fmt.Sprintf("       Submission:   %s  (passed)\n", t.Deadline.Format(time.RFC3339)))
			}
			if t.Notification != nil {
				b.WriteString(fmt.Sprintf("       Notification: %s\n", t.Notification.Format("2006-01-02")))
			}
		}
		b.WriteString("\n")
	}

	return b.String()
}

func styleCCF(rank string) string {
	switch rank {
	case "A":
		return ccfAStyle.Render(rank)
	case "B":
		return ccfBStyle.Render(rank)
	case "C":
		return ccfCStyle.Render(rank)
	default:
		return dimStyle.Render(rank)
	}
}

// Run starts the TUI application.
func Run() error {
	m, err := NewModel()
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}
