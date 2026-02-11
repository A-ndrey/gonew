package license

import (
	_ "embed"
	"io"
	"strconv"
	"text/template"
	"time"

	"github.com/A-ndrey/gonew/fs"
)

//go:embed templates/MIT.tmpl
var mitTemplate string

func (m *Model) Generate(projectDir string) error {
	switch m.Kind {
	case MIT:
		return m.generateMITLicense(projectDir)
	}

	return nil
}

func (m *Model) generateMITLicense(projectDir string) error {
	tmpl, err := template.New("MIT License").Parse(mitTemplate)
	if err != nil {
		return err
	}

	return fs.CreateFile(projectDir, "LICENSE", func(w io.Writer) error {
		return tmpl.Execute(w, struct {
			Year string
			Name string
		}{
			Year: strconv.Itoa(time.Now().Year()),
			Name: m.Fullname,
		})
	})
}
