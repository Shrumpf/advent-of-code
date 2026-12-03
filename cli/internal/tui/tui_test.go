package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	xansi "github.com/charmbracelet/x/ansi"
)

func newTestModel(t *testing.T, w, h int) model {
	t.Helper()
	e := &env{send: func(tea.Msg) {}}
	e.lines = &lineWriter{send: e.send}
	m := newModel(Options{Year: 2026, Day: 1, Lang: "js"}, e)
	m.now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	mm, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return mm.(model)
}

func press(t *testing.T, m model, keys ...string) model {
	t.Helper()
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		mm, _ := m.Update(msg)
		m = mm.(model)
	}
	return m
}

// TestScreensFit renders every screen at several sizes and checks the frame
// never exceeds the terminal.
func TestScreensFit(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}, {200, 50}, {50, 15}} {
		m := newTestModel(t, size[0], size[1])
		for _, keys := range [][]string{{"1"}, {"2"}, {"3"}, {"4"}, {"?"}, {"1", "L"}, {"2", "L"}} {
			v := press(t, m, keys...).View()
			lines := strings.Split(v, "\n")
			if len(lines) > size[1] {
				t.Errorf("%v %v: %d lines > height %d", size, keys, len(lines), size[1])
			}
			for i, l := range lines {
				if w := xansi.StringWidth(l); w > size[0] {
					t.Errorf("%v %v: line %d width %d > %d: %q", size, keys, i, w, size[0], xansi.Strip(l))
				}
			}
			if os.Getenv("TUI_SNAPSHOT") != "" {
				t.Logf("--- %v %v ---\n%s", size, keys, xansi.Strip(v))
			}
		}
	}
}

func TestCleanLine(t *testing.T) {
	cases := map[string]string{
		"\x1b[32mok\x1b[0m":        "ok",
		"10%\r50%\r100%":           "100%",
		"trailing\r":               "trailing",
		"\x1b]8;;http://x\x07link": "link",
	}
	for in, want := range cases {
		if got := cleanLine([]byte(in)); got != want {
			t.Errorf("cleanLine(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReadPuzzleMeta(t *testing.T) {
	dir := t.TempDir()
	p := dir + "/README.md"
	os.WriteFile(p, []byte("## Day 7: Some Title\n\nYour puzzle answer was `1`.\n\n## Part Two\n\nYour puzzle answer was `2`.\n"), 0o644)
	title, stars := readPuzzleMeta(p)
	if title != "Some Title" || stars != 2 {
		t.Fatalf("got %q %d", title, stars)
	}
}
