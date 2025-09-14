// services/user-service/internal/handler/user_handler.go
package handler

import (
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/internal/model"
	"github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/internal/service"
	pb "github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/proto"
)

// UserHandler implements the gRPC UserService
type UserHandler struct {
	pb.UnimplementedUserServiceServer
	userService *service.UserService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser handles user creation requests
func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	log.Printf("CreateUser request: email=%s, name=%s", req.Email, req.Name)

	// Validate request
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	// Create user through service
	user, err := h.userService.CreateUser(req.Email, req.Name)
	if err != nil {
		if err == service.ErrUserAlreadyExists {
			return nil, status.Error(codes.AlreadyExists, "user with this email already exists")
		}
		log.Printf("CreateUser error: %v", err)
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	// Convert to protobuf and return
	return &pb.CreateUserResponse{
		User: h.modelToProto(user),
	}, nil
}

// GetUser handles user retrieval requests
func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	log.Printf("GetUser request: id=%s", req.Id)

	// Validate request
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	// Get user through service
	user, err := h.userService.GetUser(req.Id)
	if err != nil {
		if err == service.ErrUserNotFound {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		log.Printf("GetUser error: %v", err)
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	// Convert to protobuf and return
	return &pb.GetUserResponse{
		User: h.modelToProto(user),
	}, nil
}

// UpdateUser handles user update requests
func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	log.Printf("UpdateUser request: id=%s, email=%s, name=%s", req.Id, req.Email, req.Name)

	// Validate request
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	// Update user through service
	user, err := h.userService.UpdateUser(req.Id, req.Email, req.Name)
	if err != nil {
		if err == service.ErrUserNotFound {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		if err == service.ErrUserAlreadyExists {
			return nil, status.Error(codes.AlreadyExists, "user with this email already exists")
		}
		log.Printf("UpdateUser error: %v", err)
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	// Convert to protobuf and return
	return &pb.UpdateUserResponse{
		User: h.modelToProto(user),
	}, nil
}

// DeleteUser handles user deletion requests
func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	log.Printf("DeleteUser request: id=%s", req.Id)

	// Validate request
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	// Delete user through service
	err := h.userService.DeleteUser(req.Id)
	if err != nil {
		if err == service.ErrUserNotFound {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		log.Printf("DeleteUser error: %v", err)
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	// Return success
	return &pb.DeleteUserResponse{
		Success: true,
	}, nil
}

// modelToProto converts a model.User to protobuf User
func (h *UserHandler) modelToProto(user *model.User) *pb.User {
	return &pb.User{
		Id:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
