package repositories

import (
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type invitationRepository struct {
	db *platforms.PostgreSQLx
}

func NewInvitationRepository(db *platforms.PostgreSQLx) domains.InvitationRepository {
	return &invitationRepository{
		db: db,
	}
}
