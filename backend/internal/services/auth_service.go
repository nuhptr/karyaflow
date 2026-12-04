package services

import (
	"errors"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
)

// AuthService coordinates user registration, authentication, and session lifecycle.
type AuthService struct {
	users  repositories.UserRepository
	hasher PasswordHasher
	tokens TokenService
}

// NewAuthService wires an AuthService with its injected dependencies.
func NewAuthService(u repositories.UserRepository, h PasswordHasher, t TokenService) *AuthService {
	return &AuthService{users: u, hasher: h, tokens: t}
}

func (s *AuthService) Register(req models.RegisterRequest) (models.AuthResponse, error) {
	name, err := ValidateRequired(req.Name, "name", 100)
	if err != nil {
		return models.AuthResponse{}, err
	}
	email, err := ValidateEmail(req.Email)
	if err != nil {
		return models.AuthResponse{}, err
	}
	if err := ValidatePassword(req.Password); err != nil {
		return models.AuthResponse{}, err
	}
	hash, err := s.hasher.Hash(req.Password)
	if err != nil {
		return models.AuthResponse{}, err
	}
	user, err := s.users.CreateUser(models.User{
		Name: name, Email: email, PasswordHash: hash,
	})
	if err != nil {
		if errors.Is(err, repositories.ErrConflict) {
			return models.AuthResponse{}, ErrConflict
		}
		return models.AuthResponse{}, err
	}
	token, err := s.tokens.Generate(user.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Login(req models.LoginRequest) (models.AuthResponse, error) {
	email, err := ValidateEmail(req.Email)
	if err != nil {
		return models.AuthResponse{}, ErrUnauthorized
	}
	if req.Password == "" {
		return models.AuthResponse{}, ErrUnauthorized
	}
	user, err := s.users.FindUserByEmail(email)
	if err != nil || !s.hasher.Verify(req.Password, user.PasswordHash) {
		return models.AuthResponse{}, ErrUnauthorized
	}
	token, err := s.tokens.Generate(user.ID)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Logout(token string) {
	if token != "" {
		s.tokens.Revoke(token)
	}
}

func (s *AuthService) Me(userID int64) (models.User, error) {
	user, err := s.users.FindUserByID(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return models.User{}, ErrNotFound
		}
		return models.User{}, err
	}
	return user, nil
}
