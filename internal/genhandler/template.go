package genhandler

import "text/template"

var (
	funcMap = template.FuncMap{
		"serviceName": func() string {
			return ""
		},
	}
)
