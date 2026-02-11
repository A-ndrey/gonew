package ui

import (
	"strings"

	"github.com/A-ndrey/gonew/config"
)

type Viewer struct {
	cfg             *config.Common
	titleFunc       func() string
	interactiveFunc func() string
}

func NewViewer(cfg *config.Common, titleFunc, interactiveFunc func() string) *Viewer {
	return &Viewer{cfg: cfg, titleFunc: titleFunc, interactiveFunc: interactiveFunc}
}

func (v *Viewer) View() string {
	status := Colorize("○ ", Blue)
	additionalInfo := ""
	if !v.cfg.Add {
		status = Colorize("✗ ", Red)
		additionalInfo = "(excluded)"
	} else if !v.cfg.UserInput {
		status = Colorize("✓ ", Green)
	}

	s := status + v.titleFunc() + additionalInfo

	if !v.cfg.Interactive() {
		return s
	}

	s += "\n  " + strings.ReplaceAll(v.interactiveFunc(), "\n", "\n  ")

	return s
}
