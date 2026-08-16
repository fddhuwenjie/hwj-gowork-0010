package main

import (
	"log"
	"net/http"

	"microfilm-copy-service/internal/httpapi"
	"microfilm-copy-service/internal/service"
	"microfilm-copy-service/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	svc := service.NewCopyService(memStore)
	handler := httpapi.NewHandler(svc)

	log.Println("微缩胶片复制申请服务启动，监听 :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
