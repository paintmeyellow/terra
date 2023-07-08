package genhandler

import (
	"bytes"
	"path/filepath"

	"github.com/iancoleman/strcase"
	"github.com/paintmeyellow/terra/internal/descriptor"
)

type Generator struct {
	options options
}

type ResponseFile_Func func() (*ResponseFile, error)

func New(opts ...Option) *Generator {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}
	return &Generator{
		options: o,
	}
}

func (g *Generator) InitializeService() error {
	files, err := appendFiles(
		g.getMain,
		g.getInternalMakefile,
		g.getCleanMakefile,
		g.getConfig,
		g.getConfigJson,
		g.getConfigExampleJson,
		g.getGitignore,
		g.getSonarProperties,
		g.getGitlabCI,
		g.getGolangCI,
	)
	if err != nil {
		return err
	}
	if err = emitFiles(files); err != nil {
		return err
	}
	err = execCommands([]command{
		{"git", []string{"init", "--initial-branch", "master"}},
		{"git", []string{"remote", "add", "origin", g.options.Repo()}},
		{"go", []string{"mod", "init", g.options.Repo()}},
		{"make", []string{"deps"}},
		{"make", []string{"gen"}},
		{"go", []string{"mod", "tidy"}},
	})
	if err != nil {
		return err
	}
	return nil
}

func appendFiles(funcs ...ResponseFile_Func) ([]*ResponseFile, error) {
	var files []*ResponseFile
	for _, fn := range funcs {
		file, err := fn()
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

func (g *Generator) getMain() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	p := struct {
		ProtoServices []descriptor.Service
		Repo          string
	}{
		ProtoServices: g.options.ProtoServices,
		Repo:          g.options.Repo(),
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
		ServiceName   string
		ProtoServices []descriptor.Service
	}{
		ServiceName:   g.options.ServiceName,
		ProtoServices: g.options.ProtoServices,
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

func (g *Generator) getConfigExampleJson() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	if err := configJsonTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	filename := filepath.Join("resources", "config_example.json")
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

func (g *Generator) getSonarProperties() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	p := struct {
		ServiceName string
		Repo        string
	}{
		ServiceName: g.options.ServiceName,
		Repo:        g.options.Repo(),
	}
	if err := sonarPropertiesTemplate.Execute(w, p); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    "sonar-project.properties",
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getGitlabCI() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	p := struct {
		ServiceName string
		Ref         string
	}{
		ServiceName: g.options.ServiceName,
		Ref:         g.options.CIRef,
	}
	if err := gitlabCITemplate.Execute(w, p); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    ".gitlab-ci.yml",
		Content: w.String(),
	}
	return &file, nil
}

func (g *Generator) getGolangCI() (*ResponseFile, error) {
	w := bytes.NewBuffer(nil)
	if err := golangCITemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	file := ResponseFile{
		Name:    ".golangci.yml",
		Content: w.String(),
	}
	return &file, nil
}
