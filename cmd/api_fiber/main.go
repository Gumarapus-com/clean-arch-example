package main

import (
	"log"

	apifiber "clean_arch_starter/adapter/api_fiber"
	"clean_arch_starter/driver"
	"clean_arch_starter/driver/db"
	"clean_arch_starter/internal/usecase"
)

func main() {
	// Driver alternative
	// memorytorage := driver.NewMemoryStorage()
	// userRepo := memory.NewUserRepository(memorytorage)
	// apikeyRepo := memory.NewApiKeyRepository(memorytorage)
	// todoRepo := memory.NewTodoListRepository(memorytorage)

	dbDriver := driver.NewDB("sqlite3", "sqlite.db")
	apikeyRepo := db.NewApikeyRepository(dbDriver)
	userRepo := db.NewUserRepository(dbDriver)
	todoRepo := db.NewTodoRepository(dbDriver)

	todoSrv := usecase.NewTodoService(todoRepo)
	userSrv := usecase.NewUserService(userRepo)
	apikeySrv := usecase.NewApikeyService(apikeyRepo, userRepo)

	app := apifiber.NewApp(apikeySrv, userSrv, todoSrv)

	log.Fatal(app.Listen(":3000"))
}
