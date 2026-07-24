package repository

import (
	"github.com/kubendorphin/midware-mgmt/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	return &user, err
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *UserRepository) List() ([]model.User, error) {
	var users []model.User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

func (r *UserRepository) GetPermissions(userID uint) ([]model.Permission, error) {
	var permissions []model.Permission
	err := r.db.
		Joins("JOIN user_permissions ON user_permissions.permission_id = permissions.id").
		Where("user_permissions.user_id = ?", userID).
		Find(&permissions).Error
	return permissions, err
}

func (r *UserRepository) HasPermission(userID uint, permissionCode string) (bool, error) {
	var count int64
	err := r.db.Table("user_permissions").
		Joins("JOIN permissions ON permissions.id = user_permissions.permission_id").
		Where("user_permissions.user_id = ? AND permissions.code = ?", userID, permissionCode).
		Count(&count).Error
	return count > 0, err
}

func (r *UserRepository) SetPermissions(userID uint, permissionIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing permissions
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserPermission{}).Error; err != nil {
			return err
		}

		// Add new permissions
		for _, permID := range permissionIDs {
			userPerm := &model.UserPermission{
				UserID:       userID,
				PermissionID: permID,
			}
			if err := tx.Create(userPerm).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
