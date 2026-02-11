package git

import (
	"io"
	"strings"

	"github.com/A-ndrey/gonew/fs"
)

func (m *Model) Generate(projectDir string) error {
	return fs.CreateFile(projectDir, ".gitignore", func(w io.Writer) error {
		return m.downloadGitignore(w)
	})
}

func (m *Model) downloadGitignore(w io.Writer) error {
	resp, err := client.Get(apiURL + strings.Join(m.Types, ","))
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if _, err := io.Copy(w, resp.Body); err != nil {
		return err
	}

	return nil
}
