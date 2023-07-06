package genhandler

import (
	"os"
	"path/filepath"
)

type ResponseFile struct {
	Name    string
	Content string
}

func emitFiles(files []*ResponseFile) error {
	for _, f := range files {
		if err := emitFile(f); err != nil {
			return err
		}
	}
	return nil
}

func emitFile(file *ResponseFile) error {
	dir := filepath.Dir(file.Name)
	if err := ensureDir(dir); err != nil {
		return err
	}
	f, err := os.Create(file.Name)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(file.Content)
	return err
}

func ensureDir(dir string) error {
	err := os.MkdirAll(dir, os.ModePerm)
	if err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}
