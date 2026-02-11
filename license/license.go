package license

import (
	_ "embed"
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/A-ndrey/gonew/config"
	"github.com/A-ndrey/gonew/ui"
)

const (
	MITKey = iota
)

const (
	MIT = "MIT"
)

var names = []string{
	MITKey: MIT,
}

type Model struct {
	*config.License
	*ui.Viewer
	list *ui.List
	errs []error
}

func NewModel(cfg *config.License) *Model {
	m := Model{License: cfg, list: ui.NewList(names)}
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

func (m *Model) Done() {
	m.Kind = m.list.Selected()
	m.License.Done()
}

func (m *Model) Err() error {
	return errors.Join(m.errs...)
}

func (m *Model) titleView() string {
	return fmt.Sprintf("License: %s", m.Kind)
}

func (m *Model) interactiveView() string {
	return m.list.View()
}
