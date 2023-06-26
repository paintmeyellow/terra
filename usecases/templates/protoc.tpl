	mkdir -p pkg/##PKGNAME## && \
	cd pkg/##PKGNAME## && \
	protoc -I../../api \
		--go_out=. \
		--go-grpc_out=. \
		--goclay_out=impl=true,impl_path=../../internal/app,impl_service_sub_dir=true,impl_type_name_tmpl="Implementation":. \
		../../##PROTOFILE##
