package errs

const (
	ErrBadRequest StatusCode = iota + 0
	ErrUnauthorized
	ErrPaymentRequired
	ErrForbidden
	ErrNotFound
	ErrTimeOut
	ErrConflict
	ErrNotImplement

	ErrParsingPayload
	ErrInvalidPayload
)

const (
	ErrCreateClassroom StatusCode = iota + 1000
	ErrListClassroom
)

const (
	ErrListAssignment StatusCode = iota + 2000
)

var ErrorStatusCodeToHttpStatus = map[StatusCode]int{
	ErrBadRequest:      400,
	ErrUnauthorized:    401,
	ErrPaymentRequired: 402,
	ErrForbidden:       403,
	ErrNotFound:        404,
	ErrTimeOut:         408,
	ErrConflict:        409,
	ErrNotImplement:    501,

	ErrParsingPayload: 400,
	ErrInvalidPayload: 400,

	ErrCreateClassroom: 400,
	ErrListClassroom:   400,

	ErrListAssignment: 400,
}
