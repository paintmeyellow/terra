package genhandler

import "text/template"

var golangCITemplate = template.Must(template.New(".golangci.yml").Funcs(funcMap).Option().Parse(`
run:
  tests: false
  issues-exit-code: 0
  max-issues-per-linter: 0
  max-same-issues: 0
  timeout: 3m

severity:
  default-severity: minor

issues:
  exclude-use-default: false
  exclude-rules:
    # Отключение line-length-limit на go:generate строках
    - linters:
        - revive
      source: "^//go:generate "

# В перечне линтеров удалены все deprecated, к актуальным линтерам даны
# комментарии о причинах их отключения. При пересмотре списка актуальных
# линтеров стоит удалять только deprecated линтеры.
linters:
  disable-all: true
  enable:
    # - errcheck # есть в другом линтере: revive/unhandled-error
    - gosimple
    - govet
    - ineffassign
    - staticcheck
    - typecheck
    - unused
    - asasalint
    - asciicheck
    # - bidichk # сомнительная польза
    - bodyclose
    - containedctx
    - contextcheck
    # - cyclop # есть в другом линтере: revive/cyclomatic
    # - decorder # вкусовщина, больше вреда, чем пользы
    - depguard
    - dogsled
    - dupl
    - dupword
    - durationcheck
    # - errchkjson # ненужная проверка
    # - errname # вкусовщина, есть замена: revive/error-naming
    - errorlint
    # - execinquery # не нужная проверка
    - exhaustive
    # - exhaustruct # больше вреда, чем пользы
    - exportloopref
    - forbidigo
    - forcetypeassert
    # - funlen # есть в другом линтере: revive/function-length
    # - gci # есть в другом линтере: goimports
    - gochecknoglobals
    - gochecknoinits
    # - gocognit # есть в другом линтере: revive/cognitive-complexity
    # - goconst # есть в другом линтере: revive/add-constant
    - gocritic
    # - gocyclo # есть в другом линтере: revive/cyclomatic
    - godot
    - godox
    - goerr113
    # - gofmt # другие линтеры его заменяют: gofumpt
    - gofumpt
    # - goheader # ненужная проверка
    - goimports # на macOS нужно ставить diffutils
    # - gomnd # есть в другом линтере: revive/add-constant
    # - gomoddirectives # ненужная проверка
    # - gomodguard # есть в другом линтере: depguard
    # - goprintffuncname # ненужная проверка
    - gosec
    # - grouper # ненужная проверка
    # - importas # сомнительная польза
    # - interfacebloat # сомнительная польза
    # - ireturn # сомнительная польза
    # - lll # есть в другом линтере: revive/line-length-limit
    # - loggercheck # ненужная проверка
    # - maintidx # сомнительная польза
    - makezero
    - misspell
    # - nakedret # есть в другом линтере: revive/bare-return
    # - nestif # есть в другом линтере: revive/cognitive-complexity
    - nilerr
    - nilnil
    # - nlreturn # вкусовщина
    - noctx
    - nolintlint
    - nonamedreturns
    - nosprintfhostport
    - paralleltest
    - prealloc
    # - predeclared # есть в другом линтере: revive/redefines-builtin-id
    # - promlinter # сомнительная польза
    # - reassign # сомнительная польза
    - revive
    # - rowserrcheck # не поддерживает дженерики
    # - sqlclosecheck # не поддерживает дженерики
    - stylecheck
    # - tagliatelle # сомнительная польза
    - tenv
    # - testableexamples # сомнительная польза
    # - testpackage # больше вреда, чем пользы
    - thelper
    - tparallel
    - unconvert
    # - unparam # есть в другом линтере: revive/unused-parameter
    - usestdlibvars
    - varnamelen
    # - wastedassign # есть в другом линтере: ineffassign
    # - whitespace # другие линтеры его заменяют: gofumpt
    - wrapcheck
    # - wsl # вкусовщина

linters-settings:
  goimports:
    local-prefixes: repo.developzilla.com
  revive:
    rules:
      - name: add-constant
        arguments:
          - allowStrs: '""'
            allowInts: "0,1,2"
            allowFloats: "0.0,0.,1.0,1.,2.0,2."
      # - name: argument-limit # TODO: включить правило, когда придумаем как ограничить число параметров.
      - name: atomic
      - name: bare-return
      # - name: banned-characters # ненужная проверка
      - name: blank-imports
      - name: bool-literal-in-expr
      - name: call-to-gc
      - name: cognitive-complexity
        arguments: [10]
      # - name: comment-spacings # другие линтеры его заменяют: gofumpt
      - name: confusing-naming
      - name: confusing-results
      - name: constant-logical-expr
      - name: context-as-argument
      - name: context-keys-type
      - name: cyclomatic
        arguments: [7]
      - name: datarace
      - name: deep-exit
      - name: defer
      - name: dot-imports
      - name: duplicated-imports
      - name: early-return
      - name: empty-block
      # - name: empty-lines # другие линтеры его заменяют: gofumpt
      - name: error-naming
      - name: error-return
      - name: error-strings
      - name: errorf
      - name: exported
        arguments: [sayRepetitiveInsteadOfStutters]
      # - name: file-header # ненужная проверка
      - name: flag-parameter
      - name: function-result-limit
        arguments: [3]
        # Ограничиваем только количество стейтментов, так как сама по себе многострочность не является проблемой.
      - name: function-length
        arguments: [40, 0]
      - name: get-return
      - name: identical-branches
        severity: error
      - name: if-return
      - name: increment-decrement
      - name: indent-error-flow
      # - name: imports-blacklist # depguard позволяет указывать замену
      - name: import-shadowing
      - name: line-length-limit
        arguments: [120]
      # - name: max-public-structs # сомнительная польза
      - name: modifies-parameter
      - name: modifies-value-receiver
      - name: nested-structs
      - name: optimize-operands-order
      - name: package-comments
      - name: range
      - name: range-val-in-closure
      - name: range-val-address
      - name: receiver-naming
      - name: redefines-builtin-id
      - name: string-of-int
        severity: error
      # - name: string-format # сомнительная польза
      - name: struct-tag
        severity: error
      - name: superfluous-else
      - name: time-equal
      - name: time-naming
      - name: var-declaration
      - name: unconditional-recursion
      - name: unexported-naming
      # - name: unexported-return # приватные типы могут реализовывать интерфейсы
      - name: unhandled-error
      - name: unnecessary-stmt
      - name: unreachable-code
      - name: unused-parameter # сомнительная польза
      - name: unused-receiver # сомнительная польза
      - name: use-any
      - name: useless-break
      - name: waitgroup-by-value
  depguard:
    rules:
      main:
        deny: 
          - pkg: "github.com/sirupsen/logrus"
            desc: not allowed
          - pkg: "github.com/pquerna/ffjson"
            desc: Use github.com/mailru/easyjson instead.
          - pkg: "github.com/pkg/errors"
            desc: Should be replaced by standard lib errors package
          - pkg: "github.com/xlab/closer"
            desc: This package is not recommended. Use golang.org/x/sync/errgroup with signal.NotifyContext instead. 
  wrapcheck:
    ignorePackageGlobs:
      - golang.org/x/sync/errgroup
  gofumpt:
    extra-rules: true
  makezero:
    always: true
  varnamelen:
    max-distance: 20
    ignore-type-assert-ok: true
    ignore-map-index-ok: true
    ignore-chan-recv-ok: true
    ignore-names: [err, wg, ctx, db] # распространенные "понятные" переменные.
  misspell:
    locale: US
    ignore-words:
      - transferer # распространенное именования для структур обработки данных в наших проектах.
`))
