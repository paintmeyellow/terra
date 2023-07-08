package genhandler

import (
	"path/filepath"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
)

var (
	funcMap = template.FuncMap{
		"fileName":   fileName,
		"kebab":      strcase.ToKebab,
		"lowerCamel": strcase.ToLowerCamel,
		"camel":      strcase.ToCamel,
		"upper":      strings.ToUpper,
	}
)

func fileName(fullPath string) string {
	base := filepath.Base(fullPath)
	ext := filepath.Ext(fullPath)
	return strings.TrimSuffix(base, ext)
}
