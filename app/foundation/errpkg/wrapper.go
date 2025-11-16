package errpkg

import (
	"errors"
	"fmt"
	"strings"
)

// customErr is a custom error type that implements the error interface.
// It is used to wrap errors with additional context and stack trace.
type customErr struct {
	trace   string
	context string
	err     error
}

func New(errMsg string, trace string) error {
	if strings.TrimSpace(errMsg) == "" {
		errMsg = "unknown error"
	}

	return &customErr{
		trace: trace,
		err:   errors.New(errMsg),
	}
}

func Wrap(err error, trace string) error {
	if err == nil {
		return nil
	}

	return &customErr{
		trace: trace,
		err:   err,
	}
}

func WrapWithContext(err error, trace string, context string) error {
	if err == nil {
		return nil
	}

	return &customErr{
		trace:   trace,
		context: context,
		err:     err,
	}
}

// Error returns the error message.
// formats the error to include the stack trace and context for each method through the stack
func (e *customErr) Error() string {
	errMsg := fmt.Sprintf("[%s] %v", e.trace, e.err)
	if e.context != "" {
		errMsg = fmt.Sprintf("[%s -> %s] %v", e.trace, e.context, e.err)
	}
	return strings.ReplaceAll(errMsg, "] [", "][")
}

func (e *customErr) Unwrap() error {
	return e.err
}
