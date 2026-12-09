package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	api "clean_arch_starter/adapter/api_nethttp"
	"clean_arch_starter/driver"

	// "clean_arch_starter/driver/db"
	"clean_arch_starter/driver/memory"
	"clean_arch_starter/internal/usecase"
)

func main() {
	// Stop control
	done := make(chan os.Signal, 1)
	defer close(done)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)

	// dbDriver := driver.NewDB("sqlite3", "sqlite.db")
	// apikeyRepo := db.NewApikeyRepository(dbDriver)
	// userRepo := db.NewUserRepository(dbDriver)
	// todoRepo := db.NewTodoRepository(dbDriver)

	memorytorage := driver.NewMemoryStorage()
	userRepo := memory.NewUserRepository(memorytorage)
	apikeyRepo := memory.NewApiKeyRepository(memorytorage)
	todoRepo := memory.NewTodoListRepository(memorytorage)

	todoSrv := usecase.NewTodoService(todoRepo)
	userSrv := usecase.NewUserService(userRepo)
	apikeySrv := usecase.NewApikeyService(apikeyRepo, userRepo)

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
