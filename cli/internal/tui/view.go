package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/shrumpf/advent-of-code/cli/internal/benchmark"
	"github.com/shrumpf/advent-of-code/cli/internal/config"
)

// The site's year subtitle is a small code-ish expression that varies by year.
var yearArts = []string{
	"{year=>%d}", "0x0000|%d", "/*%d*/", "λy.%d", "$year=%d;", "int y=%d;",
	"{:year %d}", "//%d", "var y=%d;", "sub y{%d}", "y(%d)", "0.0.0.0:%d",
}

func yearArt(year int) string {
	return fmt.Sprintf(yearArts[year%len(yearArts)], year)
}

func (m model) View() string {
	if m.w == 0 {
		return ""
	}
	var body string
	switch {
	case m.confirm != nil:
		body = m.viewConfirm()
	case m.help:
		body = m.viewHelp()
	default:
		switch m.screen {
		case scrCalendar:
			body = m.viewCalendar()
		case scrPuzzle:
			body = m.viewPuzzle()
		case scrBench:
			body = m.viewBench()
		case scrLog:
			body = m.logView.View()
		}
	}

	pad := strings.Repeat(" ", margin)
	body = lipgloss.NewStyle().
		Height(m.bodyHeight()).MaxHeight(m.bodyHeight()).
		MaxWidth(m.innerWidth()).
		Render(body)
	body = indent(body, pad)

	parts := []string{m.viewHeader(), body}
	if lh := m.logPaneHeight(); lh > 0 {
		parts = append(parts, m.viewLogPane(lh))
	}
	parts = append(parts, m.viewFooter())
	return strings.Join(parts, "\n")
}

func indent(s, pad string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = pad + l
	}
	return strings.Join(lines, "\n")
}

// --- header / footer --------------------------------------------------------

func (m model) totalStars() int {
	n := 0
	for _, d := range m.days {
		n += d.Stars
	}
	return n
}

func (m model) viewHeader() string {
	pad := strings.Repeat(" ", margin)
	title := "Advent of Code"

	nav1 := strings.Join([]string{
		navItem("Calendar", "1", m.screen == scrCalendar),
		navItem("Puzzle", "2", m.screen == scrPuzzle),
		navItem("Benchmarks", "3", m.screen == scrBench),
		navItem("Log", "4", m.screen == scrLog),
	}, " ")
	stars := sGold.Render(fmt.Sprintf("%d*", m.totalStars()))
	left1 := pad + sTitle.Render(title) + "  " + nav1
	line1 := left1
	if gap := m.w - lipgloss.Width(left1) - lipgloss.Width(stars) - margin; gap > 0 {
		line1 += strings.Repeat(" ", gap) + stars
	}

	art := yearArt(m.year)
	artPad := max(0, len(title)-lipgloss.Width(art))
	nav2 := strings.Join([]string{
		navItem("Readme", "R", false),
		navItem("Test year", "T", false),
		navItem("Bench year", "Y", false),
		sLink.Render("[") + sHover.Render("tab") + sLink.Render(" ") + sEm.Render(m.curLang().Name) + sLink.Render("]"),
	}, " ")
	line2 := pad + strings.Repeat(" ", artPad) + sTitle.Render(art) + "  " + nav2

	return truncate(line1, m.w) + "\n" + truncate(line2, m.w) + "\n"
}

func (m model) viewFooter() string {
	pad := strings.Repeat(" ", margin)
	var left string
	switch {
	case m.task != "":
		el := time.Since(m.taskStart).Round(time.Second)
		left = m.spin.View() + " " + sEm.Render(m.task) + sQuiet.Render(fmt.Sprintf(" · %s · ", el)) +
			sHover.Render("x") + sQuiet.Render(" cancel")
	case m.status != "" && m.statusErr:
		left = sError.Render(m.status)
	case m.status != "":
		left = sGold.Render(m.status)
	}

	var hints []string
	switch m.screen {
	case scrCalendar, scrBench:
		hints = []string{"↑↓ day", "←→ year", "enter open"}
	case scrPuzzle:
		hints = []string{"↑↓ scroll", "←→ day", "esc back"}
	case scrLog:
		hints = []string{"↑↓ scroll", "c clear", "esc back"}
	}
	hints = append(hints, "? help", "q quit")
	right := sQuiet.Render(strings.Join(hints, " · "))

	line := pad + left
	if gap := m.w - lipgloss.Width(line) - lipgloss.Width(right) - margin; gap > 1 {
		line += strings.Repeat(" ", gap) + right
	}
	return truncate(line, m.w)
}

// --- calendar ---------------------------------------------------------------

func starsFor(n int, unlocked bool) string {
	switch {
	case n >= 2:
		return sGoldBold.Render("**")
	case n == 1:
		return sGoldBold.Render("*") + sDim.Render("*")
	case unlocked:
		return sDim.Render("**")
	}
	return "  "
}

// fastest returns the language with the lowest combined part A+B time.
func fastest(d DayInfo) (*config.Language, float64) {
	var best *config.Language
	bestT := 0.0
	for _, l := range d.Langs {
		if l.Bench == nil {
			continue
		}
		t := l.Bench.PartA.Time + l.Bench.PartB.Time
		if best == nil || t < bestT {
			best, bestT = l.Lang, t
		}
	}
	return best, bestT
}

func (m model) calendarRow(i int, d DayInfo, titleW int) string {
	selected := i == m.cur
	unlocked := d.Unlocked(m.now)

	marker := "  "
	num := sQuiet.Render(fmt.Sprintf("%2d", d.Day))
	if selected {
		marker = sHover.Render("> ")
		num = sEm.Render(fmt.Sprintf("%2d", d.Day))
	}

	var title string
	switch {
	case !unlocked:
		title = sDim.Render("unlocks in " + countdown(d.UnlockAt.Sub(m.now)))
	case !d.HasPuzzle:
		title = sQuiet.Render("not downloaded")
	case selected:
		title = sHover.Render(d.Title)
	default:
		title = sLink.Render(d.Title)
	}
	title = padRight(truncate(title, titleW), titleW)

	var langs []string
	for _, l := range d.Langs {
		name := l.Lang.Name
		switch {
		case l.HasSolution && selected:
			langs = append(langs, sHover.Render(name))
		case l.HasSolution:
			langs = append(langs, sLink.Render(name))
		default:
			langs = append(langs, sDim.Render(name))
		}
	}

	bench := ""
	if lang, t := fastest(d); lang != nil {
		bench = sQuiet.Render(fmt.Sprintf("%9s ", benchmark.FormatTime(t))) + sQuiet.Render(lang.Name)
	}

	return marker + num + "  " + starsFor(d.Stars, unlocked) + "  " + title + "  " +
		strings.Join(langs, " ") + "   " + bench
}

func (m model) viewCalendar() string {
	inner := m.innerWidth()
	listW := inner
	if m.showSidebar() {
		listW = inner - sidebarWidth - 3
	}

	langW := 0
	for _, l := range m.langs {
		langW += lipgloss.Width(l.Name) + 1
	}
	titleW := min(max(listW-2-2-2-2-2-langW-3-16, 12), 40)

	rows := make([]string, len(m.days))
	for i, d := range m.days {
		rows[i] = truncate(m.calendarRow(i, d, titleW), listW)
	}

	// Per-language progress line, like the README stats.
	var stats []string
	for _, l := range m.langs {
		n := 0
		for _, d := range m.days {
			for _, ls := range d.Langs {
				if ls.Lang.Key == l.Key && ls.HasSolution {
					n++
				}
			}
		}
		stats = append(stats, sLink.Render(l.Name)+sQuiet.Render(fmt.Sprintf(" %d/%d", n, len(m.days))))
	}
	summary := sQuiet.Render("Solutions: ") + strings.Join(stats, sQuiet.Render(" · ")) +
		sQuiet.Render("   Stars: ") + sGold.Render(fmt.Sprintf("%d", m.totalStars())) +
		sQuiet.Render(fmt.Sprintf("/%d", 2*len(m.days)))

	avail := m.bodyHeight() - 2
	list := windowLines(rows, m.cur, avail)
	left := strings.Join(list, "\n") + "\n\n" + truncate(summary, listW)

	if !m.showSidebar() {
		return left
	}
	left = lipgloss.NewStyle().Width(listW).Render(left)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, "   ", m.viewDayPanel(m.day(), m.bodyHeight()))
}

// windowLines returns at most h lines, scrolled so that cursor is visible.
func windowLines(lines []string, cursor, h int) []string {
	if h <= 0 || len(lines) <= h {
		return lines
	}
	start := min(max(cursor-h/2, 0), len(lines)-h)
	return lines[start : start+h]
}

// --- day sidebar ------------------------------------------------------------

func (m model) viewDayPanel(d DayInfo, h int) string {
	var b []string
	head := fmt.Sprintf("Day %d", d.Day)
	b = append(b, section(head))
	if d.Title != "" {
		b = append(b, truncate(sLink.Render(d.Title), sidebarWidth)+"  "+starsFor(d.Stars, true))
	} else if !d.Unlocked(m.now) {
		b = append(b, sDim.Render("unlocks in "+countdown(d.UnlockAt.Sub(m.now))))
	}
	b = append(b, "")

	b = append(b, section("Solutions"))
	b = append(b, sQuiet.Render(fmt.Sprintf("  %-7s %-2s %10s %10s", "", "", "part 1", "part 2")))
	bestA, bestB := bestParts(d)
	for i, l := range d.Langs {
		marker := "  "
		name := sText.Render(fmt.Sprintf("%-7s", l.Lang.Name))
		if i == m.lang {
			marker = sHover.Render("> ")
			name = sHover.Render(fmt.Sprintf("%-7s", l.Lang.Name))
		}
		mark := sDim.Render("· ")
		if l.HasSolution {
			mark = sSuccess.Render("✓ ")
		}
		a, bb := sDim.Render(fmt.Sprintf("%10s", "—")), sDim.Render(fmt.Sprintf("%10s", "—"))
		if l.Bench != nil {
			a = timeCell(l.Bench.PartA.Time, bestA)
			bb = timeCell(l.Bench.PartB.Time, bestB)
		}
		b = append(b, marker+name+" "+mark+" "+a+" "+bb)
	}
	b = append(b, "")

	b = append(b, section("Files"))
	b = append(b, fileRow("input", d.HasInput), fileRow("puzzle", d.HasPuzzle), fileRow("examples", d.HasExamples))
	b = append(b, "")

	b = append(b, section("Actions"))
	act := func(k, label string) string {
		return padRight(sLink.Render("[")+sHover.Render(k)+sLink.Render("] "+label), 13)
	}
	b = append(b,
		act("s", "start")+act("g", "scaffold")+act("G", "all"),
		act("d", "download")+act("r", "run")+act("t", "test"),
		act("w", "watch")+act("b", "bench")+act("B", "all"),
		act("e", "end")+act("o", "open"),
	)

	return lipgloss.NewStyle().Width(sidebarWidth).MaxHeight(h).Render(strings.Join(b, "\n"))
}

func fileRow(name string, ok bool) string {
	mark := sDim.Render("✗")
	if ok {
		mark = sSuccess.Render("✓")
	}
	return "  " + sText.Render(fmt.Sprintf("%-10s", name)) + mark
}

func bestParts(d DayInfo) (a, b float64) {
	for _, l := range d.Langs {
		if l.Bench == nil {
			continue
		}
		if a == 0 || (l.Bench.PartA.Time > 0 && l.Bench.PartA.Time < a) {
			a = l.Bench.PartA.Time
		}
		if b == 0 || (l.Bench.PartB.Time > 0 && l.Bench.PartB.Time < b) {
			b = l.Bench.PartB.Time
		}
	}
	return a, b
}

// timeCell renders a benchmark time, gold when it's the fastest of the row.
func timeCell(t, best float64) string {
	if t <= 0 {
		return sDim.Render(fmt.Sprintf("%10s", "—"))
	}
	s := fmt.Sprintf("%10s", benchmark.FormatTime(t))
	if t == best {
		return sGold.Render(s)
	}
	return sText.Render(s)
}

// --- puzzle -----------------------------------------------------------------

func (m model) viewPuzzle() string {
	left := m.puzzle.View()
	if !m.showSidebar() {
		return left
	}
	left = lipgloss.NewStyle().Width(m.puzzle.Width).Render(left)
	sep := sDim.Render(strings.TrimSuffix(strings.Repeat("│\n", m.bodyHeight()), "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, left, " ", sep, " ", m.viewDayPanel(m.day(), m.bodyHeight()))
}

// --- benchmarks -------------------------------------------------------------

func (m model) viewBench() string {
	const cell = 10
	inner := m.innerWidth()
	titleW := min(max(inner-2-4-len(m.langs)*(2*cell+3), 10), 30)

	var head1, head2 strings.Builder
	head1.WriteString(strings.Repeat(" ", 2+4+titleW))
	head2.WriteString(sQuiet.Render(padRight("  Day", 6) + padRight("", titleW)))
	for _, l := range m.langs {
		head1.WriteString(sDim.Render(" │ ") + sEm.Render(lipgloss.PlaceHorizontal(2*cell+1, lipgloss.Center, l.Name)))
		head2.WriteString(sDim.Render(" │ ") + sQuiet.Render(fmt.Sprintf("%*s %*s", cell, "part 1", cell, "part 2")))
	}

	rows := make([]string, 0, len(m.days))
	totals := make([][2]float64, len(m.langs))
	counts := make([]int, len(m.langs))
	for i, d := range m.days {
		selected := i == m.cur
		marker := "  "
		num := sQuiet.Render(fmt.Sprintf("%2d  ", d.Day))
		title := sLink.Render(d.Title)
		if d.Title == "" {
			title = sDim.Render("—")
		}
		if selected {
			marker = sHover.Render("> ")
			num = sEm.Render(fmt.Sprintf("%2d  ", d.Day))
			if d.Title != "" {
				title = sHover.Render(d.Title)
			}
		}
		row := marker + num + padRight(truncate(title, titleW), titleW)
		bestA, bestB := bestParts(d)
		for li, l := range d.Langs {
			a, b := sDim.Render(fmt.Sprintf("%*s", cell, "—")), sDim.Render(fmt.Sprintf("%*s", cell, "—"))
			if l.Bench != nil {
				a, b = timeCell(l.Bench.PartA.Time, bestA), timeCell(l.Bench.PartB.Time, bestB)
				totals[li][0] += l.Bench.PartA.Time
				totals[li][1] += l.Bench.PartB.Time
				counts[li]++
			}
			row += sDim.Render(" │ ") + a + " " + b
		}
		rows = append(rows, truncate(row, inner))
	}

	foot := sQuiet.Render(padRight("  Σ", 6) + padRight(" total (benchmarked days)", titleW))
	for li := range m.langs {
		a, b := sDim.Render(fmt.Sprintf("%*s", cell, "—")), sDim.Render(fmt.Sprintf("%*s", cell, "—"))
		if counts[li] > 0 {
			a = sText.Render(fmt.Sprintf("%*s", cell, benchmark.FormatTime(totals[li][0])))
			b = sText.Render(fmt.Sprintf("%*s", cell, benchmark.FormatTime(totals[li][1])))
		}
		foot += sDim.Render(" │ ") + a + " " + b
	}

	avail := m.bodyHeight() - 5
	out := []string{truncate(head1.String(), inner), truncate(head2.String(), inner), sDim.Render(strings.Repeat("─", inner))}
	out = append(out, windowLines(rows, m.cur, avail)...)
	out = append(out, sDim.Render(strings.Repeat("─", inner)), truncate(foot, inner))
	return strings.Join(out, "\n")
}

// --- log pane ---------------------------------------------------------------

func (m model) viewLogPane(h int) string {
	label := " Log "
	if m.task == "" {
		label += "· L hide · 4 full "
	} else {
		label += "· 4 full "
	}
	ruleW := max(0, m.w-2*margin-lipgloss.Width(label)-3)
	pad := strings.Repeat(" ", margin)
	head := pad + sDim.Render("───") + sQuiet.Render(label) + sDim.Render(strings.Repeat("─", ruleW))

	lines := m.logLines
	if n := h - 1; len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	out := []string{head}
	for _, l := range lines {
		out = append(out, pad+truncate(l, m.innerWidth()))
	}
	for len(out) < h {
		out = append(out, "")
	}
	return strings.Join(out, "\n")
}

// --- dialogs ----------------------------------------------------------------

func (m model) center(s string) string {
	return lipgloss.Place(m.innerWidth(), m.bodyHeight(), lipgloss.Center, lipgloss.Center, s)
}

func (m model) viewConfirm() string {
	body := sEm.Render(m.confirm.prompt) + "\n\n" +
		sLink.Render("[") + sHover.Render("y") + sLink.Render("] yes") + "   " +
		sLink.Render("[") + sHover.Render("n") + sLink.Render("] no")
	return m.center(sDialog.Render(body))
}

func (m model) viewHelp() string {
	k := func(key, desc string) string {
		return sHover.Render(fmt.Sprintf("%-11s", key)) + sText.Render(desc)
	}
	col1 := strings.Join([]string{
		section("Navigation"),
		k("1 2 3 4", "calendar · puzzle · benchmarks · log"),
		k("↑↓ / j k", "select day (scroll on puzzle/log)"),
		k("←→ / [ ]", "change year (day on puzzle)"),
		k("enter", "open puzzle"),
		k("esc", "back / hide log"),
		k("tab", "next language (shift+tab prev)"),
		k("L", "toggle log pane"),
		k("ctrl+r", "reload from disk"),
		"",
		section("Year"),
		k("R", "generate README.md + BENCHMARKS.md"),
		k("T", "test whole year (current language)"),
		k("Y", "benchmark whole year"),
	}, "\n")
	col2 := strings.Join([]string{
		section("Day"),
		k("s", "start: download + scaffold"),
		k("d", "download input + description"),
		k("g / G", "scaffold language / all languages"),
		k("r", "run solution"),
		k("t", "run tests"),
		k("w", "watch tests (x stops)"),
		k("b / B", "benchmark language / all languages"),
		k("e", "end: bench, docs, commit"),
		k("o", "open puzzle in browser"),
		"",
		section("Tasks"),
		k("x", "cancel running task"),
		k("ctrl+c", "cancel task, or quit"),
		k("q", "quit"),
	}, "\n")
	box := lipgloss.JoinHorizontal(lipgloss.Top, col1, "     ", col2)
	return m.center(sDialog.Render(box) + "\n" + sQuiet.Render("press any key to close"))
}
