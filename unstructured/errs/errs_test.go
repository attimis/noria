// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package errs_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/attimis/noria/unstructured/errs"
)

func TestWrap(t *testing.T) {
	const cause = errs.Error("the cause")
	if errs.Wrap(nil) != nil || errs.Wrap(errs.NoError) != nil {
		t.Error("Wrap of no error is not nil")
	}
	err := errs.Wrap(cause)
	if !errors.Is(err, cause) {
		t.Errorf("errors.Is does not see through Wrap: %v", err)
	}
	if !strings.HasPrefix(err.Error(), "errs_test.go:") || !strings.HasSuffix(err.Error(), ":TestWrap(): the cause") {
		t.Errorf("Wrap does not name its caller: %q", err.Error())
	}
}

func TestGetRequestID(t *testing.T) {
	if errs.GetRequestID(nil) != "" {
		t.Error("request id of a nil request")
	}
	r, _ := http.NewRequest(http.MethodGet, "http://host/", nil)
	r.Header.Set("X-Amz-Request-Id", " abc ")
	if got := errs.GetRequestID(r); got != "abc" {
		t.Errorf("GetRequestID = %q", got)
	}
}

func TestUnwrapAndCause(t *testing.T) {
	base := errs.Error("base")
	foreign := fmt.Errorf("foreign: %w", errs.Wrap(base))
	twice := errs.Wrap(errs.Wrap(foreign))
	if got := errs.Unwrap(twice); got != foreign { //nolint:errorlint // identity is the point
		t.Errorf("Unwrap = %v, want the foreign layer", got)
	}
	if errs.Unwrap(nil) != nil || errs.Unwrap(base) != base { //nolint:errorlint // identity
		t.Error("Unwrap of nil or of an error that Wrap did not add")
	}
	c, ok := errs.Wrap(base).(interface{ Cause() error })
	if !ok || c.Cause() != base { //nolint:errorlint // identity
		t.Error("Cause")
	}
	if !errs.IsAny(twice, errors.New("other"), base) || errs.IsAny(twice) || errs.IsAny(nil, base) {
		t.Error("IsAny")
	}
}

func TestNewToErrorCaller(t *testing.T) {
	if errs.New(nil) != errs.NoError || errs.New(errors.New("x")) != errs.Error("x") {
		t.Error("New")
	}
	if errs.NoError.ToError() != nil || errs.Error("x").ToError() == nil {
		t.Error("ToError")
	}
	if got := errs.PublicError("p").Error(); got != "p" {
		t.Errorf("PublicError = %q", got)
	}
	if got := func() string { return errs.Caller() }(); !strings.Contains(got, "TestNewToErrorCaller") {
		t.Errorf("Caller = %q", got)
	}
}

func TestRequestIDs(t *testing.T) {
	if errs.GetRequestID2(nil) != "" || errs.GetResponseRequestID(nil) != "" {
		t.Error("ids of nil")
	}
	r, _ := http.NewRequest(http.MethodGet, "http://host/", nil)
	r.Header.Set("X-Amz-Id-2", "two")
	if got := errs.GetRequestID2(r); got.String() != "two" {
		t.Errorf("GetRequestID2 = %q", got)
	}
	resp := &http.Response{Header: http.Header{"X-Amz-Request-Id": {"one"}}}
	if got := errs.GetResponseRequestID(resp); got.String() != "one" {
		t.Errorf("GetResponseRequestID = %q", got)
	}
}
