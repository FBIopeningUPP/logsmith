package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/FBIopeningUPP/logsmith/internal/tui"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logsmith:", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-h", "--help", "help":
			fmt.Println(usage)
			return
		case "-v", "--version", "version":
			fmt.Println("logsmith 0.1.0")
			return
		default:
			fmt.Fprintf(os.Stderr, "logsmith: unknown command %q\n\n%s\n", os.Args[1], usage)
			os.Exit(2)
		}
	}

	p := tea.NewProgram(tui.New(root), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "logsmith:", err)
		os.Exit(1)
	}
}

const usage = `logsmith - keep a build journal inside your git repo

usage:
  logsmith            open the app
  logsmith --version  print version

The app reads JOURNAL.md in the current directory and never writes entries for you.
`
