package services

import (
	"errors"
	"github.com/levcode/levpay/user-service/internal/models"

	"gorm.io/gorm"
)

type UserService struct {
	DB *gorm.DB
}

// NewUserService creates a new UserService instance
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{DB: db}
}

// CreateUser inserts a new user into the database
func (s *UserService) CreateUser(user *models.User) error {
	// You can add business rules here (e.g. check if username/email exists)

	var existing models.User
	if err := s.DB.Where("email = ?", user.Email).Or("username = ?", user.Username).First(&existing).Error; err == nil {
		return errors.New("user with this email or username already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return s.DB.Create(user).Error
}

// GetUserByEmail fetches a user by email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := s.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates user profile
func (s *UserService) UpdateUser(user *models.User) error {
	return s.DB.Save(user).Error
}
