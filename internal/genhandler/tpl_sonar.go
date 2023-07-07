package genhandler

import "text/template"

var sonarPropertiesTemplate = template.Must(template.New("sonar-project.properties").Funcs(funcMap).Option().Parse(`
# =====================================================
#   Standard properties
# =====================================================

sonar.host.url=https://sonarqube.adsterratech.com

sonar.projectKey={{ .Repo }}
sonar.projectName={{ .ServiceName }}
sonar.projectVersion=1.0
sonar.sourceEncoding=UTF-8

sonar.sources=.
sonar.exclusions=**/*_test.go,**/*_gen.go,**/vendor/**,**/*.pb.go,**/main.go,**/const*.go

sonar.tests=.
sonar.test.inclusions=**/*_test.go
sonar.test.exclusions=**/vendor/**

sonar.buildbreaker.skip=false

# =====================================================
#   Properties specific to Go
# =====================================================

sonar.go.golangci-lint.reportPaths=report/golangci-lint-report.out
sonar.go.tests.reportPaths=report/report.json
sonar.go.coverage.reportPaths=report/coverage.out
`))
