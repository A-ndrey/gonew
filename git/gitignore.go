package git

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/A-ndrey/gonew/config"
	"github.com/A-ndrey/gonew/ui"
)

const apiURL = "https://www.toptal.com/developers/gitignore/api/"

var client = http.Client{
	Timeout: 30 * time.Second,
}

type Model struct {
	*config.Gitignore
	*ui.Viewer
	availableTypes []string
	textInput      textinput.Model
	errs           []error
}

func NewModel(cfg *config.Gitignore) *Model {
	m := Model{
		Gitignore: cfg,
		textInput: textinput.New(),
	}

	m.textInput.Focus()

	gitignoreTypes, err := ListGitignoreTypes()
	if err != nil {
		m.errs = append(m.errs, fmt.Errorf("list gitignore types: %w", err))
		m.Exclude()
	}
	m.availableTypes = gitignoreTypes
	m.textInput.SetSuggestions(gitignoreTypes)
	m.textInput.ShowSuggestions = true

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
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		m.textInput, cmd = m.textInput.Update(msg)

		switch msg.Type {
		case tea.KeyEnter:
			val := m.textInputValue()
			if len(val) > 0 {
				m.Types = append(m.Types, val)
			}
			m.textInput.Reset()
		}
	}

	return m, cmd
}

func (m *Model) titleView() string {
	return fmt.Sprintf(".gitignore [%s]:", strings.Join(m.Types, ","))
}

func (m *Model) interactiveView() string {
	return m.textInput.View()
}

func (m *Model) Done() {
	m.textInput.Blur()
	m.Gitignore.Done()
}

func (m *Model) Exclude() {
	m.textInput.Blur()
	m.Gitignore.Exclude()
}

func (m *Model) Err() error {
	return errors.Join(m.errs...)
}

func ListGitignoreTypes() ([]string, error) {
	resp, err := client.Get(apiURL + "list")
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	types := strings.FieldsFunc(string(b), func(r rune) bool {
		return r == ',' || r == '\n'
	})
	sort.Strings(types)

	return types, nil
}

func (m *Model) textInputValue() string {
	return strings.ToLower(strings.TrimSpace(m.textInput.Value()))
}
