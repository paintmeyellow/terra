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

	config, err := g.getConfig()
	if err != nil {
		return err
	}
	files = append(files, config)

	configJson, err := g.getConfigJson()
	if err != nil {
		return err
	}
	files = append(files, configJson)

	gitignore, err := g.getGitignore()
	if err != nil {
		return err
	}
	files = append(files, gitignore)

	return emitFiles(files)
}

func (g *Generator) getMain() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	p := struct {
		ProtoFiles []string
		Repo       string
	}{
		ProtoFiles: g.options.ProtoFiles,
		Repo:       filepath.Join(g.options.Namespace, strcase.ToDelimited(g.options.ServiceName, '_')),
	}
	if err := mainTemplate.Execute(w, p); err != nil {
		return nil, err
	}
	filename := filepath.Join("cmd", strcase.ToKebab(g.options.ServiceName), "main.go")
	file := ResponseFile{
		Name:    filename,
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getInternalMakefile() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	p := struct {
		ProtoFiles []string
		Repo       string
	}{
		ProtoFiles: g.options.ProtoFiles,
		Repo:       filepath.Join(g.options.Namespace, strcase.ToDelimited(g.options.ServiceName, '_')),
	}
	if err := makefileTemplate.Execute(w, p); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    "terra.mk",
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getCleanMakefile() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	if _, err := w.WriteString("include terra.mk"); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    "Makefile",
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getConfig() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	if err := configTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	filename := filepath.Join("internal", "config", "config.go")
	file := ResponseFile{
		Name:    filename,
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getConfigJson() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	if err := configJsonTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	filename := filepath.Join("resources", "config.json")
	file := ResponseFile{
		Name:    filename,
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getGitignore() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	if err := gitignoreTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    ".gitignore",
		Content: w.String(),
	}
	return &file, nil
}
