// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package s3client

import (
	"encoding/xml"
	"io"
	"net/http"
	"strconv"

	"github.com/attimis/noria/unstructured/header"
)

// maxErrorBody is the most of a response body read to find an error or a
// location document.
const maxErrorBody = 64 << 10

// ResponseError is a response with a status other than 2xx, with what the
// error document of the store said about it.
type ResponseError struct {
	// StatusCode is the HTTP status of the response.
	StatusCode int
	// Code and Message say what went wrong, as S3 names it, for example
	// NoSuchKey or AccessDenied. They are empty when the response had no
	// error document, as for HEAD.
	Code    string
	Message string
	// Resource is the bucket or object the error is about, when given.
	Resource string
	// Region is the region of the bucket, when the store names it.
	Region string
	// RequestID and HostID identify the request for the store's support.
	RequestID string
	HostID    string
}

// Error describes the response.
func (e *ResponseError) Error() string {
	msg := "s3client: " + strconv.Itoa(e.StatusCode) + " " + http.StatusText(e.StatusCode)
	if e.Code != "" {
		msg += ": " + e.Code
	}
	if e.Message != "" {
		msg += ": " + e.Message
	}

	return msg
}

// errorXML is the error document of an S3 response.
//
//nolint:tagliatelle // xml no-camel-case is imposed by S3
type errorXML struct {
	XMLName   xml.Name `xml:"Error"`
	Code      string   `xml:"Code"`
	Message   string   `xml:"Message"`
	Resource  string   `xml:"Resource"`
	Region    string   `xml:"Region"`
	RequestID string   `xml:"RequestId"`
	HostID    string   `xml:"HostId"`
}

// newResponseError reads the error document of a response, when it has one.
// The caller closes the body.
func newResponseError(resp *http.Response) *ResponseError {
	respErr := &ResponseError{
		StatusCode: resp.StatusCode,
		Region:     header.GetLast(resp.Header, header.HXAmzBucketRegion).String(),
		RequestID:  header.GetLast(resp.Header, header.HXAmzRequestID).String(),
		HostID:     header.GetLast(resp.Header, header.HXAmzID2).String(),
	}
	var doc errorXML
	if xml.NewDecoder(io.LimitReader(resp.Body, maxErrorBody)).Decode(&doc) != nil {
		return respErr
	}
	respErr.Code = doc.Code
	respErr.Message = doc.Message
	respErr.Resource = doc.Resource
	// The document wins over the headers when it has the value.
	if doc.Region != "" {
		respErr.Region = doc.Region
	}
	if doc.RequestID != "" {
		respErr.RequestID = doc.RequestID
	}
	if doc.HostID != "" {
		respErr.HostID = doc.HostID
	}

	return respErr
}
