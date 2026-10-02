// Package generator
package generator

import (
	"bytes"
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
	"kebab":      strcase.ToKebab,
	"lowerCamel": strcase.ToLowerCamel,
	"camel":      strcase.ToCamel,
	"upper":      strings.ToUpper,
}

type FileWriter interface {
	WriteFile(path string, data []byte) error
}

type realFileWriter struct{}

func (w *realFileWriter) WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

type Generator struct {
	opts Options
	src  fs.FS
	dest FileWriter
}

func New(opts ...Option) *Generator {
	o := Options{}
	for _, opt := range opts {
		opt(&o)
	}
	return &Generator{
		opts: o,
		src:  templatesFS,
		dest: &realFileWriter{},
	}
}

func (g *Generator) Generate(rootDir string) error {
	return fs.WalkDir(g.src, rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel("templates", path)
		if err != nil {
			return err
		}
		if strings.Contains(path, "templates/api") {
			if g.opts.WithProtoExample {
				destPath := strings.TrimSuffix(relPath, ".tmpl")
				return g.renderFile(path, destPath)
			}
			return nil
		}
		if strings.Contains(path, "repository") && !g.opts.WithDB() {
			return nil
		}
		if strings.Contains(path, "postgres") && !g.opts.WithPostgres {
			return nil
		}
		destPath := strings.Replace(relPath, "__SERVICE_NAME__", g.opts.ServiceName, 1)
		destPath = strings.TrimSuffix(destPath, ".tmpl")

		return g.renderFile(path, destPath)
	})
}

func (g *Generator) renderFile(srcPath, destPath string) error {
	data, err := fs.ReadFile(g.src, srcPath)
	if err != nil {
		return err
	}
	m, content := parseMeta(string(data))

	tmpl, err := template.New(srcPath).Funcs(funcMap).Delims(m.delims()).Parse(content)
	if err != nil {
		return fmt.Errorf("parse template %s: %w", srcPath, err)
	}
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, g.opts); err != nil {
		return err
	}
	return g.dest.WriteFile(destPath, buf.Bytes())
}
