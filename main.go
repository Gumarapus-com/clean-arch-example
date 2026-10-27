package main

import (
	"context"
	"log"
	"net/http"

	"clean_arch_starter/adapter/api"
	infrastructure "clean_arch_starter/infra"
	"clean_arch_starter/infra/sqlite"
	"clean_arch_starter/pkg/usecase"
)

func main() {
	dbUrl := "./db.sqlite"
	db := infrastructure.GetDB(dbUrl)

	ctx := context.Background()

	todoRepo := sqlite.NewTodoListRepository(db)
	userRepo := sqlite.NewUserRepository(db)

	todoSrv := usecase.NewTodoListService(ctx, todoRepo)
	userSrv := usecase.NewUserService(ctx, userRepo)

	apiRouters := api.NewWebAPIApp(todoSrv, userSrv)

	log.Println("Serving HTTP http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", apiRouters))
}
