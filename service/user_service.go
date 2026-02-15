package service

import (
	"context"
	"errors"
	"user-management-api/models"
	"user-management-api/repository"
	"user-management-api/utils"

	"go.mongodb.org/mongo-driver/mongo"
)

type UserService interface {
	SignIn(ctx context.Context, email, password string) (*models.SignInResponse, error)
	GetUser(ctx context.Context, id string) (*models.User, error)
	UpdateUser(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.User, error)
	ListUsers(ctx context.Context, emailSearch string) ([]models.User, error)
	CreateUser(ctx context.Context, email, password, name string) (*models.User, error)
}

type userService struct {
	repo      repository.UserRepository
	jwtSecret string
}

func NewUserService(repo repository.UserRepository, jwtSecret string) UserService {
	return &userService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *userService) SignIn(ctx context.Context, email, password string) (*models.SignInResponse, error) {
	if email == "" || password == "" {
		return nil, errors.New("email and password are required")
	}

	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if !utils.CheckPassword(password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	token, err := utils.GenerateToken(user.ID.Hex(), user.Email, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &models.SignInResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *userService) GetUser(ctx context.Context, id string) (*models.User, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return user, nil
}

func (s *userService) UpdateUser(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.User, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	if req.Name == "" && req.Email == "" {
		return nil, errors.New("at least one field (name or email) must be provided")
	}

	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	err = s.repo.Update(ctx, id, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) ListUsers(ctx context.Context, emailSearch string) ([]models.User, error) {
	users, err := s.repo.List(ctx, emailSearch)
	if err != nil {
		return nil, err
	}

	if users == nil {
		users = []models.User{}
	}

	return users, nil
}

func (s *userService) CreateUser(ctx context.Context, email, password, name string) (*models.User, error) {
	if email == "" || password == "" || name == "" {
		return nil, errors.New("email, password, and name are required")
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:    email,
		Password: hashedPassword,
		Name:     name,
	}

	err = s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
