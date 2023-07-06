package genhandler

import (
	"bytes"
	"path/filepath"

	"github.com/iancoleman/strcase"
)

type Generator struct {
	options options
}

func New(opts ...Option) *Generator {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}
	return &Generator{
		options: o,
	}
}

func (g *Generator) GenerateService() error {
	var files []*ResponseFile
	main, err := g.getMain()
	if err != nil {
		return err
	}
	files = append(files, main)

	internalMakefile, err := g.getInternalMakefile()
	if err != nil {
		return err
	}
	files = append(files, internalMakefile)

	cleanMakefile, err := g.getCleanMakefile()
	if err != nil {
		return err
	}
	files = append(files, cleanMakefile)

	return emitFiles(files)
}

func (g *Generator) getMain() (*ResponseFile, error) {
	filepath := filepath.Join("cmd", strcase.ToKebab(g.options.ServiceName), "main.go")
	w := bytes.NewBuffer(nil)
	if err := mainTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    filepath,
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getInternalMakefile() (*ResponseFile, error) {
	filepath := "terra.mk"
	w := bytes.NewBuffer(nil)
	p := struct {
		ProtoFiles []string
	}{
		ProtoFiles: g.options.ProtoFiles,
	}
	if err := makefileTemplate.Execute(w, p); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    filepath,
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getCleanMakefile() (*ResponseFile, error) {
	filepath := "Makefile"
	w := bytes.NewBuffer(nil)
	if _, err := w.WriteString("include terra.mk"); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    filepath,
		Content: w.String(),
	}
	return &file, nil
}
