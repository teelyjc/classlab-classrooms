package errs

import (
	"errors"
	"fmt"
)

type StatusCode int

type Err struct {
	StatusCode StatusCode `json:"statusCode"`
	Message    string     `json:"message"`
	Forms      any        `json:"forms,omitempty"`
	Errors     []any      `json:"-"`
}

func New(statusCode StatusCode, message string, errors ...any) (err *Err) {
	err = &Err{
		StatusCode: statusCode,
		Message:    message,
		Errors:     errors,
	}
	return
}

func (e *Err) Error() string {
	return fmt.Sprintf("%d, %s", e.StatusCode, e.Message)
}

func IsErrorValid(err error) (*Err, bool) {
	var e *Err
	if errors.As(err, &e) {
		return e, true
	} else {
		return nil, false
	}
}
