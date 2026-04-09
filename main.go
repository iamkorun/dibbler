package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

var version = "0.1.0"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `dibbler %s — a TUI port hunter.

Usage: dibbler [flags]

Flags:
  -version    print version and exit

Keybindings:
  ↑/↓ or j/k   navigate
  /            filter (port number or process name)
  Esc          clear filter / cancel
  x            kill selected process (with y/N confirmation)
  p            toggle auto-refresh (every 2s)
  r            refresh now
  q, Ctrl+C    quit
`, version)
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("dibbler", version)
		return
	}

	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dibbler:", err)
		os.Exit(1)
	}
}
