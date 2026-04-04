package repository

import (
	"fmt"
	"gorm.io/gorm"
	"jhi/src/internal/model"
)

type UserRequest struct {
	DB *gorm.DB
}

func NewUserRequest(db *gorm.DB) *UserRequest {
	return &UserRequest{
		DB: db,
	}
}

// GetUserProfileByID  获取用户信息
func (r *UserRequest) GetUserProfileByID(ID int64) (model.User, error) {
	var user model.User
	err := r.DB.Where("id = ?", ID).First(&user).Error
	return user, err
}

// UpdateUserProfile  更新用户信息
func (r *UserRequest) UpdateUserProfile(user model.User) error {
	err := r.DB.Save(&user).Error
	return err
}

// SetUserRole  设置用户角色
func (r *UserRequest) SetUserRole(ID int64, role int) error {
	err := r.DB.Model(&model.User{}).Where("id = ?", ID).Update("role", role).Error
	return err
}

func (r *UserRequest) GetUserList() []*model.User {
	data := make([]*model.User, 10)
	r.DB.Find(&data)
	for _, v := range data {
		fmt.Println(v)
	}
	return data
}
func (r *UserRequest) FindUserByName(name string) (model.User, error) {
	user := model.User{}
	err := r.DB.Where("username = ?", name).First(&user).Error
	return user, err
}
func (r *UserRequest) FindUserByID(ID int64) (model.User, error) {
	user := model.User{}
	err := r.DB.Where("id = ?", ID).First(&user).Error
	return user, err
}
func (r *UserRequest) FindUserByEmail(email string) (model.User, error) {
	user := model.User{}
	err := r.DB.Where("email = ?", email).First(&user).Error
	return user, err
}
func (r *UserRequest) FindUserByPhone(phone int64) (model.User, error) {
	user := model.User{}
	err := r.DB.Where("phone = ?", phone).First(&user).Error
	return user, err
}
