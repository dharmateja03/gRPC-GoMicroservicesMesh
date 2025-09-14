// services/user-service/internal/service/user_service_test.go
package service

import (
	"testing"
)

func TestUserService_CreateUser(t *testing.T) {
	// Setup
	repo := NewInMemoryUserRepository()
	service := NewUserService(repo)

	tests := []struct {
		name      string
		email     string
		userName  string
		wantError bool
	}{
		{
			name:      "Valid user creation",
			email:     "test@example.com",
			userName:  "Test User",
			wantError: false,
		},
		{
			name:      "Empty email",
			email:     "",
			userName:  "Test User",
			wantError: true,
		},
		{
			name:      "Empty name",
			email:     "test@example.com",
			userName:  "",
			wantError: true,
		},
		{
			name:      "Invalid email format",
			email:     "invalid-email",
			userName:  "Test User",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := service.CreateUser(tt.email, tt.userName)

			if tt.wantError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if user == nil {
				t.Errorf("Expected user but got nil")
				return
			}

			if user.Email != tt.email {
				t.Errorf("Expected email %s, got %s", tt.email, user.Email)
			}

			if user.Name != tt.userName {
				t.Errorf("Expected name %s, got %s", tt.userName, user.Name)
			}

			if user.ID == "" {
				t.Errorf("Expected non-empty ID")
			}
		})
	}
}

func TestUserService_DuplicateEmail(t *testing.T) {
	repo := NewInMemoryUserRepository()
	service := NewUserService(repo)

	// Create first user
	_, err := service.CreateUser("test@example.com", "User One")
	if err != nil {
		t.Fatalf("Failed to create first user: %v", err)
	}

	// Try to create second user with same email
	_, err = service.CreateUser("test@example.com", "User Two")
	if err == nil {
		t.Errorf("Expected error for duplicate email but got none")
	}
}

func TestUserService_GetUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	service := NewUserService(repo)

	// Create a user
	createdUser, err := service.CreateUser("test@example.com", "Test User")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Get the user
	retrievedUser, err := service.GetUser(createdUser.ID)
	if err != nil {
		t.Fatalf("Failed to get user: %v", err)
	}

	if retrievedUser.ID != createdUser.ID {
		t.Errorf("Expected ID %s, got %s", createdUser.ID, retrievedUser.ID)
	}

	// Try to get non-existent user
	_, err = service.GetUser("non-existent-id")
	if err == nil {
		t.Errorf("Expected error for non-existent user but got none")
	}
}

func TestUserService_UpdateUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	service := NewUserService(repo)

	// Create a user
	createdUser, err := service.CreateUser("test@example.com", "Test User")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Update the user
	updatedUser, err := service.UpdateUser(createdUser.ID, "updated@example.com", "Updated User")
	if err != nil {
		t.Fatalf("Failed to update user: %v", err)
	}

	if updatedUser.Email != "updated@example.com" {
		t.Errorf("Expected email updated@example.com, got %s", updatedUser.Email)
	}

	if updatedUser.Name != "Updated User" {
		t.Errorf("Expected name 'Updated User', got %s", updatedUser.Name)
	}

	// Verify update persisted
	retrievedUser, err := service.GetUser(createdUser.ID)
	if err != nil {
		t.Fatalf("Failed to retrieve updated user: %v", err)
	}

	if retrievedUser.Email != "updated@example.com" {
		t.Errorf("Update did not persist")
	}
}

func TestUserService_DeleteUser(t *testing.T) {
	repo := NewInMemoryUserRepository()
	service := NewUserService(repo)

	// Create a user
	createdUser, err := service.CreateUser("test@example.com", "Test User")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Delete the user
	err = service.DeleteUser(createdUser.ID)
	if err != nil {
		t.Fatalf("Failed to delete user: %v", err)
	}

	// Verify user is deleted
	_, err = service.GetUser(createdUser.ID)
	if err == nil {
		t.Errorf("Expected error when getting deleted user but got none")
	}

	// Try to delete non-existent user
	err = service.DeleteUser("non-existent-id")
	if err == nil {
		t.Errorf("Expected error for deleting non-existent user but got none")
	}
}
