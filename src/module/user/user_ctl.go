package user

import (
	"gofiber-mongo-app/src/utils"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserController struct {
	service *UserService
}

func NewUserController() *UserController {
	return &UserController{
		service: NewUserService(),
	}
}

// CreateUser creates a new user
func (c *UserController) CreateUser(ctx *fiber.Ctx) error {
	var req CreateUserRequest
	if err := ctx.BodyParser(&req); err != nil {
		utils.Error("Failed to parse request body: %v", err)
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	utils.Info("Creating new user with email: %s", req.Email)
	user, err := c.service.CreateUser(ctx.Context(), &req)
	if err != nil {
		utils.Error("Failed to create user: %v", err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	utils.Info("User created successfully with ID: %s", user.ID)
	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "User created successfully",
		"data":    user,
	})
}

// GetUser retrieves a user by ID
func (c *UserController) GetUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		utils.Warn("Get user request missing ID parameter")
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "User ID is required",
		})
	}

	utils.Debug("Retrieving user with ID: %s", id)
	user, err := c.service.GetUserByID(ctx.Context(), id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			utils.Warn("User not found with ID: %s", id)
			return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		utils.Error("Failed to get user with ID %s: %v", id, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user",
		})
	}

	utils.Debug("User retrieved successfully with ID: %s", id)
	return ctx.JSON(fiber.Map{
		"message": "User retrieved successfully",
		"data":    user,
	})
}

// GetAllUsers retrieves all users
func (c *UserController) GetAllUsers(ctx *fiber.Ctx) error {
	users, err := c.service.GetAllUsers(ctx.Context())
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get users",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "Users retrieved successfully",
		"data":    users,
	})
}

// UpdateUser updates an existing user
func (c *UserController) UpdateUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "User ID is required",
		})
	}

	var req UpdateUserRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	user, err := c.service.UpdateUser(ctx.Context(), id, &req)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update user",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "User updated successfully",
		"data":    user,
	})
}

// DeleteUser deletes a user by ID
func (c *UserController) DeleteUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "User ID is required",
		})
	}

	err := c.service.DeleteUser(ctx.Context(), id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete user",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "User deleted successfully",
	})
}
