package errs

type ValidationErr struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
}

func NewValidation(errs *[]ValidationErr) *Err {
	return &Err{
		StatusCode: ErrInvalidPayload,
		Message:    "invalid payload",
		Forms:      errs,
	}
}
