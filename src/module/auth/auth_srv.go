package auth

import (
	"context"
	"errors"
	"gofiber-mongo-app/src/module/user"
	"gofiber-mongo-app/src/utils"

	"go.mongodb.org/mongo-driver/mongo"
)

type AuthService struct {
	userService *user.UserService
	userRepo    *user.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userService: user.NewUserService(),
		userRepo:    user.NewUserRepository(),
	}
}

func (s *AuthService) Register(ctx context.Context, req *user.CreateUserRequest) (*user.LoginResponse, error) {
	// Check if user already exists
	existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user with hashed password
	userResponse, err := s.userService.CreateUserWithPassword(ctx, req, hashedPassword)
	if err != nil {
		return nil, err
	}

	// Generate JWT token
	token, err := utils.GenerateJWT(userResponse.ID, userResponse.Email)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &user.LoginResponse{
		Token: token,
		User:  *userResponse,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *user.LoginRequest) (*user.LoginResponse, error) {
	// Get user by email
	userModel, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("failed to authenticate user")
	}

	// Check password
	if !utils.CheckPassword(req.Password, userModel.Password) {
		return nil, errors.New("invalid email or password")
	}

	// Convert to response format
	userResponse := s.userService.ToUserResponse(userModel)

	// Generate JWT token
	token, err := utils.GenerateJWT(userResponse.ID, userResponse.Email)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &user.LoginResponse{
		Token: token,
		User:  *userResponse,
	}, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID string) (*user.UserResponse, error) {
	return s.userService.GetUserByID(ctx, userID)
}
