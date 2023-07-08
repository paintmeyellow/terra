package genhandler

import (
	"path/filepath"

	"github.com/iancoleman/strcase"
	"github.com/paintmeyellow/terra/internal/descriptor"
)

type options struct {
	ServiceName   string
	Namespace     string
	CIRef         string
	ProtoFiles    []string
	ProtoServices []descriptor.Service
}

func (o *options) Repo() string {
	return filepath.Join(o.Namespace, strcase.ToDelimited(o.ServiceName, '_'))
}

type Option func(*options)

func ServiceName(name string) Option {
	return func(o *options) {
		o.ServiceName = name
	}
}

func ProtoFiles(pf []string) Option {
	return func(o *options) {
		o.ProtoFiles = pf
	}
}

func Namespace(ns string) Option {
	return func(o *options) {
		o.Namespace = ns
	}
}

func CIRef(ref string) Option {
	return func(o *options) {
		o.CIRef = ref
	}
}

func ProtoServices(ps []descriptor.Service) Option {
	return func(o *options) {
		o.ProtoServices = ps
	}
}
