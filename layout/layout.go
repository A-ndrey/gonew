package layout

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/A-ndrey/gonew/config"
	"github.com/A-ndrey/gonew/ui"
)

const (
	Command           = "command"
	Package           = "package"
	CommandAndPackage = "command-and-package"
)

var names = []string{
	Command,
	Package,
	CommandAndPackage,
}

type Model struct {
	*config.Layout
	*ui.Viewer
	list *ui.List
	errs []error
}

func NewModel(cfg *config.Layout) *Model {
	m := Model{Layout: cfg, list: ui.NewList(names)}
	m.Viewer = ui.NewViewer(
		&cfg.Common,
		m.titleView,
		m.interactiveView,
	)

	return &m
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.list.Update(msg)
	}

	return m, nil
}

func (m *Model) titleView() string {
	return fmt.Sprintf("Layout: %s", m.Kind)
}

func (m *Model) interactiveView() string {
	return m.list.View()
}

func (m *Model) Done() {
	m.Kind = m.list.Selected()
	m.Layout.Done()
}

func (m *Model) Err() error {
	return errors.Join(m.errs...)
}
