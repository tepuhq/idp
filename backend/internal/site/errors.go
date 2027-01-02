package site

import (
	"errors"
	"fmt"
)

// Errors returned by the workflow. Check them with errors.Is.
var (
	ErrInvalid       = errors.New("invalid request")
	ErrNotFound      = errors.New("site not found")
	ErrAlreadyExists = errors.New("site already exists")
	ErrNotManaged    = errors.New("bucket is not managed by Tepu")
)

// StepError says which step failed. Read it with errors.As.
type StepError struct {
	Step string
	Err  error
}

func (e *StepError) Error() string {
	return fmt.Sprintf("step %s: %v", e.Step, e.Err)
}

func (e *StepError) Unwrap() error {
	return e.Err
}
