package handlers

import (
	"clean_arch_starter/adapter/api_fiber/presenter"

	"github.com/gofiber/fiber/v3"
)

func GetProfile(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		user := ctx.Locals("user")
		ctx.Status(201).JSON(presenter.Response{
			Message: "Get profile",
			Success: true,
			Data:    user,
		})
		return nil
	}
}
