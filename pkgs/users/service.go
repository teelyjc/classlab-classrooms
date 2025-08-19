package users

import (
	"time"

	"github.com/google/uuid"
	"github.com/teelyjc/classlab/internal/generators"
	"github.com/teelyjc/classlab/internal/storage"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
)

type UserService struct {
	storage        *storage.S3Storage
	userRepository *UserRepository
}

func NewService(storage *storage.S3Storage, userRepository *UserRepository) *UserService {
	return &UserService{
		storage:        storage,
		userRepository: userRepository,
	}
}

func (u *UserService) SignUp(create *CreateUser) error {
	isUsed, err := u.userRepository.IsEmailAlreadyInUsed(create.Email)
	if err != nil {
		return err
	}

	if isUsed {
		return errs.New(errs.ErrConflict, "user is already in use")
	}

	hashed, err := generators.GenerateBcrypt(create.Password)
	if err != nil {
		return err
	}

	currentTimestamp := time.Now()

	user := &User{
		Id:        uuid.NewString(),
		Email:     &create.Email,
		Username:  create.Username,
		Password:  hashed,
		Firstname: create.Firstname,
		Lastname:  create.Lastname,
		CreatedAt: currentTimestamp,
		UpdatedAt: currentTimestamp,
		Role:      NormalUser,
	}

	if err := u.userRepository.Create(user); err != nil {
		return err
	}
	return nil
}

func (u *UserService) GetUserByUsername(username string) (*User, error) {
	user, err := u.userRepository.GetByUsername(username)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserService) GetBySessionId(id string) (*User, error) {
	user, err := u.userRepository.GetBySessionId(id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *UserService) GetProfile(userId string) (*storage.File, error) {
	user, err := u.userRepository.Get(userId)
	if err != nil {
		return nil, err
	}

	if user.ProfilePictureUrl == nil {
		defaultProfile, err := u.storage.Get(DefaultUserProfileImage)
		if err != nil {
			return defaultProfile, nil
		}
	}

	profileImage, err := u.storage.Get(*user.ProfilePictureUrl)
	if err != nil {
		return nil, err
	}

	return profileImage, nil
}
