// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package iowrap has wrappers around io.ReadCloser and the like
package iowrap

import (
	"io"
)

// SrcCloser is an io.ReadCloser that reads from one object and closes another.
// Useful when a source is wrapped as an io.Reader and the source still has to be closed.
type SrcCloser struct {
	in  io.Closer
	out io.Reader
}

// NewSrcCloser builds an io.ReadCloser that reads from out and closes in
func NewSrcCloser(in io.Closer, out io.Reader) *SrcCloser {
	return &SrcCloser{
		in:  in,
		out: out,
	}
}

// Read reads from out; the error is not wrapped, as io.Reader requires for io.EOF
func (sc *SrcCloser) Read(p []byte) (int, error) {
	return sc.out.Read(p)
}

// Close closes in
func (sc *SrcCloser) Close() error {
	return sc.in.Close()
}
