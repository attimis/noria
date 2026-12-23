// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package errs holds the error type, error wrapping that names the caller, and the request id
package errs

import (
	"errors"
	"fmt"
	"path"
	"runtime"
	"strings"
)

type (
	// Error is an error that can be initialized as a const
	Error string

	// PublicError is a const error whose text is safe to send to a client, also on
	// a server error.
	PublicError string

	// wrapped is the only layer Wrap adds, and the only one Unwrap removes
	wrapped struct {
		cause error
		where string
	}
)

const (
	// NoError empty string
	NoError = Error("") //nolint:errname // a sentinel value, not an error type

	// ErrDBDeserialize a value read from a database has the wrong type or content
	ErrDBDeserialize = Error("can't deserialize from db")
)

// Caller returns the function that called the caller of Caller
func Caller() string {
	return CallerSkip(1)
}

// CallerSkip ancestor in the call stack
func CallerSkip(stackSkip int) string {
	pc := make([]uintptr, 1)
	_ = runtime.Callers(stackSkip+3, pc) //nolint:gomnd,revive // 3 skips runtime.Callers, CallerSkip and the function that called it
	frame, _ := runtime.CallersFrames(pc).Next()
	fns := strings.Split(frame.Function, ".")
	str := fmt.Sprintf("%s:%d:%s()", path.Base(frame.File), frame.Line, fns[len(fns)-1])

	return str
}

// Wrap error and add function name, filename and line number
func Wrap(e error) error {
	return WrapAtStack(e, 0) //nolint:wrapcheck // this is the wrap
}

// WrapAtStack is Wrap with a given error, adds stack info
// do not use directly, use Wrap() instead
func WrapAtStack(e error, stackSkip int) error {
	if e == nil || errors.Is(e, NoError) {
		return nil
	}

	return &wrapped{cause: e, where: CallerSkip(1 + stackSkip)}
}

// IsAny reports whether errors.Is(err, target) holds for at least one of targets
func IsAny(err error, targets ...error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}

	return false
}

// Unwrap removes only the layers added by Wrap, and returns the first error
// that Wrap did not add. A direct type check, not errors.As: Unwrap MUST NOT
// skip a foreign layer to find a Wrap layer below it.
func Unwrap(e error) error {
	for {
		w, ok := e.(*wrapped) //nolint:errorlint // only our own outer layers
		if !ok {
			return e
		}
		e = w.cause
	}
}

// New builds an Error from the text of err, NoError if err is nil
func New(err error) Error {
	if err == nil {
		return NoError
	}

	return Error(err.Error())
}

// Error implements the error interface, as "where: cause"
func (w *wrapped) Error() string {
	return w.where + ": " + w.cause.Error()
}

// Unwrap returns the wrapped error, for errors.Is and errors.As
func (w *wrapped) Unwrap() error {
	return w.cause
}

// Cause returns the wrapped error, for the Cause function of github.com/pkg/errors
func (w *wrapped) Cause() error {
	return w.cause
}

// Error implements the error interface for ConstError
func (err Error) Error() string {
	return string(err)
}

// ToError converts to a Go error: nil for NoError
func (err Error) ToError() error {
	if err == NoError {
		return nil
	}

	return err
}

// Error implements the error interface for PublicError
func (err PublicError) Error() string {
	return string(err)
}
