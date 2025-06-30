package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type invitationUsecases struct {
	invitationRepository domains.InvitationRepository
}

func NewInvitationUsecases(invitationRepository domains.InvitationRepository) domains.InvitationUsecases {
	return &invitationUsecases{
		invitationRepository: invitationRepository,
	}
}
