package service

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
	"main.go/app/adapter"
	"main.go/app/model"
	"main.go/app/repository"
)

var PASSWORD = "mySecretPassword"

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(ur *repository.UserRepository) *UserService {
	return &UserService{
		userRepository: ur,
	}
}

func (us *UserService) CreateUser(createUser *model.CreateUserDTO) (*model.User, error) {
	if err := validatePassword(createUser.Password); err != nil {
		return &model.User{}, err
	}

	encryptPassword(createUser)
	user, err := us.userRepository.Create(createUser)
	if err != nil {
		return &model.User{}, err
	}

	return user, nil
}

func (us *UserService) GetAllUsers() (*[]model.User, error) {
	users, err := us.userRepository.GetAll()
	if err != nil {
		return users, err
	}

	return users, nil
}

func (us *UserService) GetUserByEmail(email string) (*model.User, error) {
	user, err := us.userRepository.GetByEmail(email)
	if err != nil {
		return user, err
	}

	return user, err
}

func (us *UserService) UpdateUser(updateUser model.UpdateUserDTO) (model.User, error) {
	user, err := us.userRepository.Update(updateUser)
	if err != nil {
		return user, err
	}

	return user, err
}

func (us *UserService) SignIn(authUser model.AuthUserDTO) (adapter.TokenResponse, error) {
	var result adapter.TokenResponse
	user, err := us.GetUserByEmail(authUser.Email)
	if err != nil {
		return result, err
	}

	err = compareHashAndPassword(user, authUser.Password)
	if err != nil {
		return result, errors.New("Incorrect email or password.")
	}

	token, err := adapter.CreateToken(user.ID.String(), user.Role)
	if err != nil {
		return result, err
	}
	hash, err := adapter.CreateHash(token)
	if err != nil {
		return result, err
	}

	tokenExpiration, err := token.Claims.GetExpirationTime()
	if err != nil {
		return result, nil
	}

	result = adapter.TokenResponse{
		Expiration: tokenExpiration.Time,
		Token:      hash,
	}

	return result, nil
}

func validatePassword(pass string) error {
	if len(pass) < 8 {
		return errors.New("Password must have at least 8 characters")
	}

	return nil
}

func encryptPassword(user *model.CreateUserDTO) error {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedBytes)

	return nil
}

func compareHashAndPassword(user *model.User, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(hash))
	if err != nil {
		return err
	}

	return nil
}
