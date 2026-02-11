package layout

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/A-ndrey/gonew/fs"
	"github.com/A-ndrey/gonew/git"
)

func (m *Model) Generate(projectDir string) error {
	module := moduleName(projectDir)
	modname := modnameFromModule(module)

	switch m.Kind {
	case Command:
		if err := createMainFile(projectDir, modname); err != nil {
			return err
		}
	case Package:
		if err := createModuleFile(projectDir, modname); err != nil {
			return err
		}
		if err := createTestModuleFile(projectDir, modname); err != nil {
			return err
		}
	case CommandAndPackage:
		if err := createMainFile(projectDir, modname); err != nil {
			return err
		}
		if err := createModuleFile(projectDir, modname); err != nil {
			return err
		}
		if err := createTestModuleFile(projectDir, modname); err != nil {
			return err
		}
	}

	if err := createInternalDir(projectDir); err != nil {
		return err
	}

	if err := generateGoMod(projectDir, module); err != nil {
		return err
	}

	return nil
}

func createMainFile(path, modname string) error {
	return fs.CreateFile(filepath.Join(path, "cmd", modname), "main.go", func(w io.Writer) error {
		_, err := io.WriteString(w, "package main\n\nfunc main() {\n\t// Write your code here\n}\n")
		return err
	})
}

func createInternalDir(path string) error {
	return fs.CreateDir(filepath.Join(path, "internal"))
}

func createModuleFile(path, modname string) error {
	return fs.CreateFile(path, modname+".go", func(w io.Writer) error {
		_, err := io.WriteString(w, fmt.Sprintf("package %s\n\n// Write your code here\n", modname))
		return err
	})
}

func createTestModuleFile(path, modname string) error {
	return fs.CreateFile(path, modname+"_test.go", func(w io.Writer) error {
		_, err := io.WriteString(w, fmt.Sprintf("package %s\n\n// Test your code here\n", modname))
		return err
	})
}

func generateGoMod(projectDir, module string) error {
	cmd := exec.Command("go", "mod", "init", module)
	cmd.Dir = projectDir

	return cmd.Run()
}

func moduleName(projectDir string) string {
	remote := git.RemoteLink(projectDir)
	if remote == "" {
		return projectNameFromDir(projectDir)
	}

	return git.ModuleName(remote)
}

func projectNameFromDir(projectDir string) string {
	if projectDir == "" {
		return ""
	}

	path := filepath.SplitList(projectDir)

	return path[len(path)-1]
}

func modnameFromModule(moduleName string) string {
	parts := strings.Split(moduleName, "/")
	return parts[len(parts)-1]
}
