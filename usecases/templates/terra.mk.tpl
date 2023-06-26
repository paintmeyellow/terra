deps:
	$(info #Installing binary dependencies...)
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.30.0
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0
	go install github.com/utrack/clay/v3/cmd/protoc-gen-goclay@v3.1.0

gen:
	protoc \
		--go_out=. \
		--go_opt=paths=source_relative \
		--go-grpc_out=. \
		--go-grpc_opt=paths=source_relative \
		--goclay_out=. \
		--goclay_opt=paths=source_relative \
		--goclay_opt=impl=true \
		--goclay_opt=impl_path=../../internal/app/ \
		--goclay_opt=impl_service_sub_dir=true \
		--goclay_opt=impl_type_name_tmpl="Implementation" \
		--goclay_opt=force=false \
		--goclay_opt=swagger=false \
		--goclay_opt=tests=true \
    pb/answerer/answerer.proto \
    pb/greeter/greeter.proto
