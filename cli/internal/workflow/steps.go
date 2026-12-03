package workflow

import (
	"github.com/shrumpf/advent-of-code/cli/internal/aoc"
	"github.com/shrumpf/advent-of-code/cli/internal/benchmark"
	"github.com/shrumpf/advent-of-code/cli/internal/config"
	"github.com/shrumpf/advent-of-code/cli/internal/generator"
	"github.com/shrumpf/advent-of-code/cli/internal/readme"
)

// Options lets callers (CLI or TUI) customise interactive parts of a workflow.
type Options struct {
	// ConfirmOverwrite overrides the generator's overwrite prompt when set.
	ConfirmOverwrite func(path string) bool
}

// Start downloads input + description and scaffolds templates for lang.
// Individual step failures are reported as warnings; the workflow keeps going.
func Start(year, day int, lang string, opts Options) {
	cfg := config.Get()
	cfg.Printf("Starting day %d of %d for %s...\n\n", day, year, lang)

	cfg.Printf("📥 Downloading input...\n")
	downloader, err := aoc.NewDownloader()
	if err != nil {
		cfg.Printf("   Warning: %v\n", err)
	} else if err := downloader.DownloadInput(year, day); err != nil {
		cfg.Printf("   Warning: %v\n", err)
	}

	cfg.Printf("\n📄 Downloading puzzle description...\n")
	if downloader != nil {
		if err := downloader.DownloadMarkdown(year, day); err != nil {
			cfg.Printf("   Warning: %v\n", err)
		}
	}

	cfg.Printf("\n🔧 Generating %s templates...\n", lang)
	gen := generator.NewGenerator()
	if opts.ConfirmOverwrite != nil {
		gen.ConfirmOverwrite = opts.ConfirmOverwrite
	}
	results, err := gen.Generate(lang, year, day)
	if err != nil {
		cfg.Printf("   Warning: %v\n", err)
	} else {
		generator.PrintResults(results)
	}

	cfg.Printf("\n✅ Ready to solve day %d of %d!\n", day, year)
}

// GenerateDocs regenerates BENCHMARKS.md and README.md.
func GenerateDocs() {
	cfg := config.Get()
	gen := readme.NewGenerator()

	benchPath, err := gen.GenerateBenchmarks()
	if err != nil {
		cfg.Printf("   Warning: failed to generate BENCHMARKS.md: %v\n", err)
	} else if benchPath != "" {
		cfg.Printf("   ✓ Generated %s\n", benchPath)
	} else {
		cfg.Printf("   ⊘ No benchmarks found, BENCHMARKS.md not written\n")
	}

	readmePath, err := gen.GenerateReadme()
	if err != nil {
		cfg.Printf("   Warning: failed to generate README.md: %v\n", err)
	} else {
		cfg.Printf("   ✓ Generated %s\n", readmePath)
	}
}

// End refreshes the description, benchmarks all languages, regenerates docs and commits.
func End(year, day int) {
	cfg := config.Get()
	cfg.Printf("Finishing day %d of %d...\n\n", day, year)

	cfg.Printf("📄 Updating puzzle description...\n")
	downloader, err := aoc.NewDownloader()
	if err != nil {
		cfg.Printf("   Warning: %v\n", err)
	} else if err := downloader.DownloadMarkdown(year, day); err != nil {
		cfg.Printf("   Warning: %v\n", err)
	}

	cfg.Printf("\n⏱️  Running benchmarks...\n")
	if err := benchmark.NewRunner().RunAll(year, day); err != nil {
		cfg.Printf("   Warning: %v\n", err)
	}

	cfg.Printf("\n📝 Generating documentation...\n")
	GenerateDocs()

	cfg.Printf("\n🧭 Committing changes...\n")
	if result, err := NewCommitter().Commit(year, day); err != nil {
		cfg.Printf("   Warning: %v\n", err)
	} else {
		cfg.Printf("   ✓ Inputs commit: %s\n", result.InputsMessage)
		cfg.Printf("   ✓ Root commit: %s\n", result.RootMessage)
	}

	cfg.Printf("\n✅ Day %d of %d complete!\n", day, year)
}
