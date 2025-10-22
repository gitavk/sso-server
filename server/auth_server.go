package server

import (
	"context"
	"time"

	pb "github.com/gitavk/sso-proto/auth"
	"github.com/golang-jwt/jwt/v5"
)

const jwtSecret = "your-secret-key-change-in-production"

type AuthServer struct {
	pb.UnimplementedAuthServiceServer
}

func (s *AuthServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	// Hardcoded credentials
	if req.Username != "admin" || req.Password != "password123" {
		return &pb.LoginResponse{
			Token: "",
			Error: "Invalid username or password",
		}, nil
	}

	// Create JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": req.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
		"iat":      time.Now().Unix(),
	})

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return &pb.LoginResponse{
			Token: "",
			Error: "Failed to generate token",
		}, nil
	}

	return &pb.LoginResponse{
		Token: tokenString,
		Error: "",
	}, nil
}
