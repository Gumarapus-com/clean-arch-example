package handlers

import (
	"clean_arch_starter/adapter/api_fiber/presenter"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/usecase"
	"errors"

	"github.com/gofiber/fiber/v3"
)

func Register(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		var jsonReq usecase.CreateUserInput

		if err := ctx.Bind().JSON(&jsonReq); err != nil {
			ctx.Status(400).JSON(presenter.Response{Message: err.Error()})
			return nil
		}

		user, err := deps.UserService.CreateUser(ctx.Context(), jsonReq)
		if err != nil {
			if errors.Is(err, domain.ErrDuplicateEmail) {
				ctx.Status(400)
			} else {
				ctx.Status(500)
			}
			ctx.JSON(presenter.Response{Message: err.Error()})
			return nil
		}
		ctx.Status(201).JSON(presenter.Response{
			Message: "Registration success",
			Success: true,
			Data:    user,
		})
		return nil
	}
}

func Login(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		var jsonReq usecase.LoginInput
		if err := ctx.Bind().JSON(&jsonReq); err != nil {
			ctx.Status(400).JSON(presenter.Response{Message: err.Error()})
			return nil
		}

		user, err := deps.UserService.GetUserByEmail(ctx.Context(), jsonReq.Email)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				ctx.Status(401).JSON(presenter.Response{Message: "authentication failed"})
				return nil
			}
			return err
		}

		if !user.CheckPassword(jsonReq.Password) {
			ctx.Status(401).JSON(presenter.Response{Message: "authentication failed"})
			return nil
		}

		apikey, err := deps.ApiKeyService.Create(ctx.Context(), user.Id)
		if err != nil {
			return err
		}

		ctx.Status(201).JSON(presenter.Response{
			Message: "Login success",
			Success: true,
			Data:    apikey,
		})
		return nil
	}
}
