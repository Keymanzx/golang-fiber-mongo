package user

import (
	"context"
	"gofiber-mongo-app/src/model"
)

type UserService struct {
	repo *UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		repo: NewUserRepository(),
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password, // This should be hashed before calling this method
	}

	createdUser, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.toUserResponse(createdUser), nil
}

func (s *UserService) CreateUserWithPassword(ctx context.Context, req *CreateUserRequest, hashedPassword string) (*UserResponse, error) {
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	createdUser, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.toUserResponse(createdUser), nil
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toUserResponse(user), nil
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]*UserResponse, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var responses []*UserResponse
	for _, user := range users {
		responses = append(responses, s.toUserResponse(user))
	}

	return responses, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id string, req *UpdateUserRequest) (*UserResponse, error) {
	existingUser, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update only provided fields
	if req.Name != "" {
		existingUser.Name = req.Name
	}
	if req.Email != "" {
		existingUser.Email = req.Email
	}

	updatedUser, err := s.repo.Update(ctx, id, existingUser)
	if err != nil {
		return nil, err
	}

	return s.toUserResponse(updatedUser), nil
}

func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *UserService) toUserResponse(user *model.User) *UserResponse {
	return &UserResponse{
		ID:        user.ID.Hex(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (s *UserService) ToUserResponse(user *model.User) *UserResponse {
	return s.toUserResponse(user)
}
