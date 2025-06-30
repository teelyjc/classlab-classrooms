package usecases

import "github.com/teelyjc/classlab-students-platform/pkgs/domains"

type submissionUsecases struct {
	submissionRepository domains.SubmissionRepository
}

func NewSubmissionUsecases(submissionRepository domains.SubmissionRepository) domains.SubmissionUsecases {
	return &submissionUsecases{
		submissionRepository: submissionRepository,
	}
}
