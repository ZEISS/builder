package main

//go:generate protoc --plugin=protoc-gen-go=./scripts/protoc-gen-go --plugin=protoc-gen-go-grpc=./scripts/protoc-gen-go-grpc -I. --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative pkg/proto/sparkles.proto
