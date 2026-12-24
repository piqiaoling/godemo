//go:build ignore

// 用纯 Go 的 protocompile 编译 proto，并驱动 protoc-gen-go / protoc-gen-go-grpc 生成代码。
// 运行: go run ./stage07-microservice/go/ex01-grpc/gen/main.go
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/bufbuild/protocompile"
	"github.com/bufbuild/protocompile/protoutil"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

func main() {
	root, err := filepath.Abs("stage07-microservice/go/ex01-grpc")
	if err != nil {
		panic(err)
	}
	protoPath := filepath.Join(root, "proto/todo/v1/todo.proto")
	compiler := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
			ImportPaths: []string{filepath.Join(root, "proto")},
		}),
	}
	files, err := compiler.Compile(context.Background(), "todo/v1/todo.proto")
	if err != nil {
		panic(err)
	}
	var descriptors []*descriptorpb.FileDescriptorProto
	for _, f := range files {
		descriptors = append(descriptors, protoutil.ProtoFromFileDescriptor(f))
	}
	_ = protoPath

	outDir := filepath.Join(root, "gen/todov1")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	gopath := os.Getenv("GOPATH")
	if gopath == "" {
		gopath = filepath.Join(os.Getenv("USERPROFILE"), "go")
	}
	plugins := []string{"protoc-gen-go", "protoc-gen-go-grpc"}
	for _, plugin := range plugins {
		req := &pluginpb.CodeGeneratorRequest{
			FileToGenerate: []string{"todo/v1/todo.proto"},
			ProtoFile:      descriptors,
			Parameter:      proto.String("paths=source_relative"),
		}
		data, err := proto.Marshal(req)
		if err != nil {
			panic(err)
		}
		cmd := exec.Command(filepath.Join(gopath, "bin", plugin+".exe"))
		cmd.Stdin = bytes.NewReader(data)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			panic(fmt.Sprintf("%s: %v: %s", plugin, err, stderr.String()))
		}
		var resp pluginpb.CodeGeneratorResponse
		if err := proto.Unmarshal(stdout.Bytes(), &resp); err != nil {
			panic(err)
		}
		if resp.Error != nil {
			panic(*resp.Error)
		}
		for _, f := range resp.File {
			target := filepath.Join(outDir, filepath.Base(f.GetName()))
			if err := os.WriteFile(target, []byte(f.GetContent()), 0o644); err != nil {
				panic(err)
			}
			fmt.Println("generated", target)
		}
	}
}
