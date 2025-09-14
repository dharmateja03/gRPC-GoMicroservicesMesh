// services/user-service/internal/service/repository.go
package service

import (
	"errors"
	"sync"
	"github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/internal/model"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *model.User) error
	GetByID(id string) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
	Update(user *model.User) error
	Delete(id string) error
	List() ([]*model.User, error)
}

// InMemoryUserRepository implements UserRepository using in-memory storage
type InMemoryUserRepository struct {
	users    map[string]*model.User
	byEmail  map[string]*model.User
	mutex    sync.RWMutex
}

// NewInMemoryUserRepository creates a new in-memory user repository
func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users:   make(map[string]*model.User),
		byEmail: make(map[string]*model.User),
	}
}

// Create adds a new user to the repository
func (r *InMemoryUserRepository) Create(user *model.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check if user with email already exists
	if _, exists := r.byEmail[user.Email]; exists {
		return ErrUserAlreadyExists
	}

	// Add user to both maps
	r.users[user.ID] = user
	r.byEmail[user.Email] = user
	return nil
}

// GetByID retrieves a user by ID
func (r *InMemoryUserRepository) GetByID(id string) (*model.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetByEmail retrieves a user by email
func (r *InMemoryUserRepository) GetByEmail(email string) (*model.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.byEmail[email]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// Update modifies an existing user
func (r *InMemoryUserRepository) Update(user *model.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check if user exists
	existingUser, exists := r.users[user.ID]
	if !exists {
		return ErrUserNotFound
	}

	// If email is being changed, check for conflicts
	if user.Email != existingUser.Email {
		if _, emailExists := r.byEmail[user.Email]; emailExists {
			return ErrUserAlreadyExists
		}
		// Remove old email mapping
		delete(r.byEmail, existingUser.Email)
	}

	// Update both maps
	r.users[user.ID] = user
	r.byEmail[user.Email] = user
	return nil
}

// Delete removes a user from the repository
func (r *InMemoryUserRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	user, exists := r.users[id]
	if !exists {
		return ErrUserNotFound
	}

	// Remove from both maps
	delete(r.users, id)
	delete(r.byEmail, user.Email)
	return nil
}

// List returns all users
func (r *InMemoryUserRepository) List() ([]*model.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	users := make([]*model.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}
	return users, nil
}
