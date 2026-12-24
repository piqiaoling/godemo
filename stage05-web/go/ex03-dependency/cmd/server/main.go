package main

import (
	"net/http"

	"godemo/stage05-web/go/ex03-dependency/handler"
	"godemo/stage05-web/go/ex03-dependency/repository"
	"godemo/stage05-web/go/ex03-dependency/service"
)

func main() {
	// 依赖在组装处注入，handler/service 都不依赖全局变量
	svc := service.New(repository.NewMemoryRepo())
	_ = http.ListenAndServe(":8080", handler.New(svc).Router())
}
