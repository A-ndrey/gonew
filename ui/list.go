package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type List struct {
	options  []string
	selected int
}

func NewList(options []string) *List {
	return &List{options: options}
}

func (l *List) Update(msg tea.KeyMsg) {
	switch msg.String() {
	case "k", "up":
		l.selected = max(l.selected-1, 0)
	case "j", "down":
		l.selected = min(l.selected+1, len(l.options)-1)
	}
}

func (l *List) View() string {
	var sb strings.Builder
	for i, name := range l.options {
		mark := " "
		if i == l.selected {
			mark = "x"
		}
		sb.WriteString(fmt.Sprintf("[%s] %s\n", mark, name))
	}

	return sb.String()
}

func (l *List) Selected() string {
	return l.options[l.selected]
}
