package handlers

import (
	"clean_arch_starter/adapter/api_fiber/presenter"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/usecase"
	"errors"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func GetTodoList(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		user := ctx.Locals("user").(*domain.User)

		todoList, err := deps.TodoService.GetByUserId(ctx.Context(), user.Id)
		if err != nil {
			return err
		}

		ctx.Status(200).JSON(presenter.Response{
			Message: "Todo list",
			Success: true,
			Data:    todoList,
		})

		return nil
	}
}

func CreateTodo(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		user := ctx.Locals("user").(*domain.User)

		var jsonReq usecase.CreateTodoInput
		if err := ctx.Bind().JSON(&jsonReq); err != nil {
			ctx.Status(400).JSON(presenter.Response{Message: err.Error()})
			return nil
		}
		jsonReq.UserID = user.Id

		todo, err := deps.TodoService.Create(ctx.Context(), jsonReq)
		if err != nil {
			return err
		}

		ctx.Status(201).JSON(presenter.Response{
			Message: "Create todo",
			Success: true,
			Data:    todo,
		})

		return nil
	}
}

func GetTodo(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		todoId, err := strconv.Atoi(ctx.Params("id"))
		if err != nil {
			ctx.Status(404).JSON(presenter.Response{Message: "not found"})
			return nil
		}
		user := ctx.Locals("user").(*domain.User)

		todo, err := deps.TodoService.Get(ctx.Context(), todoId)
		if err != nil {
			return err
		}
		if todo.UserID != user.Id {
			return domain.ErrNotFound
		}

		ctx.Status(200).JSON(presenter.Response{
			Message: "Todo",
			Success: true,
			Data:    todo,
		})

		return nil
	}
}

func SetAsDone(deps UseCasesDependencies) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		todoId, err := strconv.Atoi(ctx.Params("id"))
		if err != nil {
			ctx.Status(404).JSON(presenter.Response{Message: "not found"})
			return nil
		}

		todo, err := deps.TodoService.Get(ctx.Context(), todoId)
		if err != nil {
			fmt.Println("Get not found")
			return err
		}

		user := ctx.Locals("user").(*domain.User)
		// Not the owner
		if todo.UserID != user.Id {
			fmt.Println("not the owner")
			return domain.ErrNotFound
		}

		err = deps.TodoService.SetAsDone(ctx.Context(), todo.Id)
		if err != nil {
			if errors.Is(err, domain.ErrTodoAlreadyDone) {
				ctx.Status(400).JSON(presenter.Response{Message: "already done"})
				return nil
			}
			return err
		}

		// Get the updated data
		todo, err = deps.TodoService.Get(ctx.Context(), todoId)
		if err != nil {
			return err
		}

		ctx.Status(201).JSON(presenter.Response{
			Message: "Todo marked as done",
			Success: true,
			Data:    todo,
		})

		return nil
	}
}
