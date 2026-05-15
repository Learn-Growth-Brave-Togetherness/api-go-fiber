package handler

import (
	"strconv"

	"api-go-fiber/internal/domain/dto"
	"api-go-fiber/internal/service"
	"api-go-fiber/pkg/response"

	"github.com/gofiber/fiber/v3"
)

// UserHandler handles HTTP requests for user operations.
type UserHandler struct {
	service *service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// Create handles POST /api/v1/users
func (h *UserHandler) Create(c fiber.Ctx) error {
	req := new(dto.CreateUserRequest)
	if err := c.Bind().Body(req); err != nil {
		return response.BadRequest(c, "Invalid request body", err.Error())
	}

	// Basic validation
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return response.BadRequest(c, "Name, email, and password are required", nil)
	}

	user, err := h.service.CreateUser(req)
	if err != nil {
		return response.BadRequest(c, err.Error(), nil)
	}

	return response.Created(c, "User created successfully", user)
}

// GetAll handles GET /api/v1/users
func (h *UserHandler) GetAll(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	users, total, err := h.service.GetAllUsers(page, limit)
	if err != nil {
		return response.InternalServerError(c, err.Error())
	}

	return response.Success(c, "Users fetched successfully", fiber.Map{
		"users": users,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetByID handles GET /api/v1/users/:id
func (h *UserHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID", nil)
	}

	user, err := h.service.GetUserByID(uint(id))
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.Success(c, "User fetched successfully", user)
}

// Update handles PUT /api/v1/users/:id
func (h *UserHandler) Update(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID", nil)
	}

	req := new(dto.UpdateUserRequest)
	if err := c.Bind().Body(req); err != nil {
		return response.BadRequest(c, "Invalid request body", err.Error())
	}

	user, err := h.service.UpdateUser(uint(id), req)
	if err != nil {
		if err.Error() == "user not found" {
			return response.NotFound(c, err.Error())
		}
		return response.BadRequest(c, err.Error(), nil)
	}

	return response.Success(c, "User updated successfully", user)
}

// Delete handles DELETE /api/v1/users/:id
func (h *UserHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID", nil)
	}

	if err := h.service.DeleteUser(uint(id)); err != nil {
		if err.Error() == "user not found" {
			return response.NotFound(c, err.Error())
		}
		return response.InternalServerError(c, err.Error())
	}

	return response.Success(c, "User deleted successfully", nil)
}
