package main

import (
	"os"

	bt "github.com/charmbracelet/bubbletea"
)

type model struct{}

func (m model) Init() bt.Cmd {
	return nil
}

func (m model) Update(msg bt.Msg) (bt.Model, bt.Cmd) {
	switch msg := msg.(type) {
	case bt.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, bt.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	return "" // tamamen boş ekran
}

func main() {
	p := bt.NewProgram(model{}, bt.WithAltScreen())
	_, err := p.Run()
	if err != nil {
		os.Exit(1)
	}
}
