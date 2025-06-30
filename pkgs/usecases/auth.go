package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type authUsecases struct{}

func NewAuthUsecases() domains.AuthUsecases {
	return &authUsecases{}
}
