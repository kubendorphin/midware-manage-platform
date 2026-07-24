package service

import (
	"errors"

	"github.com/kubendorphin/midware-mgmt/internal/config"
	"github.com/kubendorphin/midware-mgmt/internal/model"
	"github.com/kubendorphin/midware-mgmt/internal/repository"
	"github.com/kubendorphin/midware-mgmt/internal/util"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepository
	config   *config.Config
}

func NewAuthService(userRepo *repository.UserRepository, config *config.Config) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		config:   config,
	}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token       string   `json:"token"`
	User        UserInfo `json:"user"`
	Permissions []string `json:"permissions"`
}

type UserInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func (s *AuthService) Login(req *LoginRequest) (*LoginResponse, error) {
	// Get user by username
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid username or password")
		}
		return nil, err
	}

	// Check password
	if !util.CheckPassword(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid username or password")
	}

	// Generate JWT token
	token, err := util.GenerateToken(
		user.ID,
		user.Username,
		user.Role,
		s.config.JWTSecret,
		s.config.JWTExpireDuration(),
	)
	if err != nil {
		return nil, err
	}

	// Get user permissions
	var permissionCodes []string
	if user.Role != "admin" {
		permissions, err := s.userRepo.GetPermissions(user.ID)
		if err != nil {
			return nil, err
		}
		for _, perm := range permissions {
			permissionCodes = append(permissionCodes, perm.Code)
		}
	}

	return &LoginResponse{
		Token: token,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
		},
		Permissions: permissionCodes,
	}, nil
}
