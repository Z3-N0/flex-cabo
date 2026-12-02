package apperr

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
)

const (
	errorFormat = "%s: [%s] %s"
	padFormat   = "\n\t-> "
)

type Error struct {
	op   string
	kind Kind
	msg  string
	err  error
}

type Kind interface {
	String() string
	ErrorCode() uint32
}

// New constructs a new custom Error
func New(op string, kind Kind, msg string, err error) error {
	if len(op) == 0 {
		panic("calling errors.New() with no op or msg")
	}
	return &Error{op: op, kind: kind, msg: msg, err: err}
}

// Error returns the string representation of the error
func (e *Error) Error() string {
	base := fmt.Sprintf(errorFormat, e.op, e.kind.String(), e.msg)
	if e.err == nil {
		return base
	}

	var buf bytes.Buffer
	buf.WriteString(base)
	buf.WriteString(padFormat)
	buf.WriteString(e.err.Error()) // Recursively format wrapped error

	return buf.String()
}

func (e *Error) Unwrap() error {
	return e.err
}

func IsKind(err error, target Kind) bool {
	var e *Error
	return errors.As(err, &e) && e.kind.ErrorCode() == target.ErrorCode()
}

// Panic Handling using recover
type PanicErrHandler func(err error)

func PanicHandler(op string, handler PanicErrHandler) {
	r := recover()
	if r == nil {
		return
	}

	// Convert recovered value to error
	var err error
	switch e := r.(type) {
	case error:
		err = e
	case string:
		err = errors.New(e)
	default:
		err = fmt.Errorf("unknown panic: %v", e)
	}

	if handler != nil {
		handler(New(op, errcode.EInternal, "panic recovered", err))
	}
}
