// Package generator
package generator

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
)

//go:embed all:templates/*
var templatesFS embed.FS

var funcMap = template.FuncMap{
	"fileName":   fileName,
	"kebab":      strcase.ToKebab,
	"lowerCamel": strcase.ToLowerCamel,
	"camel":      strcase.ToCamel,
	"upper":      strings.ToUpper,
}

func fileName(fullPath string) string {
	base := filepath.Base(fullPath)
	ext := filepath.Ext(fullPath)
	return strings.TrimSuffix(base, ext)
}

type Generator struct {
	opts Options
}

func New(opts ...Option) *Generator {
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	return &Generator{o}
}

func (g *Generator) Generate() error {
	return fs.WalkDir(templatesFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "templates" {
			return nil
		}
		if strings.Contains(path, "repository") && !g.opts.WithDB() {
			return nil
		}
		relPath, err := filepath.Rel("templates", path)
		if err != nil {
			return err
		}
		destPath := strings.Replace(relPath, "__SERVICE_NAME__", g.opts.ServiceName, 1)
		destPath = strings.TrimSuffix(destPath, ".tmpl")

		if d.IsDir() {
			return os.MkdirAll(destPath, 0o755)
		}
		return g.renderFile(path, destPath)
	})
}

func (g *Generator) renderFile(srcPath, destPath string) error {
	data, err := fs.ReadFile(templatesFS, srcPath)
	if err != nil {
		return err
	}
	tmpl, err := template.New(srcPath).Funcs(funcMap).Parse(string(data))
	if err != nil {
		return fmt.Errorf("parse template %s: %w", srcPath, err)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return tmpl.Execute(f, g.opts)
}
