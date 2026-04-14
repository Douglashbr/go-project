package repository

import (
	"gorm.io/gorm"
	"main.go/app/model"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) GetAll() (*[]model.User, error) {
	var users []model.User
	result := ur.db.Find(&users)

	return &users, result.Error
}

func (ur *UserRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User
	result := ur.db.Where("email = ?", email).First(&user)

	return &user, result.Error
}

func (ur *UserRepository) Create(userDTO *model.CreateUserDTO) (*model.User, error) {
	user := model.User{
		Name:     userDTO.Name,
		LastName: userDTO.LastName,
		Email:    userDTO.Email,
		Password: userDTO.Password,
	}

	result := ur.db.Create(&user)

	return &user, result.Error
}
