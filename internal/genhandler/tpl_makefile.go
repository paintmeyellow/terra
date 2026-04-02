package genhandler

import "text/template"

var makefileTemplate = template.Must(template.New("makefile").Funcs(funcMap).Option().Parse(`
DIR:=$(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))

LOCAL_BIN:=$(DIR)/bin
GEN_GO_BIN:=$(DIR)/bin/protoc-gen-go
GEN_GO_GRPC_BIN:=$(DIR)/bin/protoc-gen-go-grpc
GEN_GRPC_GATEWAY_BIN:=$(DIR)/bin/protoc-gen-grpc-gateway
GEN_CLAY_BIN:=$(DIR)/bin/protoc-gen-goclay

deps:
	$(info #Installing binary dependencies...)
	GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	GOBIN=$(LOCAL_BIN) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.1
	GOBIN=$(LOCAL_BIN) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.28.0
	GOBIN=$(LOCAL_BIN) go install github.com/utrack/clay/v3/cmd/protoc-gen-goclay@v3.2.0
	go get google.golang.org/genproto/googleapis/api@latest
	go get google.golang.org/genproto/googleapis/rpc@latest

gen:
	$(info #Generating implementation...)
{{- range $svc := .ProtoServices }}
	mkdir -p pkg/{{ $svc.Name | kebab }} && \
	cd pkg/{{ $svc.Name | kebab }} && \
	protoc -I../../api:../../vendorpb \
		--plugin=protoc-gen-go=$(GEN_GO_BIN) --go_out=. \
		--plugin=protoc-gen-go-grpc=$(GEN_GO_GRPC_BIN) --go-grpc_out=. \
		--plugin=protoc-gen-grpc-gateway=$(GEN_GRPC_GATEWAY_BIN) --grpc-gateway_out=. \
		--plugin=protoc-gen-goclay=$(GEN_CLAY_BIN) \
		--goclay_out=impl=true,impl_path=../../internal/app,impl_service_sub_dir=true,impl_type_name_tmpl="Implementation":. \
		../../{{ $svc.Path }}
{{- end }}

run:
	go run cmd/{{ .ServiceName }}/main.go

test:
	go test ./...

lint:
	golangci-lint run --new
`))
