package repositories

import (
	"survey/internal/entities"

	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user *entities.User) error
	GetUserByEmail(email string) (*entities.User, error)
	GetUserById(userID int) (*entities.User, error)
	GetUserRoleByUserId(id int) string
	GetByCodeAndEmail(code, email string) (*entities.User, error)
	Update(user *entities.User) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user *entities.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) GetUserByEmail(email string) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *userRepository) GetUserById(userID int) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("id = ?", userID).First(&user).Error
	return &user, err
}

func (r *userRepository) GetUserRoleByUserId(id int) string {
	var user entities.User
	r.db.Select("role").Where("id = ?", id).First(&user)
	return user.Role
}

func (r *userRepository) Update(user *entities.User) error {
	return r.db.Save(user).Error
}

func (r *userRepository) GetByCodeAndEmail(code, email string) (*entities.User, error) {
	var user entities.User
	err := r.db.Where("verification_code = ? AND email = ?", code, email).First(&user).Error
	return &user, err
}
