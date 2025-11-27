package controller

import (
	"strconv"

	"github.com/adityavhlvy/go-fiber-clean-template/internal/model"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/usecase"
	"github.com/gofiber/fiber/v3"
)

type UserController struct {
	userUC usecase.UserUsecase
}

func NewUserController(userUC usecase.UserUsecase) *UserController {
	return &UserController{userUC: userUC}
}

func (c *UserController) Create(ctx fiber.Ctx) error {
	var req model.CreateUserRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	res, err := c.userUC.Create(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse{
		Code:    fiber.StatusCreated,
		Status:  "CREATED",
		Message: "User created successfully",
		Data:    res,
	})
}

func (c *UserController) FindByID(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid user ID",
		})
	}

	res, err := c.userUC.FindByID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse{
			Code:    fiber.StatusNotFound,
			Status:  "NOT_FOUND",
			Message: err.Error(),
		})
	}

	return ctx.JSON(model.WebResponse{
		Code:   fiber.StatusOK,
		Status: "OK",
		Data:   res,
	})
}

func (c *UserController) FindAll(ctx fiber.Ctx) error {
	limit := 10
	if l := ctx.Query("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil {
			limit = val
		}
	}

	offset := 0
	if o := ctx.Query("offset"); o != "" {
		if val, err := strconv.Atoi(o); err == nil {
			offset = val
		}
	}

	res, err := c.userUC.FindAll(ctx.Context(), limit, offset)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: err.Error(),
		})
	}

	return ctx.JSON(model.WebResponse{
		Code:   fiber.StatusOK,
		Status: "OK",
		Data:   res,
	})
}

func (c *UserController) Update(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid user ID",
		})
	}

	var req model.UpdateUserRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid request body",
			Error:   err.Error(),
		})
	}

	res, err := c.userUC.Update(ctx.Context(), id, &req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: err.Error(),
		})
	}

	return ctx.JSON(model.WebResponse{
		Code:    fiber.StatusOK,
		Status:  "OK",
		Message: "User updated successfully",
		Data:    res,
	})
}

func (c *UserController) SoftKill(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid user ID",
		})
	}

	if err := c.userUC.SoftKill(ctx.Context(), id); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: err.Error(),
		})
	}

	return ctx.JSON(model.WebResponse{
		Code:    fiber.StatusOK,
		Status:  "OK",
		Message: "User soft deleted successfully",
	})
}

func (c *UserController) HardKill(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid user ID",
		})
	}

	if err := c.userUC.HardKill(ctx.Context(), id); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: err.Error(),
		})
	}

	return ctx.JSON(model.WebResponse{
		Code:    fiber.StatusOK,
		Status:  "OK",
		Message: "User hard deleted successfully",
	})
}

func (c *UserController) Restore(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse{
			Code:    fiber.StatusBadRequest,
			Status:  "BAD_REQUEST",
			Message: "Invalid user ID",
		})
	}

	if err := c.userUC.Restore(ctx.Context(), id); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse{
			Code:    fiber.StatusInternalServerError,
			Status:  "INTERNAL_SERVER_ERROR",
			Message: err.Error(),
		})
	}

	return ctx.JSON(model.WebResponse{
		Code:    fiber.StatusOK,
		Status:  "OK",
		Message: "User restored successfully",
	})
}
