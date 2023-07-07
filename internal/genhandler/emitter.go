package genhandler

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/imports"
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

	code, err := prettifyCode(file.Name, file.Content)
	if err != nil {
		return err
	}
	_, err = f.WriteString(code)
	return err
}

func ensureDir(dir string) error {
	err := os.MkdirAll(dir, os.ModePerm)
	if err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}

func prettifyCode(filePath string, code string) (string, error) {
	ext := filepath.Ext(filePath)
	if ext != ".go" {
		return strings.TrimSpace(code), nil
	}
	formatted, err := format.Source([]byte(code))
	if err != nil {
		return "", err
	}

	formatted, err = imports.Process(filePath, formatted, nil)
	if err != nil {
		return "", err
	}

	return string(formatted), nil
}
