package genhandler

import (
	"path/filepath"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
)

var (
	funcMap = template.FuncMap{
		"kebab":      kebab,
		"lowerCamel": lowerCamel,
		"camel":      camel,
		"fileName":   fileName,
	}
)

func kebab(fullPath string) string {
	return strcase.ToKebab(fileName(fullPath))
}

func lowerCamel(fullPath string) string {
	return strcase.ToLowerCamel(fileName(fullPath))
}

func camel(fullPath string) string {
	return strcase.ToCamel(fileName(fullPath))
}

func fileName(fullPath string) string {
	base := filepath.Base(fullPath)
	ext := filepath.Ext(fullPath)
	return strings.TrimSuffix(base, ext)
}
