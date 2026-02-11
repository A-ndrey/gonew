package buildtool

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/A-ndrey/gonew/config"
	"github.com/A-ndrey/gonew/ui"
)

const (
	TaskfileKey = iota
	MakefileKey
)

const (
	Taskfile = "taskfile"
	Makefile = "makefile"
)

var names = []string{
	TaskfileKey: Taskfile,
	MakefileKey: Makefile,
}

type Model struct {
	*config.BuildTool
	*ui.Viewer
	list *ui.List
	errs []error
}

func NewModel(cfg *config.BuildTool) *Model {
	m := Model{
		BuildTool: cfg,
		list:      ui.NewList(names),
	}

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
	return fmt.Sprintf("Buildtool: %s", m.Kind)
}

func (m *Model) interactiveView() string {
	return m.list.View()
}

func (m *Model) Done() {
	m.Kind = m.list.Selected()
	m.BuildTool.Done()
}

func (m *Model) Err() error {
	return errors.Join(m.errs...)
}
