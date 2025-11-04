package auth

import (
	"github.com/teelyjc/classlab/internal/generators"
	"github.com/teelyjc/classlab/pkgs/domains/errs"
	"github.com/teelyjc/classlab/pkgs/sessions"
	"github.com/teelyjc/classlab/pkgs/users"
)

type AuthService struct {
	userUsecases    *users.UserService
	sessionUsecases *sessions.SessionService
}

func NewService(
	userUsecases *users.UserService,
	sessionUsecases *sessions.SessionService,
) *AuthService {
	return &AuthService{
		userUsecases:    userUsecases,
		sessionUsecases: sessionUsecases,
	}
}

func (u *AuthService) Me(header string) (*users.User, error) {
	session, err := u.sessionUsecases.Get(header)
	if err != nil {
		return nil, err
	}

	user, err := u.userUsecases.GetBySessionId(session.Id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *AuthService) SignIn(signInUser *SignInUser) (string, error) {
	user, err := u.userUsecases.GetUserByUsername(signInUser.Username)
	if err != nil {
		return "", errs.New(errs.ErrAccountInternal, "Cannot signin", err)
	}
	if user.Id == "" {
		return "", errs.New(errs.ErrUserNotFound, "User not found")
	}

	if err := generators.CompareBcrypt(*user.Password, signInUser.Password); err != nil {
		return "", errs.New(errs.ErrPasswordIncorrect, "Password does not match")
	}

	header, err := u.sessionUsecases.Create(user.Id)
	if err != nil {
		return "", errs.New(errs.ErrAccountInternal, "Cannot SignIn", err)
	}

	return header, nil
}

func (u *AuthService) SignOut(header string) error {
	return nil
}
