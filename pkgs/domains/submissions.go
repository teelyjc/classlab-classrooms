package domains

type Submission struct {
	Id string `json:"id" db:"id"`
}

type SubmissionRepository interface{}

type SubmissionUsecases interface{}
