package genhandler

import "text/template"

var golangCITemplate = template.Must(template.New(".golangci.yml").Funcs(funcMap).Option().Parse(`
version: "2"
run:
  issues-exit-code: 0
  tests: false
linters:
  default: none
  enable:
    - asasalint
    - asciicheck
    - bodyclose
    - containedctx
    - contextcheck
    - depguard
    - dogsled
    - dupl
    - dupword
    - durationcheck
    - err113
    - errorlint
    - exhaustive
    - forbidigo
    - forcetypeassert
    - gochecknoglobals
    - gochecknoinits
    - gocritic
    - godot
    - godox
    - gosec
    - govet
    - ineffassign
    - makezero
    - misspell
    - nilerr
    - nilnil
    - noctx
    - nolintlint
    - nonamedreturns
    - nosprintfhostport
    - paralleltest
    - prealloc
    - revive
    - staticcheck
    - thelper
    - tparallel
    - unconvert
    - unused
    - usestdlibvars
    - varnamelen
    - wrapcheck
  settings:
    depguard:
      rules:
        main:
          deny:
            - pkg: github.com/sirupsen/logrus
              desc: not allowed
            - pkg: github.com/pquerna/ffjson
              desc: Use github.com/mailru/easyjson instead.
            - pkg: github.com/pkg/errors
              desc: Should be replaced by standard lib errors package
            - pkg: github.com/xlab/closer
              desc: This package is not recommended. Use golang.org/x/sync/errgroup with signal.NotifyContext instead.
    makezero:
      always: true
    misspell:
      locale: US
      ignore-rules:
        - transferer
    revive:
      rules:
        - name: add-constant
          arguments:
            - allowFloats: 0.0,0.,1.0,1.,2.0,2.
              allowInts: 0,1,2
              allowStrs: '""'
        - name: atomic
        - name: bare-return
        - name: blank-imports
        - name: bool-literal-in-expr
        - name: call-to-gc
        - name: cognitive-complexity
          arguments:
            - 10
        - name: confusing-naming
        - name: confusing-results
        - name: constant-logical-expr
        - name: context-as-argument
        - name: context-keys-type
        - name: cyclomatic
          arguments:
            - 7
        - name: datarace
        - name: deep-exit
        - name: defer
        - name: dot-imports
        - name: duplicated-imports
        - name: early-return
        - name: empty-block
        - name: error-naming
        - name: error-return
        - name: error-strings
        - name: errorf
        - name: exported
          arguments:
            - sayRepetitiveInsteadOfStutters
        - name: flag-parameter
        - name: function-result-limit
          arguments:
            - 3
        - name: function-length
          arguments:
            - 40
            - 0
        - name: get-return
        - name: identical-branches
          severity: error
        - name: if-return
        - name: increment-decrement
        - name: indent-error-flow
        - name: import-shadowing
        - name: line-length-limit
          arguments:
            - 120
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
        - name: struct-tag
          severity: error
        - name: superfluous-else
        - name: time-equal
        - name: time-naming
        - name: var-declaration
        - name: unconditional-recursion
        - name: unexported-naming
        - name: unhandled-error
        - name: unnecessary-stmt
        - name: unreachable-code
        - name: unused-parameter
        - name: unused-receiver
        - name: use-any
        - name: useless-break
        - name: waitgroup-by-value
    varnamelen:
      max-distance: 20
      ignore-names:
        - err
        - wg
        - ctx
        - db
      ignore-type-assert-ok: true
      ignore-map-index-ok: true
      ignore-chan-recv-ok: true
    wrapcheck:
      ignore-package-globs:
        - golang.org/x/sync/errgroup
  exclusions:
    generated: lax
    rules:
      - linters:
          - revive
        source: '^//go:generate '
    paths:
      - third_party$
      - builtin$
      - examples$
severity:
  default: minor
formatters:
  enable:
    - gofumpt
    - goimports
  settings:
    gofumpt:
      extra-rules: true
    goimports:
      local-prefixes:
        - repo.developzilla.com
  exclusions:
    generated: lax
    paths:
      - third_party$
      - builtin$
      - examples$
`))
