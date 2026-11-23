package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"clean_arch_starter/adapter/api"
	"clean_arch_starter/driver"
	"clean_arch_starter/driver/memory"
	"clean_arch_starter/internal/usecase"
)

func main() {
	// Stop control
	done := make(chan os.Signal, 1)
	defer close(done)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)

	// todoRepo := sqlite.NewTodoListRepository(db)
	// userRepo := sqlite.NewUserRepository(db)

	memorytorage := driver.NewMemoryStorage()
	userRepo := memory.NewUserRepository(memorytorage)
	apikeyRepo := memory.NewApiKeyRepository(memorytorage)
	todoRepo := memory.NewTodoListRepository(memorytorage)

	ctx := context.Background()

	todoSrv := usecase.NewTodoService(ctx, todoRepo)
	userSrv := usecase.NewUserService(ctx, userRepo)
	apikeySrv := usecase.NewApikeyService(ctx, apikeyRepo, userRepo)

	api := api.NewWebAPIApp(apikeySrv, todoSrv, userSrv)
	// grpc := grpc_adapter.NewGrpcServer(apikeySrv, todoSrv, userSrv)

	go func() {
		log.Println("Serving HTTP http://localhost:8080")
		log.Fatal(http.ListenAndServe(":8080", api))
	}()

	// go func() {
	// 	listen, err := net.Listen("tcp", "localhost:8081")
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	log.Println("Serving GRPC http://localhost:8081")
	// 	log.Fatal(grpc.Serve(listen))
	// }()

	log.Println("Press ctrl+c to stop")
	<-done
}
