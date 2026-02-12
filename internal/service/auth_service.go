package service

import (
	models "auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/pkg/hash"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	UserRepo *repository.UserRepository
}

func (s *AuthService) Register(user models.User) error {
	_, err := s.UserRepo.FindByEmail(user.Email)
	if err == nil {
		return errors.New("email already exists")
	}

	user.Password, _ = hash.HashPassword(user.Password)
	return s.UserRepo.Create(user)
}

// Login sekarang menghasilkan JWT
func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	if !hash.CheckPasswordHash(password, user.Password) {
		return "", errors.New("invalid email or password")
	}

	// Buat token JWT
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("JWT secret not set")
	}

	// Expire time
	expire := time.Now().Add(time.Hour) // default 1 jam

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     expire.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}