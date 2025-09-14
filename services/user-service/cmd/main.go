// services/user-service/cmd/main.go
package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/internal/handler"
	"github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/internal/service"
	pb "github.com/dharmateja03/gRPC-GoMicroservicesMesh/services/user-service/proto"
)

func main() {
	// Get configuration from environment
	port := getEnv("SERVICE_PORT", "50051")
	serviceName := getEnv("SERVICE_NAME", "user-service")

	log.Printf("Starting %s on port %s", serviceName, port)

	// Initialize dependencies
	userRepo := service.NewInMemoryUserRepository()
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)

	// Register service
	pb.RegisterUserServiceServer(grpcServer, userHandler)

	// Enable gRPC reflection for development/testing
	reflection.Register(grpcServer)

	// Create listener
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down gRPC server...")
		grpcServer.GracefulStop()
	}()

	// Add some sample data for testing
	addSampleData(userService)

	// Start server
	log.Printf("%s listening on :%s", serviceName, port)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve gRPC server: %v", err)
	}
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// loggingInterceptor logs all gRPC calls
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	log.Printf("gRPC call: %s", info.FullMethod)
	resp, err := handler(ctx, req)
	if err != nil {
		log.Printf("gRPC error: %v", err)
	}
	return resp, err
}

// addSampleData adds some initial users for testing
func addSampleData(userService *service.UserService) {
	sampleUsers := []struct {
		email string
		name  string
	}{
		{"john.doe@example.com", "John Doe"},
		{"jane.smith@example.com", "Jane Smith"},
		{"admin@example.com", "Admin User"},
	}

	for _, sample := range sampleUsers {
		user, err := userService.CreateUser(sample.email, sample.name)
		if err != nil {
			log.Printf("Failed to create sample user %s: %v", sample.email, err)
		} else {
			log.Printf("Created sample user: %s (ID: %s)", user.Name, user.ID)
		}
	}
}
