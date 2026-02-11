package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/A-ndrey/gonew/buildtool"
	"github.com/A-ndrey/gonew/config"
	"github.com/A-ndrey/gonew/git"
	"github.com/A-ndrey/gonew/layout"
	"github.com/A-ndrey/gonew/license"
)

var ErrCanceled = errors.New("canceled")

type ConfigModel interface {
	tea.Model
	Done()
	Exclude()
	Interactive() bool
	Err() error
}

type Generator interface {
	Generate(projectDir string) error
}

type model struct {
	projectDir string
	moduleName string
	config     *config.Config

	models      []ConfigModel
	activeModel int

	errs []error
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.errs = append(m.errs, ErrCanceled)
			return m, tea.Quit
		case tea.KeyCtrlE:
			m.activeSubmodel().Exclude()
		case tea.KeyCtrlK:
			m.activeSubmodel().Done()
		default:
			var updatedModel tea.Model
			updatedModel, cmd = m.models[m.activeModel].Update(msg)
			m.updateSubmodel(updatedModel.(ConfigModel))
		}
	}

	if m.activeSubmodel() == nil {
		cmd = tea.Quit
	}

	return m, cmd
}

func (m *model) View() (s string) {
	s = "Creating new Go project\n"
	for _, err := range m.errs {
		s += fmt.Sprintf("%s\n", err)
	}

	defer func() {
		if m.canceled() || m.activeSubmodel() == nil {
			return
		}
		s += "\n\n[ctrl+c] quit\t[ctrl+k] accept\t[ctrl+e] exclude\n"
	}()

	for i, mod := range m.models {
		if i > m.activeModel {
			break
		}
		s += mod.View() + "\n"
	}

	return s
}

func (m *model) makeProject() {

}

func (m *model) activeSubmodel() ConfigModel {
	for ; m.activeModel < len(m.models); m.activeModel++ {
		if m.models[m.activeModel].Interactive() {
			return m.models[m.activeModel]
		}
	}

	return nil
}

func (m *model) updateSubmodel(model ConfigModel) {
	m.models[m.activeModel] = model
}

func (m *model) canceled() bool {
	for _, err := range m.errs {
		if errors.Is(err, ErrCanceled) {
			return true
		}
	}

	return false
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage of gonew:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  gonew <path-to-project> [-c <path-to-config>]\n\tcreate new Go project\n  gonew -print [-c <path-to-config>]\n\tprint configured config\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Flags:\n")
		flag.PrintDefaults()
	}

	var configPath string
	var printConfig bool
	flag.StringVar(&configPath, "c", "", "path to config fs")
	flag.BoolVar(&printConfig, "print", false, "print full config fs instead creating project")
	flag.Parse()

	args := flag.Args()

	if len(args) < 1 && !printConfig {
		flag.Usage()
		os.Exit(1)
	}

	m := model{
		projectDir: strings.Join(args, ""),
	}

	if err := m.readConfig(configPath); err != nil {
		fmt.Println("Error reading config:", err)
		os.Exit(1)
	}

	m.models = []ConfigModel{
		layout.NewModel(&m.config.Layout),
		git.NewModel(&m.config.Gitignore),
		license.NewModel(&m.config.License),
		buildtool.NewModel(&m.config.BuildTool),
	}

	p := tea.NewProgram(&m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("an error occured: %v", err)
		os.Exit(1)
	}

	if m.canceled() {
		fmt.Println("canceled")
		os.Exit(1)
	}

	for _, mod := range m.models {
		if err := mod.Err(); err != nil {
			fmt.Println("Error:", err)
		}
	}

	if printConfig {
		if err := m.config.Write(os.Stdout); err != nil {
			fmt.Println("Error writing config:", err)
			os.Exit(1)
		}
		return
	}

	m.makeProject()
}

func (m *model) readConfig(configPath string) error {
	if configPath == "" {
		if home, ok := os.LookupEnv("HOME"); ok {
			configPath = filepath.Join(home, config.HomePath)
		}
	}
	cfg, err := config.Parse(configPath)
	if err == nil {
		return nil
	}

	if !os.IsNotExist(err) {
		m.errs = append(m.errs, fmt.Errorf("can't read config fs: %v", err))
	}

	m.errs = append(m.errs, errors.New("default config will be used"))
	cfg, err = config.Default()
	if err != nil {
		return err
	}

	m.config = cfg

	return nil
}
