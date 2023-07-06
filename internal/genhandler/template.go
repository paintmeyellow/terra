package genhandler

import (
	"path/filepath"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
)

var (
	funcMap = template.FuncMap{
		"serviceName":   serviceName,
		"kebabFileName": kebabFileName,
	}
)

func serviceName() string {
	return ""
}

func kebabFileName(fullPath string) string {
	base := filepath.Base(fullPath)
	ext := filepath.Ext(fullPath)
	fileName := strings.TrimSuffix(base, ext)
	return strcase.ToKebab(fileName)
}
