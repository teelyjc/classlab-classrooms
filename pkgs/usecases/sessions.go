package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type sessionsUsecases struct {
	sessionRepository domains.SessionRepository
}

func NewSessionUsecases(sessionRepository domains.SessionRepository) domains.SessionUsecases {
	return &sessionsUsecases{
		sessionRepository: sessionRepository,
	}
}
