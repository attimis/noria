// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package errs

import (
	"net/http"

	"github.com/attimis/noria/unstructured/header"
)

type (
	// RequestID is the S3 request ID
	RequestID string
	// RequestID2 is a secondary S3 request ID
	RequestID2 string
)

// GetRequestID returns requestID
func GetRequestID(r *http.Request) RequestID {
	if r == nil {
		return RequestID("")
	}

	return RequestID(header.GetFirst(r.Header, header.HXAmzRequestID))
}

// GetResponseRequestID returns the request ID of a response
func GetResponseRequestID(r *http.Response) RequestID {
	if r == nil {
		return RequestID("")
	}

	return RequestID(header.GetFirst(r.Header, header.HXAmzRequestID))
}

// GetRequestID2 returns requestID2
func GetRequestID2(r *http.Request) RequestID2 {
	if r == nil {
		return RequestID2("")
	}

	return RequestID2(header.GetFirst(r.Header, header.HXAmzID2))
}

// String converts RequestID to string
func (r RequestID) String() string {
	return string(r)
}

// String converts RequestID2 to string
func (r RequestID2) String() string {
	return string(r)
}
