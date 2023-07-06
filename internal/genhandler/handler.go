package genhandler

import (
	"bytes"
	"fmt"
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

func (g *Generator) GenerateService() ([]byte, error) {
	w := bytes.NewBuffer(nil)
	if err := mainTemplate.Execute(w, nil); err != nil {
		return nil, err
	}
	fmt.Println(w.String())
	return nil, nil
}

func (g *Generator) generateMain() {

}

func (g *Generator) generateMakefile() {

}

func (g *Generator) initRepo() {

}
