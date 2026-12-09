package middleware

import (
	"clean_arch_starter/adapter/api_fiber/handlers"
	"clean_arch_starter/adapter/api_fiber/presenter"
	"clean_arch_starter/internal/domain"
	"errors"

	"github.com/gofiber/fiber/v3"
)

// Authentication failure message
const authFailed = "authentication failed"

func Auth(deps handlers.UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		// Get the Apikey from `Apikey` header
		apikeyStr := ctx.Get("Apikey")
		if apikeyStr == "" {
			ctx.Status(401).JSON(presenter.Response{Message: authFailed})
			return nil
		}

		// Fetch the apikey from database
		// and validate the apikey
		apikey, err := deps.ApiKeyService.Authenticate(ctx.Context(), apikeyStr)
		if err != nil {
			if errors.Is(err, domain.ErrInternalServer) {
				ctx.Status(500)
			} else {
				ctx.Status(401)
			}
			ctx.JSON(presenter.Response{Message: err.Error()})
			return nil
		}

		// Get the apikey's user
		user, err := deps.UserService.GetUserById(ctx.Context(), apikey.UserID)
		if err != nil {
			if errors.Is(err, domain.ErrInternalServer) {
				ctx.Status(500)
			} else {
				ctx.Status(401)
			}
			ctx.JSON(presenter.Response{Message: authFailed})
			return nil
		}

		// Store the user data to request scope context
		ctx.Locals("user", user)
		return ctx.Next()
	}
}
