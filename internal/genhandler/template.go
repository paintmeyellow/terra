package genhandler

import (
	"fmt"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
)

var (
	funcMap = template.FuncMap{
		"serviceName": serviceName,
		"kebab":       kebab,
		"lowerCamel":  lowerCamel,
		"fileName":    fileName,
		"importPb":    importPb,
		"importImpl":  importImpl,
	}
)

func serviceName() string {
	return ""
}

func kebab(fullPath string) string {
	return strcase.ToKebab(fileName(fullPath))
}

func lowerCamel(fullPath string) string {
	return strcase.ToLowerCamel(fileName(fullPath))
}

func fileName(fullPath string) string {
	base := filepath.Base(fullPath)
	ext := filepath.Ext(fullPath)
	return strings.TrimSuffix(base, ext)
}

func importPb(repo, protoFile string) string {
	filename := fileName(protoFile)
	alias := fmt.Sprintf("%sPb", lowerCamel(filename))
	return fmt.Sprintf("%s \"%s\"", alias, filepath.Join(repo, "pkg", kebab(filename)))
}

func importImpl(repo, protoFile string) string {
	filename := fileName(protoFile)
	alias := fmt.Sprintf("%sImpl", lowerCamel(filename))
	return fmt.Sprintf("%s \"%s\"", alias, filepath.Join(repo, "internal", "app", kebab(filename)))
}
