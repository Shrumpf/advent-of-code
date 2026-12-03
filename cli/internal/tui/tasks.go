package tui

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shrumpf/advent-of-code/cli/internal/config"
	"github.com/shrumpf/advent-of-code/cli/internal/shell"
)

// --- messages ---------------------------------------------------------------

type logLineMsg string

type taskDoneMsg struct {
	name string
	err  error
	dur  time.Duration
}

// confirmMsg asks the user a yes/no question. Background tasks block on reply;
// UI-initiated confirms use onYes instead.
type confirmMsg struct {
	prompt string
	reply  chan bool
	onYes  tea.Cmd
}

type tickMsg time.Time

// --- log writer -------------------------------------------------------------

// lineWriter turns arbitrary subprocess / logger output into clean log lines
// and forwards them to the running program.
type lineWriter struct {
	mu   sync.Mutex
	buf  []byte
	send func(tea.Msg)
}

var (
	ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[()][A-Za-z0-9]`)
)

func cleanLine(b []byte) string {
	s := ansiRe.ReplaceAllString(string(b), "")
	// Progress bars rewrite the line with \r; keep only the final state.
	if i := strings.LastIndex(strings.TrimRight(s, "\r"), "\r"); i >= 0 {
		s = s[i+1:]
	}
	s = strings.ReplaceAll(s, "\t", "    ")
	return strings.TrimRight(s, "\r ")
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := strings.IndexByte(string(w.buf), '\n')
		if i < 0 {
			break
		}
		w.send(logLineMsg(cleanLine(w.buf[:i])))
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func (w *lineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.buf) > 0 {
		w.send(logLineMsg(cleanLine(w.buf)))
		w.buf = nil
	}
}

// --- task plumbing ----------------------------------------------------------

// taskFunc is the body of a background job. Output goes through config.Printf
// (wired to the log pane) and subprocesses must honour ctx.
type taskFunc func(ctx context.Context) error

func runTask(ctx context.Context, name string, fn taskFunc, flush func()) tea.Cmd {
	return func() tea.Msg {
		start := time.Now()
		err := fn(ctx)
		if flush != nil {
			flush()
		}
		if ctx.Err() != nil && err != nil {
			err = context.Canceled
		}
		return taskDoneMsg{name: name, err: err, dur: time.Since(start)}
	}
}

// just runs a recipe from the root justfile, streaming output to the log.
func just(ctx context.Context, args ...string) error {
	cfg := config.Get()
	cfg.Printf("$ just %s\n", strings.Join(args, " "))
	if cfg.DryRun {
		cfg.LogDryRun("Would run: just %s", strings.Join(args, " "))
		return nil
	}
	cmd := shell.Command(ctx, cfg.ProjectRoot, "just", args...)
	cmd.Env = append(cmd.Env, "NO_COLOR=1", "CARGO_TERM_COLOR=never", "DOTNET_NOLOGO=1")
	cmd.Stdout = cfg.Writer()
	cmd.Stderr = cfg.Writer()
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return fmt.Errorf("exit status %d", exitErr.ExitCode())
	}
	return err
}

// openURL opens a page in the default browser.
func openURL(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}
