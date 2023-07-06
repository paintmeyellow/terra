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
	return emitFiles(files)
}

func (g *Generator) getMain() (*ResponseFile, error) {
	filepath := filepath.Join("cmd", strcase.ToKebab(g.options.ServiceName), "main.go")
	w := bytes.NewBuffer(nil)
	if err := mainTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	return &ResponseFile{
		Name:    filepath,
		Content: w.String(),
	}, nil

}

func (g *Generator) generateMakefile() {

}

func (g *Generator) initRepo() {

}
