package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lpmurray16/terminull/internal/ui"
)

func main() {
	start := ""
	if len(os.Args) > 1 {
		start = os.Args[1]
	}

	model, err := ui.New(start)
	if err != nil {
		fmt.Fprintf(os.Stderr, "terminull: %v\n", err)
		os.Exit(1)
	}

	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "terminull: %v\n", err)
		os.Exit(1)
	}
}
