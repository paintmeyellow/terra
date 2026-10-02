package generator

import (
	"path/filepath"

	"github.com/iancoleman/strcase"
	"github.com/paintmeyellow/terra/internal/descriptor"
)

type Options struct {
	ServiceName      string
	Namespace        string
	ProtoFiles       []string
	ProtoServices    []descriptor.Service
	WithPostgres     bool
	WithProtoExample bool
}

func (o Options) Repo() string {
	return filepath.Join(o.Namespace, strcase.ToDelimited(o.ServiceName, '_'))
}

func (o Options) WithDB() bool {
	return o.WithPostgres
}

type Option func(*Options)

func ServiceName(name string) Option {
	return func(o *Options) {
		o.ServiceName = name
	}
}

func ProtoFiles(pf []string) Option {
	return func(o *Options) {
		o.ProtoFiles = pf
	}
}

func Namespace(ns string) Option {
	return func(o *Options) {
		o.Namespace = ns
	}
}

func WithPostgres(v bool) Option {
	return func(o *Options) {
		o.WithPostgres = v
	}
}

func ProtoServices(ps []descriptor.Service) Option {
	return func(o *Options) {
		o.ProtoServices = ps
	}
}

func WithProtoExample(v bool) Option {
	return func(o *Options) {
		o.WithProtoExample = v
	}
}
