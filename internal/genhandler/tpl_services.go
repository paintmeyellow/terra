package genhandler

import "text/template"

var servicesTemplate = template.Must(template.New("services.go").Funcs(funcMap).Option().Parse(`
package app

import (
	{{ $repo := $.Repo }}
	{{- range $svc := .ProtoServices }}
		{{ $svc.Name | lowerCamel }}Pb "{{ $repo }}/pkg/{{ $svc.Name | kebab }}"
		{{ $svc.Name | lowerCamel }}Impl "{{ $repo }}/internal/app/{{ $svc.Name | kebab }}"
	{{- end }}
)

func (app *App) RegisterServices() {
	{{- range $svc := .ProtoServices -}}
		{{ $baseName := $svc.Name | lowerCamel }}
		{{ $baseName }}SvcImpl := {{ $baseName }}Impl.New{{ $svc.Name | camel }}()
		{{ $baseName }}SvcDesc := {{ $baseName }}SvcImpl.GetDescription()
		app.grpcSrv.Register({{ $baseName }}SvcDesc)
		app.gwSrv.RegisterSwagger("{{ $svc.Name | kebab }}", {{ $baseName }}SvcDesc.SwaggerDef())
		app.gwSrv.RegisterHandler({{ $svc.Name | lowerCamel }}Pb.Register{{ $svc.Name | camel }}HandlerFromEndpoint)
	{{ end -}}
}
`))
