package genhandler

import "text/template"

var gitlabCITemplate = template.Must(template.New(".gitlab-ci.yml").Funcs(funcMap).Option().Parse(`
variables:
  {{ .ServiceName | upper }}_TAG: $CI_COMMIT_REF_NAME

include:
  - project: "qa/api-test"
    file: "/templates/.gitlab-ci.test.yml"
  - project: "public-best-practices/gitlab-ci-jobs"
    ref: {{ .Ref }}
    file: "projects/.gitlab-ci-go-project.yml"
`))
