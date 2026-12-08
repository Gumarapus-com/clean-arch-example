package apifiber

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"

	"clean_arch_starter/adapter/api_fiber/handlers"
	"clean_arch_starter/adapter/api_fiber/middleware"
	"clean_arch_starter/adapter/api_fiber/presenter"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/usecase"
)

func NewApp(
	ucApiKey usecase.ApiKeyService,
	ucUser usecase.UserService,
	ucTodo usecase.TodoService,
) *fiber.App {
	deps := handlers.UseCasesDependencies{
		ApiKeyService: ucApiKey,
		UserService:   ucUser,
		TodoService:   ucTodo,
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			// Status code defaults to 500
			code := fiber.StatusInternalServerError

			// Retrieve the custom status code if it's a *fiber.Error
			var e *fiber.Error
			if errors.Is(err, domain.ErrNotFound) {
				code = 404
			} else if errors.As(err, &e) && e != nil {
				code = e.Code
			}

			ctx.Status(code).JSON(presenter.Response{Message: err.Error()})
			return nil
		},
	})
	app.Use(logger.New())

	app.Post("/login", handlers.Login(deps))
	app.Post("/register", handlers.Register(deps))

	// For readibility, use nested scope of routers
	protected := app.Group("/", middleware.Auth(deps))
	{
		protected.Get("/profile", handlers.GetProfile(deps))

		task_router := protected.Group("/todo")
		{
			task_router.Get("", handlers.GetTodoList(deps))
			task_router.Post("", handlers.CreateTodo(deps))
			task_router.Get("/:id", handlers.GetTodo(deps))
			task_router.Post("/:id/done", handlers.SetAsDone(deps))
		}
	}

	return app
}
