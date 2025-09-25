package main

import (
	"userservice/handler"
	"userservice/serve"
	"userservice/storage"
)

func main() {
    memStorage := storage.NewMemoryStorage()
    userHandler := handler.NewUserHandler(memStorage)
    serve.StartGRPCServer(userHandler, ":50051")
}
