package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	xansi "github.com/charmbracelet/x/ansi"

	"github.com/shrumpf/advent-of-code/cli/internal/aoc"
	"github.com/shrumpf/advent-of-code/cli/internal/benchmark"
	"github.com/shrumpf/advent-of-code/cli/internal/config"
	"github.com/shrumpf/advent-of-code/cli/internal/generator"
	"github.com/shrumpf/advent-of-code/cli/internal/workflow"
)

type screen int

const (
	scrCalendar screen = iota
	scrPuzzle
	scrBench
	scrLog
)

const (
	maxLogLines  = 5000
	sidebarWidth = 40
	margin       = 2
)

// env holds things shared across model copies (Bubble Tea models are values).
type env struct {
	send  func(tea.Msg)
	lines *lineWriter
}

type model struct {
	env *env
	now time.Time

	w, h int

	year  int
	days  []DayInfo
	cur   int
	langs []*config.Language
	lang  int

	screen     screen
	prevScreen screen

	puzzle    viewport.Model
	puzzleKey string
	puzzleDay int
	renderer  *glamour.TermRenderer
	rendererW int

	logLines []string
	logView  viewport.Model
	logPane  bool

	task      string
	cancel    context.CancelFunc
	taskStart time.Time
	spin      spinner.Model

	confirm *confirmMsg
	help    bool

	status    string
	statusErr bool
}

func newModel(opts Options, e *env) model {
	now := time.Now()
	m := model{
		env:     e,
		now:     now,
		langs:   sortedLanguages(),
		puzzle:  viewport.New(80, 20),
		logView: viewport.New(80, 20),
		spin: spinner.New(spinner.WithSpinner(spinner.Spinner{
			Frames: []string{"·", "+", "*", "+"},
			FPS:    time.Second / 6,
		}), spinner.WithStyle(sGoldBold)),
	}

	m.year = opts.Year
	if m.year < FirstYear {
		m.year = defaultYear(now)
	}

	want := opts.Lang
	if want == "" {
		want = config.Get().DefaultLanguage
	}
	for i, l := range m.langs {
		if l.Key == want {
			m.lang = i
		}
	}

	m.days = loadYear(m.year)
	m.cur = m.initialDay(opts.Day)
	return m
}

// initialDay picks the requested day, today's puzzle, or the latest unlocked one.
func (m model) initialDay(requested int) int {
	n := len(m.days)
	if requested >= 1 && requested <= n {
		return requested - 1
	}
	last := 0
	for i, d := range m.days {
		if d.Unlocked(m.now) {
			last = i
		}
	}
	return last
}

func (m model) Init() tea.Cmd { return tick() }

// --- helpers ----------------------------------------------------------------

func (m model) day() DayInfo { return m.days[m.cur] }

func (m model) curLang() *config.Language {
	if len(m.langs) == 0 {
		return &config.Language{Key: "js", Name: "JS"}
	}
	return m.langs[m.lang]
}

func (m *model) setStatus(s string, isErr bool) {
	m.status, m.statusErr = s, isErr
}

func (m *model) appendLog(line string) {
	m.logLines = append(m.logLines, line)
	if len(m.logLines) > maxLogLines {
		m.logLines = m.logLines[len(m.logLines)-maxLogLines:]
	}
	atBottom := m.logView.AtBottom()
	m.logView.SetContent(strings.Join(m.logLines, "\n"))
	if atBottom {
		m.logView.GotoBottom()
	}
}

func (m *model) reload() {
	m.days = loadYear(m.year)
	if m.cur >= len(m.days) {
		m.cur = len(m.days) - 1
	}
	m.puzzleKey = ""
}

func (m *model) setYear(y int) {
	maxYear := max(config.LatestYear, defaultYear(m.now))
	if y < FirstYear || y > maxYear {
		return
	}
	m.year = y
	m.days = loadYear(y)
	if m.cur >= len(m.days) {
		m.cur = len(m.days) - 1
	}
	m.puzzleKey = ""
}

// confirmOverwrite is handed to the generator; it blocks the task goroutine
// until the user answers the dialog.
func (m model) confirmOverwrite(path string) bool {
	reply := make(chan bool, 1)
	rel, err := filepath.Rel(config.Get().ProjectRoot, path)
	if err != nil {
		rel = path
	}
	m.env.send(confirmMsg{prompt: "Overwrite " + rel + "?", reply: reply})
	return <-reply
}

// --- layout -----------------------------------------------------------------

func (m model) innerWidth() int { return max(20, m.w-2*margin) }

func (m model) logPaneHeight() int {
	if !m.logPane || m.screen == scrLog {
		return 0
	}
	return min(max(m.h/3, 6), 14)
}

func (m model) bodyHeight() int {
	return max(3, m.h-3-1-m.logPaneHeight()) // header(2)+blank, footer
}

func (m model) showSidebar() bool { return m.innerWidth() >= 100 }

func (m *model) resize() {
	bh := m.bodyHeight()
	pw := m.innerWidth()
	if m.showSidebar() {
		pw -= sidebarWidth + 3
	}
	m.puzzle.Width, m.puzzle.Height = pw, bh
	m.logView.Width, m.logView.Height = m.innerWidth(), bh
	m.logView.SetContent(strings.Join(m.logLines, "\n"))
}

// refreshPuzzle (re)renders the puzzle markdown when the day, width or file changed.
func (m *model) refreshPuzzle() {
	d := m.day()
	path := filepath.Join(config.Get().InputPath(d.Year, d.Day), "README.md")
	var mod time.Time
	if info, err := os.Stat(path); err == nil {
		mod = info.ModTime()
	}
	key := fmt.Sprintf("%d/%d/%d/%d", d.Year, d.Day, m.puzzle.Width, mod.UnixNano())
	if key == m.puzzleKey {
		return
	}
	m.puzzleKey = key
	sameDay := m.puzzleDay == d.Year*100+d.Day
	m.puzzleDay = d.Year*100 + d.Day

	var content string
	switch {
	case !d.Unlocked(m.now):
		content = "\n" + sQuiet.Render(fmt.Sprintf("Day %d unlocks in %s.", d.Day, countdown(d.UnlockAt.Sub(m.now))))
	case !d.HasPuzzle:
		content = "\n" + sText.Render("The puzzle description hasn't been downloaded yet.") + "\n\n" +
			sText.Render("Press ") + sHover.Render("d") + sText.Render(" to download it, or ") +
			sHover.Render("s") + sText.Render(" to start the day.")
	default:
		raw, _ := os.ReadFile(path)
		if m.renderer == nil || m.rendererW != m.puzzle.Width {
			r, err := glamour.NewTermRenderer(
				glamour.WithStyles(puzzleStyle()),
				glamour.WithWordWrap(max(20, m.puzzle.Width-1)),
			)
			if err == nil {
				m.renderer, m.rendererW = r, m.puzzle.Width
			}
		}
		content = string(raw)
		if m.renderer != nil {
			if out, err := m.renderer.Render(content); err == nil {
				content = strings.Trim(out, "\n")
			}
		}
	}
	m.puzzle.SetContent(content)
	if !sameDay {
		m.puzzle.GotoTop()
	}
}

func countdown(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Round(time.Second)
	days := int(d.Hours()) / 24
	h := int(d.Hours()) % 24
	mm := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %02d:%02d:%02d", days, h, mm, s)
	}
	return fmt.Sprintf("%02d:%02d:%02d", h, mm, s)
}

// --- tasks ------------------------------------------------------------------

func (m model) start(name string, fn taskFunc) (model, tea.Cmd) {
	if m.task != "" {
		m.setStatus(fmt.Sprintf("Still busy with %q (x to cancel)", m.task), true)
		return m, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.task, m.cancel, m.taskStart = name, cancel, time.Now()
	m.logPane = true
	if len(m.logLines) > 0 {
		m.appendLog("")
	}
	m.appendLog(section(name))
	m.setStatus("", false)
	m.resize()
	return m, tea.Batch(runTask(ctx, name, fn, m.env.lines.Flush), m.spin.Tick)
}

func (m model) requireUnlocked() bool {
	return m.day().Unlocked(m.now)
}

func (m model) dayAction(key string) (model, tea.Cmd, bool) {
	d := m.day()
	lang := m.curLang()
	y, dd := d.Year, d.Day
	pad := fmt.Sprintf("%02d", dd)
	tag := fmt.Sprintf("%d/%s", y, pad)

	locked := func() (model, tea.Cmd, bool) {
		m.setStatus(fmt.Sprintf("Day %d is still locked (unlocks in %s)", dd, countdown(d.UnlockAt.Sub(m.now))), true)
		return m, nil, true
	}

	switch key {
	case "s":
		if !m.requireUnlocked() {
			return locked()
		}
		mm, cmd := m.start("start "+lang.Name+" "+tag, func(ctx context.Context) error {
			workflow.Start(y, dd, lang.Key, workflow.Options{ConfirmOverwrite: m.confirmOverwrite})
			return nil
		})
		return mm, cmd, true

	case "g", "G":
		keys := []string{lang.Key}
		name := "scaffold " + lang.Name + " " + tag
		if key == "G" {
			keys = keys[:0]
			for _, l := range m.langs {
				keys = append(keys, l.Key)
			}
			name = "scaffold all languages " + tag
		}
		mm, cmd := m.start(name, func(ctx context.Context) error {
			gen := generator.NewGenerator()
			gen.ConfirmOverwrite = m.confirmOverwrite
			var firstErr error
			for _, k := range keys {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				config.Get().Printf("%s templates:\n", k)
				results, err := gen.Generate(k, y, dd)
				if err != nil {
					config.Get().Printf("  ✗ %v\n", err)
					if firstErr == nil {
						firstErr = err
					}
					continue
				}
				generator.PrintResults(results)
			}
			return firstErr
		})
		return mm, cmd, true

	case "d":
		if !m.requireUnlocked() {
			return locked()
		}
		mm, cmd := m.start("download "+tag, func(ctx context.Context) error {
			dl, err := aoc.NewDownloader()
			if err != nil {
				return err
			}
			return dl.DownloadAll(y, dd)
		})
		return mm, cmd, true

	case "r":
		mm, cmd := m.start("run "+lang.Name+" "+tag, func(ctx context.Context) error {
			return just(ctx, "run", lang.Key, pad, fmt.Sprint(y))
		})
		return mm, cmd, true

	case "t":
		mm, cmd := m.start("test "+lang.Name+" "+tag, func(ctx context.Context) error {
			return just(ctx, "test", lang.Key, pad, fmt.Sprint(y))
		})
		return mm, cmd, true

	case "w":
		mm, cmd := m.start("watch tests "+lang.Name+" "+tag, func(ctx context.Context) error {
			err := just(ctx, "test-watch", lang.Key, pad, fmt.Sprint(y))
			if ctx.Err() != nil {
				return context.Canceled // stopping the watcher is the normal way out
			}
			return err
		})
		return mm, cmd, true

	case "b":
		mm, cmd := m.start("bench "+lang.Name+" "+tag, func(ctx context.Context) error {
			return benchmark.NewRunner().WithContext(ctx).Run(lang.Key, y, dd)
		})
		return mm, cmd, true

	case "B":
		mm, cmd := m.start("bench all languages "+tag, func(ctx context.Context) error {
			return benchmark.NewRunner().WithContext(ctx).RunAll(y, dd)
		})
		return mm, cmd, true

	case "e":
		if m.task != "" {
			m.setStatus(fmt.Sprintf("Still busy with %q (x to cancel)", m.task), true)
			return m, nil, true
		}
		m.confirm = &confirmMsg{
			prompt: fmt.Sprintf("Finish day %d? This benchmarks, regenerates docs\nand creates git commits (inputs + repo root).", dd),
			onYes: func() tea.Msg {
				return runEndMsg{}
			},
		}
		return m, nil, true

	case "o":
		url := fmt.Sprintf("https://adventofcode.com/%d/day/%d", y, dd)
		if err := openURL(url); err != nil {
			m.setStatus("Could not open browser: "+err.Error(), true)
		} else {
			m.setStatus("Opened "+url, false)
		}
		return m, nil, true
	}
	return m, nil, false
}

type runEndMsg struct{}

func (m model) globalAction(key string) (model, tea.Cmd, bool) {
	lang := m.curLang()
	y := m.year
	switch key {
	case "R":
		mm, cmd := m.start("generate README.md + BENCHMARKS.md", func(ctx context.Context) error {
			workflow.GenerateDocs()
			return nil
		})
		return mm, cmd, true
	case "T":
		mm, cmd := m.start(fmt.Sprintf("test %s %d", lang.Name, y), func(ctx context.Context) error {
			return just(ctx, "test-year", lang.Key, fmt.Sprint(y))
		})
		return mm, cmd, true
	case "Y":
		mm, cmd := m.start(fmt.Sprintf("bench %s %d", lang.Name, y), func(ctx context.Context) error {
			return benchmark.NewRunner().WithContext(ctx).RunYear(lang.Key, y)
		})
		return mm, cmd, true
	}
	return m, nil, false
}

// --- update -----------------------------------------------------------------

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.resize()
		if m.screen == scrPuzzle {
			m.refreshPuzzle()
		}
		return m, nil

	case tickMsg:
		prev := m.now
		m.now = time.Time(msg)
		// A puzzle just unlocked: refresh so the row stops counting down.
		for _, d := range m.days {
			if !d.Unlocked(prev) && d.Unlocked(m.now) {
				m.reload()
				break
			}
		}
		if m.screen == scrPuzzle && !m.day().Unlocked(m.now) {
			m.puzzleKey = ""
			m.refreshPuzzle()
		}
		return m, tick()

	case spinner.TickMsg:
		if m.task == "" {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case logLineMsg:
		m.appendLog(colorizeLog(string(msg)))
		return m, nil

	case taskDoneMsg:
		m.task, m.cancel = "", nil
		dur := msg.dur.Round(10 * time.Millisecond)
		switch {
		case msg.err == context.Canceled:
			m.appendLog(sQuiet.Render(fmt.Sprintf("⊘ %s cancelled after %s", msg.name, dur)))
			m.setStatus(msg.name+" cancelled", false)
		case msg.err != nil:
			m.appendLog(sError.Render(fmt.Sprintf("✗ %s failed after %s: %v", msg.name, dur, msg.err)))
			m.setStatus(msg.name+" failed: "+msg.err.Error(), true)
		default:
			m.appendLog(sGold.Render(fmt.Sprintf("✓ %s finished in %s", msg.name, dur)))
			m.setStatus(msg.name+" finished in "+dur.String(), false)
		}
		m.reload()
		if m.screen == scrPuzzle {
			m.refreshPuzzle()
		}
		return m, nil

	case confirmMsg:
		c := msg
		m.confirm = &c
		return m, nil

	case runEndMsg:
		d := m.day()
		y, dd := d.Year, d.Day
		mm, cmd := m.start(fmt.Sprintf("end day %d/%02d", y, dd), func(ctx context.Context) error {
			workflow.End(y, dd)
			return nil
		})
		return mm, cmd

	case tea.MouseMsg:
		var cmd tea.Cmd
		switch m.screen {
		case scrPuzzle:
			m.puzzle, cmd = m.puzzle.Update(msg)
		case scrLog:
			m.logView, cmd = m.logView.Update(msg)
		}
		return m, cmd

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m model) answerConfirm(yes bool) (model, tea.Cmd) {
	c := m.confirm
	m.confirm = nil
	if c.reply != nil {
		c.reply <- yes
	}
	if yes && c.onYes != nil {
		return m, c.onYes
	}
	return m, nil
}

func (m model) switchScreen(s screen) model {
	if s != scrLog {
		m.prevScreen = s
	}
	m.screen = s
	m.resize()
	if s == scrPuzzle {
		m.refreshPuzzle()
	}
	if s == scrLog {
		m.logView.GotoBottom()
	}
	return m
}

func (m model) moveDay(delta int) model {
	m.cur = min(max(m.cur+delta, 0), len(m.days)-1)
	if m.screen == scrPuzzle {
		m.refreshPuzzle()
	}
	return m
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.confirm != nil {
		switch key {
		case "y", "Y":
			return m.answerConfirm(true)
		case "n", "N", "esc", "enter", "q":
			return m.answerConfirm(false)
		case "ctrl+c":
			mm, _ := m.answerConfirm(false)
			return mm.quit()
		}
		return m, nil
	}

	if m.help {
		if key == "ctrl+c" {
			return m.quit()
		}
		m.help = false
		return m, nil
	}

	switch key {
	case "ctrl+c":
		if m.task != "" {
			m.cancel()
			m.setStatus("Cancelling "+m.task+"…", false)
			return m, nil
		}
		return m.quit()
	case "q":
		return m.quit()
	case "?":
		m.help = true
		return m, nil
	case "1":
		return m.switchScreen(scrCalendar), nil
	case "2":
		return m.switchScreen(scrPuzzle), nil
	case "3":
		return m.switchScreen(scrBench), nil
	case "4":
		return m.switchScreen(scrLog), nil
	case "tab":
		if len(m.langs) > 0 {
			m.lang = (m.lang + 1) % len(m.langs)
		}
		return m, nil
	case "shift+tab":
		if len(m.langs) > 0 {
			m.lang = (m.lang + len(m.langs) - 1) % len(m.langs)
		}
		return m, nil
	case "L":
		m.logPane = !m.logPane
		m.resize()
		if m.screen == scrPuzzle {
			m.refreshPuzzle()
		}
		return m, nil
	case "x":
		if m.task != "" {
			m.cancel()
			m.setStatus("Cancelling "+m.task+"…", false)
		}
		return m, nil
	case "[":
		m.setYear(m.year - 1)
		if m.screen == scrPuzzle {
			m.refreshPuzzle()
		}
		return m, nil
	case "]":
		m.setYear(m.year + 1)
		if m.screen == scrPuzzle {
			m.refreshPuzzle()
		}
		return m, nil
	case "ctrl+r":
		m.reload()
		if m.screen == scrPuzzle {
			m.refreshPuzzle()
		}
		m.setStatus("Reloaded", false)
		return m, nil
	}

	if mm, cmd, ok := m.globalAction(key); ok {
		return mm, cmd
	}

	switch m.screen {
	case scrCalendar, scrBench:
		switch key {
		case "up", "k":
			return m.moveDay(-1), nil
		case "down", "j":
			return m.moveDay(1), nil
		case "home":
			return m.moveDay(-len(m.days)), nil
		case "end":
			return m.moveDay(len(m.days)), nil
		case "left", "h":
			m.setYear(m.year - 1)
			return m, nil
		case "right", "l":
			m.setYear(m.year + 1)
			return m, nil
		case "enter", " ":
			return m.switchScreen(scrPuzzle), nil
		case "esc":
			if m.screen == scrBench {
				return m.switchScreen(scrCalendar), nil
			}
			if m.logPane && m.task == "" {
				m.logPane = false
				m.resize()
			}
			return m, nil
		}
		if mm, cmd, ok := m.dayAction(key); ok {
			return mm, cmd
		}

	case scrPuzzle:
		switch key {
		case "esc", "backspace":
			return m.switchScreen(scrCalendar), nil
		case "left", "h", "p":
			return m.moveDay(-1), nil
		case "right", "l", "n":
			return m.moveDay(1), nil
		}
		if mm, cmd, ok := m.dayAction(key); ok {
			return mm, cmd
		}
		var cmd tea.Cmd
		m.puzzle, cmd = m.puzzle.Update(msg)
		return m, cmd

	case scrLog:
		switch key {
		case "esc", "backspace":
			return m.switchScreen(m.prevScreen), nil
		case "c":
			if m.task == "" {
				m.logLines = nil
				m.logView.SetContent("")
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.logView, cmd = m.logView.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) quit() (tea.Model, tea.Cmd) {
	if m.cancel != nil {
		m.cancel()
	}
	return m, tea.Quit
}

// colorizeLog adds AoC-palette hints to plain subprocess output.
func colorizeLog(line string) string {
	l := strings.ToLower(line)
	switch {
	case strings.HasPrefix(line, "$ "):
		return sQuiet.Render(line)
	case strings.HasPrefix(line, "[DRY-RUN]"), strings.HasPrefix(line, "[INFO]"):
		return sSilver.Render(line)
	case strings.Contains(line, "✗"), strings.HasPrefix(l, "error"), strings.Contains(l, "warning"),
		strings.HasPrefix(l, "not ok"), strings.Contains(l, "failed"), strings.Contains(l, "panicked"):
		return sError.Render(line)
	case strings.Contains(line, "✓"), strings.Contains(line, "✔"), strings.HasPrefix(l, "ok "),
		strings.Contains(l, " passed"), strings.HasPrefix(l, "# pass"), strings.Contains(l, "test result: ok"):
		return sSuccess.Render(line)
	}
	return sText.Render(line)
}

// truncate cuts a styled line to width cells.
func truncate(s string, w int) string {
	return xansi.Truncate(s, w, "…")
}

// padRight pads a styled string to width cells.
func padRight(s string, w int) string {
	if gap := w - lipgloss.Width(s); gap > 0 {
		return s + strings.Repeat(" ", gap)
	}
	return s
}
