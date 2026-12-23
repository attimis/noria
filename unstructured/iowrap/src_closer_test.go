// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package iowrap

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type closeCounter struct {
	io.Reader
	err    error
	closed int
}

func (c *closeCounter) Close() error {
	c.closed++

	return c.err
}

func TestSrcCloser(t *testing.T) {
	errClose := errors.New("close failed")
	in := &closeCounter{Reader: strings.NewReader("source"), err: errClose}
	sc := NewSrcCloser(in, strings.NewReader("wrapped"))

	raw, err := io.ReadAll(sc)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(raw) != "wrapped" {
		t.Errorf("read %q, want the bytes of out", raw)
	}
	if in.closed != 0 {
		t.Errorf("in closed %d times by the reads", in.closed)
	}
	if err := sc.Close(); !errors.Is(err, errClose) {
		t.Errorf("close: got %v, want the error of in", err)
	}
	if in.closed != 1 {
		t.Errorf("in closed %d times, want 1", in.closed)
	}
}
