package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"strings"
	"testing"
)

func TestWatchSearchSortAndResize(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"APPDATA", "HOME", "XDG_CONFIG_HOME"} {
		t.Setenv(key, root)
	}
	m, err := NewModel()
	if err != nil {
		t.Fatal(err)
	}
	key := func(msg tea.KeyMsg) {
		updated, _ := m.Update(msg)
		m = updated.(Model)
	}
	runeKey := func(s string) { key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	runeKey("w")
	key(tea.KeyMsg{Type: tea.KeyTab})
	if len(m.filtered) != 1 {
		t.Fatal(m.message)
	}
	runeKey("/")
	runeKey("研")
	key(tea.KeyMsg{Type: tea.KeyBackspace})
	key(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.filtered) != 1 || m.search != "" {
		t.Fatal("search reset filters")
	}
	runeKey("w")
	runeKey("G")
	key(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.filtered) != 0 || m.cursor != 0 || m.showDetail {
		t.Fatal("stale selection")
	}
	key(tea.KeyMsg{Type: tea.KeyTab})
	runeKey("s")
	runeKey("s")
	if m.sortMode != sortByName {
		t.Fatal("name sort unavailable")
	}
	for i := 1; i < len(m.filtered); i++ {
		if strings.ToLower(m.filtered[i-1].conf.Name) > strings.ToLower(m.filtered[i].conf.Name) {
			t.Fatal("unsorted")
		}
	}
	m.width, m.height = 32, 9
	key(tea.KeyMsg{Type: tea.KeyEnter})
	runeKey("j")
	if lipgloss.Width(m.View()) > 32 || lipgloss.Height(m.View()) > 9 {
		t.Fatal("detail overflow")
	}
}
