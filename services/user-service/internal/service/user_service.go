// services/user-service/internal/service/user_service.go
package service

import (
	"fmt"
	"log"
	"strings"
	"github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/internal/model"
)

// UserService handles business logic for user operations
type UserService struct {
	repo UserRepository
}

// NewUserService creates a new UserService
func NewUserService(repo UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

// CreateUser creates a new user with validation
func (s *UserService) CreateUser(email, name string) (*model.User, error) {
	// Validate input
	if err := s.validateEmail(email); err != nil {
		return nil, err
	}
	if err := s.validateName(name); err != nil {
		return nil, err
	}

	// Create user model
	user := model.NewUser(email, name)

	// Save to repository
	if err := s.repo.Create(user); err != nil {
		log.Printf("Failed to create user: %v", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	log.Printf("Created user: %s (%s)", user.Name, user.Email)
	return user, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id string) (*model.User, error) {
	if id == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	user, err := s.repo.GetByID(id)
	if err != nil {
		log.Printf("Failed to get user %s: %v", id, err)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(id, email, name string) (*model.User, error) {
	if id == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	// Get existing user
	user, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Validate new values if provided
	if email != "" {
		if err := s.validateEmail(email); err != nil {
			return nil, err
		}
	}
	if name != "" {
		if err := s.validateName(name); err != nil {
			return nil, err
		}
	}

	// Update user
	user.Update(email, name)

	// Save changes
	if err := s.repo.Update(user); err != nil {
		log.Printf("Failed to update user %s: %v", id, err)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	log.Printf("Updated user: %s (%s)", user.Name, user.Email)
	return user, nil
}

// DeleteUser removes a user
func (s *UserService) DeleteUser(id string) error {
	if id == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	// Check if user exists
	user, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Delete user
	if err := s.repo.Delete(id); err != nil {
		log.Printf("Failed to delete user %s: %v", id, err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	log.Printf("Deleted user: %s (%s)", user.Name, user.Email)
	return nil
}

// GetUserByEmail retrieves a user by email (useful for authentication)
func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	if err := s.validateEmail(email); err != nil {
		return nil, err
	}

	user, err := s.repo.GetByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

// ListUsers returns all users (for admin purposes)
func (s *UserService) ListUsers() ([]*model.User, error) {
	users, err := s.repo.List()
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return users, nil
}

// validateEmail validates email format
func (s *UserService) validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return fmt.Errorf("invalid email format")
	}
	if len(email) > 254 {
		return fmt.Errorf("email too long")
	}
	return nil
}

// validateName validates user name
func (s *UserService) validateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if len(name) > 100 {
		return fmt.Errorf("name too long")
	}
	return nil
}
