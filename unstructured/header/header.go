// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package header is a collection of header and possible values with stricter
// type than just string
package header

import (
	"fmt"
	"net/http"
	"strings"
)

type (
	// Name is a name of an HTTP header
	Name string
	// Value of an HTTP header
	Value string
)

const (
	// HAcceptEncoding header name
	HAcceptEncoding Name = "Accept-Encoding"
	// HAuthorization header name
	HAuthorization Name = "Authorization"
	// HContentDisposition header name
	HContentDisposition Name = "Content-Disposition"
	// HContentLength header name
	HContentLength Name = "Content-Length"
	// HContentMD5 header name
	HContentMD5 Name = "Content-MD5"
	// HContentType header name
	HContentType Name = "Content-Type"
	// HDate header name
	HDate Name = "Date"
	// HETag header name
	HETag Name = "Etag"
	// HHost header name
	HHost Name = "Host"
	// HLastModified header name
	HLastModified Name = "Last-Modified"
	// HUserAgent header name
	HUserAgent Name = "User-Agent"
	// HXAmzBucketRegion header name
	HXAmzBucketRegion Name = "X-Amz-Bucket-Region"
	// HXAmzContentSHA256 header name
	HXAmzContentSHA256 Name = "X-Amz-Content-Sha256"
	// HXAmzDate header name
	HXAmzDate Name = "X-Amz-Date"
	// HXAmzID2 header name
	HXAmzID2 Name = "X-Amz-Id-2"
	// HXAmzRequestID header name
	HXAmzRequestID Name = "X-Amz-Request-Id"

	// VApplicationOctet header value
	VApplicationOctet Value = "application/octet-stream"
	// VEmpty is the empty header value
	VEmpty Value = ""
)

// NewName canonicalizes the header name
func NewName(raw string) Name {
	return Name(http.CanonicalHeaderKey(raw))
}

// String converts a Name to string
func (h Name) String() string {
	return string(h)
}

// Lower converts a Name to string, lowercase
func (h Name) Lower() string {
	return strings.ToLower(string(h))
}

// String converts a Header value into string
func (v Value) String() string {
	return string(v)
}

// GetFirst gets the first value of the header from the request
// try both lowercase and canonical for compatibility
func GetFirst(h http.Header, headerName Name) Value {
	// assume `headerName` is in CanonicalMime form
	// but the hashmap might have the lowercase version
	hdrName := headerName.String()
	if len(h[hdrName]) == 0 {
		// a header set directly in the map may be lowercase
		lower := strings.ToLower(hdrName)
		if len(h[lower]) == 0 {
			return VEmpty
		}
		hdrName = lower
	}

	// a value set by other code may carry spaces
	return Value(strings.TrimSpace(h[hdrName][0]))
}

// GetLast gets the last value of the header from the request
// try both lowercase and canonical for compatibility
func GetLast(h http.Header, headerName Name) Value {
	// assume `headerName` is in CanonicalMime form
	// but the hashmap might have the lowercase version
	hdrName := headerName.String()
	if len(h[hdrName]) == 0 {
		// a header set directly in the map may be lowercase
		lower := strings.ToLower(hdrName)
		if len(h[lower]) == 0 {
			return VEmpty
		}
		hdrName = lower
	}

	last := len(h[hdrName]) - 1

	// a value set by other code may carry spaces
	return Value(strings.TrimSpace(h[hdrName][last]))
}

// GetAll gets all the values of the header from the request
// try both lowercase and canonical for compatibility
func GetAll(h http.Header, headerName Name) []Value {
	// assume `headerName` is in CanonicalMime form
	// but the hashmap might have the lowercase version
	hdrName := headerName.String()
	if len(h[hdrName]) == 0 {
		// a header set directly in the map may be lowercase
		lower := strings.ToLower(hdrName)
		if len(h[lower]) == 0 {
			return []Value{}
		}
		hdrName = lower
	}

	all := []Value{}
	for valIdx := range h[hdrName] {
		trimmed := strings.TrimSpace(h[hdrName][valIdx])
		if trimmed != "" {
			all = append(all, Value(trimmed))
		}
	}

	return all
}

// GetAllString returns all values of a header trimmed and joined by sep.
// Use "," for HTTP/AWS SigV4 canonical-header values; other separators
// (e.g. "; ") are reserved for cosmetic, non-protocol output.
func GetAllString(h http.Header, headerName Name, sep string) string {
	allValue := GetAll(h, headerName)
	allStr := make([]string, len(allValue))
	for idx := range allValue {
		allStr[idx] = strings.TrimSpace(allValue[idx].String())
	}

	return strings.Join(allStr, sep)
}

// Set sets multiple values of a header in the request
func Set(h http.Header, headerName Name, values ...fmt.Stringer) {
	canonical := http.CanonicalHeaderKey(headerName.String())
	if len(values) == 0 {
		h.Del(headerName.String())

		return
	}
	allStr := make([]string, len(values))
	for idx := range values {
		allStr[idx] = strings.TrimSpace(values[idx].String())
	}
	h[canonical] = allStr
}

// AddLast adds a value to the end of the values of a header
func AddLast(h http.Header, headerName Name, value fmt.Stringer) {
	canonical := http.CanonicalHeaderKey(headerName.String())
	h[canonical] = append(h[canonical], strings.TrimSpace(value.String()))
}

// Del deletes a header, in its canonical and in its lowercase form
func Del(h http.Header, headerName Name) {
	h.Del(headerName.String())
	delete(h, strings.ToLower(headerName.String()))
}
