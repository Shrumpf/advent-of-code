// Package tui implements an interactive terminal UI styled after adventofcode.com.
package tui

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"

	"github.com/shrumpf/advent-of-code/cli/internal/config"
)

// Options configures the initial state of the TUI.
type Options struct {
	Year int
	Day  int
	Lang string
	// PaintBackground switches the terminal background to the AoC navy while
	// the TUI runs (OSC 11), restoring the terminal default on exit (OSC 111).
	PaintBackground bool
}

// Run starts the TUI and blocks until the user quits.
func Run(opts Options) error {
	if !term.IsTerminal(os.Stdout.Fd()) {
		return fmt.Errorf("the TUI needs an interactive terminal")
	}

	cfg := config.Get()
	e := &env{}
	m := newModel(opts, e)

	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	e.send = p.Send
	e.lines = &lineWriter{send: p.Send}

	// Route every config.Printf / subprocess output into the log pane while
	// the TUI owns the terminal.
	prevOut := cfg.Out
	cfg.Out = e.lines
	defer func() { cfg.Out = prevOut }()

	if opts.PaintBackground {
		fmt.Fprint(os.Stdout, "\x1b]11;"+hexBg+"\x07")
		defer fmt.Fprint(os.Stdout, "\x1b]111\x07")
	}

	_, err := p.Run()
	return err
}
