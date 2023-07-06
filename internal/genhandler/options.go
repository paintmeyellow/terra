package genhandler

type options struct {
	ServiceName string
	ProtoFiles  []string
}

type Option func(*options)

func ServiceName(serviceName string) Option {
	return func(o *options) {
		o.ServiceName = serviceName
	}
}

func ProtoFiles(protoFiles []string) Option {
	return func(o *options) {
		o.ProtoFiles = protoFiles
	}
}
