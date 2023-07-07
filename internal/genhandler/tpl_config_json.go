package genhandler

import "text/template"

var configJsonTemplate = template.Must(template.New("config.json").Funcs(funcMap).Option().Parse(`
{
  "grpc_server": {
    "port": 8080
  },
  "http_server": {
    "port": 9090
  }
}
`))
