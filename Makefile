rebuild:
	go build -o terra ./cmd/terra/main.go
	mv terra ${HOME}/go/bin/terra
