package tui

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shrumpf/advent-of-code/cli/internal/benchmark"
	"github.com/shrumpf/advent-of-code/cli/internal/config"
)

// FirstYear is the first Advent of Code event.
const FirstYear = 2015

// LangStatus is the state of one language's solution for a day.
type LangStatus struct {
	Lang        *config.Language
	HasSolution bool
	Bench       *benchmark.Result
}

// DayInfo is everything the TUI shows about a single puzzle day.
type DayInfo struct {
	Year, Day   int
	Title       string
	Stars       int
	UnlockAt    time.Time
	HasInput    bool
	HasPuzzle   bool
	HasExamples bool
	Langs       []LangStatus // same order as sortedLanguages()
}

// Unlocked reports whether the puzzle is already released.
func (d DayInfo) Unlocked(now time.Time) bool { return !now.Before(d.UnlockAt) }

// SolvedIn returns the languages that have a solution file.
func (d DayInfo) SolvedIn() []*config.Language {
	var out []*config.Language
	for _, l := range d.Langs {
		if l.HasSolution {
			out = append(out, l.Lang)
		}
	}
	return out
}

// daysInYear mirrors the readme generator: 25 days until 2024, 12 from 2025.
func daysInYear(year int) int {
	if year >= 2025 {
		return 12
	}
	return 25
}

// unlockTime is midnight US/Eastern (UTC-5), when AoC releases puzzles.
func unlockTime(year, day int) time.Time {
	return time.Date(year, time.December, day, 5, 0, 0, 0, time.UTC)
}

// defaultYear is the most recent event that has started.
func defaultYear(now time.Time) int {
	y := now.Year()
	if now.Before(unlockTime(y, 1)) {
		y--
	}
	return y
}

func sortedLanguages() []*config.Language {
	langs := config.GetLanguages()
	sort.Slice(langs, func(i, j int) bool { return langs[i].Key < langs[j].Key })
	return langs
}

func exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

// loadYear scans the repo for everything known about a year.
func loadYear(year int) []DayInfo {
	cfg := config.Get()
	langs := sortedLanguages()
	n := daysInYear(year)
	days := make([]DayInfo, 0, n)

	for day := 1; day <= n; day++ {
		d := DayInfo{Year: year, Day: day, UnlockAt: unlockTime(year, day)}

		inputDir := cfg.InputPath(year, day)
		d.HasInput = exists(filepath.Join(inputDir, fmt.Sprintf("%02d.input.txt", day)))
		readme := filepath.Join(inputDir, "README.md")
		if exists(readme) {
			d.HasPuzzle = true
			d.Title, d.Stars = readPuzzleMeta(readme)
		}
		if entries, err := os.ReadDir(cfg.ExamplesPath(year, day)); err == nil && len(entries) > 0 {
			d.HasExamples = true
		}

		for _, lang := range langs {
			ls := LangStatus{Lang: lang}
			ls.HasSolution = exists(lang.SolutionFile(cfg.ProjectRoot, year, day))
			if res, err := benchmark.LoadResult(benchmark.GetResultPath(cfg.ProjectRoot, year, day, lang.Key)); err == nil {
				ls.Bench = res
			}
			d.Langs = append(d.Langs, ls)
		}
		days = append(days, d)
	}
	return days
}

// readPuzzleMeta extracts the title from "## Day N: Title" and counts stars
// via the "Your puzzle answer was" lines AoC shows for each solved part.
func readPuzzleMeta(path string) (title string, stars int) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if title == "" && strings.HasPrefix(line, "#") {
			h := strings.TrimSpace(strings.TrimLeft(line, "# "))
			if _, after, ok := strings.Cut(h, ":"); ok {
				title = strings.TrimSpace(after)
			} else {
				title = h
			}
		}
		if strings.HasPrefix(line, "Your puzzle answer was") {
			stars++
		}
	}
	if stars > 2 {
		stars = 2
	}
	return title, stars
}
