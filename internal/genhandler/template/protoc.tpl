	mkdir -p pkg/##PKGNAME## && \
	cd pkg/##PKGNAME## && \
	protoc -I../../api \
		--plugin=protoc-gen-go=$(GEN_GO_BIN) --go_out=. \
		--plugin=protoc-gen-go-grpc=$(GEN_GO_GRPC_BIN) --go-grpc_out=. \
		--plugin=protoc-gen-goclay=$(GEN_CLAY_BIN) \
		--goclay_out=swagger=false,impl=true,impl_path=../../internal/app,impl_service_sub_dir=true,impl_type_name_tmpl="Implementation":. \
		../../##PROTOFILE##
