package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type UserUsecases struct {
	userRepository domains.UserRepository
}

func NewUserUsecases(userRepository domains.UserRepository) domains.UserUsecases {
	return &UserUsecases{
		userRepository: userRepository,
	}
}
