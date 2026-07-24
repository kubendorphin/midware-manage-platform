package service

import (
	"errors"

	"github.com/kubendorphin/midware-mgmt/internal/model"
	"github.com/kubendorphin/midware-mgmt/internal/repository"
	"github.com/kubendorphin/midware-mgmt/internal/util"
	"gorm.io/gorm"
)

type UserService struct {
	userRepo *repository.UserRepository
	permRepo *repository.PermissionRepository
}

func NewUserService(userRepo *repository.UserRepository, permRepo *repository.PermissionRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
		permRepo: permRepo,
	}
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required,oneof=admin user"`
}

type UpdateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role" binding:"omitempty,oneof=admin user"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func (s *UserService) CreateUser(req *CreateUserRequest) (*UserResponse, error) {
	// Check if username already exists
	_, err := s.userRepo.GetByUsername(req.Username)
	if err == nil {
		return nil, errors.New("username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Hash password
	passwordHash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: passwordHash,
		Role:         req.Role,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func (s *UserService) GetUser(id uint) (*UserResponse, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func (s *UserService) ListUsers() ([]UserResponse, error) {
	users, err := s.userRepo.List()
	if err != nil {
		return nil, err
	}

	var result []UserResponse
	for _, user := range users {
		result = append(result, UserResponse{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
		})
	}

	return result, nil
}

func (s *UserService) UpdateUser(id uint, req *UpdateUserRequest) (*UserResponse, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Username != "" {
		// Check if new username conflicts with existing user
		existingUser, err := s.userRepo.GetByUsername(req.Username)
		if err == nil && existingUser.ID != id {
			return nil, errors.New("username already exists")
		}
		user.Username = req.Username
	}

	if req.Password != "" {
		passwordHash, err := util.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = passwordHash
	}

	if req.Role != "" {
		user.Role = req.Role
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func (s *UserService) DeleteUser(id uint) error {
	return s.userRepo.Delete(id)
}

func (s *UserService) GetUserPermissions(id uint) ([]string, error) {
	permissions, err := s.userRepo.GetPermissions(id)
	if err != nil {
		return nil, err
	}

	var codes []string
	for _, perm := range permissions {
		codes = append(codes, perm.Code)
	}
	return codes, nil
}

func (s *UserService) SetUserPermissions(userID uint, permissionCodes []string) error {
	var permissionIDs []uint
	for _, code := range permissionCodes {
		perm, err := s.permRepo.GetByCode(code)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("permission not found: " + code)
			}
			return err
		}
		permissionIDs = append(permissionIDs, perm.ID)
	}

	return s.userRepo.SetPermissions(userID, permissionIDs)
}
