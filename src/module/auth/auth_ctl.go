package auth

import (
	"gofiber-mongo-app/src/module/user"
	"gofiber-mongo-app/src/utils"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authService *AuthService
}

func NewAuthController() *AuthController {
	return &AuthController{
		authService: NewAuthService(),
	}
}

func (c *AuthController) Register(ctx *fiber.Ctx) error {
	var req user.CreateUserRequest
	if err := ctx.BodyParser(&req); err != nil {
		utils.Error("Failed to parse registration request: %v", err)
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	utils.Info("User registration attempt for email: %s", req.Email)
	response, err := c.authService.Register(ctx.Context(), &req)
	if err != nil {
		utils.Error("Registration failed for email %s: %v", req.Email, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	utils.Info("User registered successfully: %s", req.Email)
	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
		"data":    response,
	})
}

func (c *AuthController) Login(ctx *fiber.Ctx) error {
	var req user.LoginRequest
	if err := ctx.BodyParser(&req); err != nil {
		utils.Error("Failed to parse login request: %v", err)
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	utils.Info("Login attempt for email: %s", req.Email)
	response, err := c.authService.Login(ctx.Context(), &req)
	if err != nil {
		utils.Warn("Login failed for email %s: %v", req.Email, err)
		return ctx.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	utils.Info("Login successful for email: %s", req.Email)
	return ctx.JSON(fiber.Map{
		"message": "Login successful",
		"data":    response,
	})
}

func (c *AuthController) GetProfile(ctx *fiber.Ctx) error {
	userID := ctx.Locals("userID").(string)

	profile, err := c.authService.GetProfile(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get profile",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "Profile retrieved successfully",
		"data":    profile,
	})
}
