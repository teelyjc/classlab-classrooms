package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type authUsecases struct {
	userUsecases    domains.UserUsecases
	sessionUsecases domains.SessionUsecases
}

func NewAuthUsecases(
	userUsecases domains.UserUsecases,
	sessionUsecases domains.SessionUsecases,
) domains.AuthUsecases {
	return &authUsecases{
		userUsecases:    userUsecases,
		sessionUsecases: sessionUsecases,
	}
}

func (*authUsecases) Me() {}

func (*authUsecases) SignIn() error {
	return nil
}

func (*authUsecases) SignOut() error {
	return nil
}
