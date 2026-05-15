package service

import (
	"errors"

	"api-go-fiber/internal/domain/dto"
	"api-go-fiber/internal/domain/model"
	"api-go-fiber/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService handles user business logic.
type UserService struct {
	repo repository.UserRepository
}

// NewUserService creates a new UserService.
func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser validates input, hashes the password, and creates a new user.
func (s *UserService) CreateUser(req *dto.CreateUserRequest) (*dto.UserResponse, error) {
	// Check if email already exists
	existing, _ := s.repo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	if err := s.repo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return s.toResponse(user), nil
}

// GetAllUsers returns a paginated list of users.
func (s *UserService) GetAllUsers(page, limit int) ([]dto.UserResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := s.repo.FindAll(page, limit)
	if err != nil {
		return nil, 0, errors.New("failed to fetch users")
	}

	var responses []dto.UserResponse
	for _, user := range users {
		responses = append(responses, *s.toResponse(&user))
	}

	return responses, total, nil
}

// GetUserByID retrieves a single user by ID.
func (s *UserService) GetUserByID(id uint) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to fetch user")
	}

	return s.toResponse(user), nil
}

// UpdateUser updates an existing user's fields.
func (s *UserService) UpdateUser(id uint, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to fetch user")
	}

	// Check if updated email conflicts with another user
	if req.Email != "" && req.Email != user.Email {
		existing, _ := s.repo.FindByEmail(req.Email)
		if existing != nil {
			return nil, errors.New("email already registered")
		}
		user.Email = req.Email
	}

	if req.Name != "" {
		user.Name = req.Name
	}

	if err := s.repo.Update(user); err != nil {
		return nil, errors.New("failed to update user")
	}

	return s.toResponse(user), nil
}

// DeleteUser soft-deletes a user by ID.
func (s *UserService) DeleteUser(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return errors.New("failed to fetch user")
	}

	if err := s.repo.Delete(id); err != nil {
		return errors.New("failed to delete user")
	}

	return nil
}

// toResponse maps a User model to a UserResponse DTO.
func (s *UserService) toResponse(user *model.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
