package fs

import (
	"io"
	"os"
	"path/filepath"
)

func CreateFile(path, file string, write func(w io.Writer) error) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := CreateDir(path); err != nil {
			return err
		}
	}

	f, err := os.Create(filepath.Join(path, file))
	if err != nil {
		return err
	}
	defer f.Close()

	if err := write(f); err != nil {
		return err
	}

	return nil
}

func CreateDir(path string) error {
	return os.MkdirAll(path, os.ModePerm)
}
