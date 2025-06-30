package repositories

import (
	"github.com/teelyjc/classlab-students-platform/pkgs/domains"
	"github.com/teelyjc/classlab-students-platform/platforms"
)

type submissionRepository struct {
	db *platforms.PostgreSQLx
}

func NewSubmissionRepository(db *platforms.PostgreSQLx) domains.SubmissionRepository {
	return &submissionRepository{
		db: db,
	}
}
