package genhandler

type options struct {
	ServiceName string
	Namespace   string
	ProtoFiles  []string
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
