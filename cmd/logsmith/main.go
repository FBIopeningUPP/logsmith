package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/FBIopeningUPP/logsmith/internal/journal"
	"github.com/FBIopeningUPP/logsmith/internal/tui"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logsmith:", err)
		os.Exit(1)
	}

	cmd, args := "", os.Args[1:]
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}

	switch cmd {
	case "", "ui":
		if err := runUI(root); err != nil {
			fmt.Fprintln(os.Stderr, "logsmith:", err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		fmt.Print(usage)
	case "-v", "--version", "version":
		fmt.Println("logsmith 0.1.0")
	case "check":
		os.Exit(runCheck(root, args))
	case "export":
		os.Exit(runExport(root))
	default:
		fmt.Fprintf(os.Stderr, "logsmith: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
}

func runUI(root string) error {
	p := tea.NewProgram(tui.New(root), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// runCheck prints every problem and returns the process exit code.
func runCheck(root string, args []string) int {
	strict := false
	for _, a := range args {
		if a == "--strict" {
			strict = true
		}
	}

	j, err := journal.Load(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "logsmith check:", err)
		return 2
	}

	probs := j.Problems()
	for _, p := range probs {
		fmt.Println(p.String())
	}
	if len(probs) == 0 {
		fmt.Println("logsmith check: ok")
		return 0
	}
	if strict {
		return 1
	}
	return 0
}

// runExport prints a plain-text summary of the journal, for a submission form.
func runExport(root string) int {
	j, err := journal.Load(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "logsmith export:", err)
		return 2
	}

	entries := j.Sorted()
	words, photos := 0, 0
	for _, e := range entries {
		words += e.Words
		photos += len(e.Photos)
	}

	fmt.Printf("# %s\n\n", j.Title)
	fmt.Printf("entries: %d\n", len(entries))
	if len(entries) > 0 {
		fmt.Printf("range:   %s to %s\n", entries[len(entries)-1].Date, entries[0].Date)
		fmt.Printf("latest:  %s\n", entries[0].Date)
	}
	fmt.Printf("words:   %d\n", words)
	fmt.Printf("photos:  %d\n", photos)

	probs := j.Problems()
	if len(probs) == 0 {
		fmt.Println("checks:  ok")
	} else {
		fmt.Printf("checks:  %d problem(s)\n", len(probs))
		for _, p := range probs {
			fmt.Printf("  - %s\n", p.String())
		}
	}

	if len(entries) > 0 {
		fmt.Printf("\n## Latest entry (%s)\n\n", entries[0].Date)
		fmt.Println(strings.Join(entries[0].Lines, "\n"))
	}
	return 0
}

const usage = `logsmith - keep a build journal inside your git repo

usage:
  logsmith                 open the app
  logsmith check [--strict]  print journal problems; --strict exits 1 when any
  logsmith export          print a summary for a submission form
  logsmith --version       print version

The app reads JOURNAL.md in the current directory and never writes entries for you.
`
