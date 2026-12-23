// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package sigv4_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/attimis/noria/unstructured/amz"
	"github.com/attimis/noria/unstructured/authtypes"
	"github.com/attimis/noria/unstructured/errs"
	"github.com/attimis/noria/unstructured/header"
	"github.com/attimis/noria/unstructured/s3types"
	"github.com/attimis/noria/unstructured/sigv4"
)

// The credentials, date and expected signatures are the worked examples from
// the AWS documentation "Signature Calculations for the Authorization Header:
// Transferring Payload in a Single Chunk".
const (
	exampleAccessKey = authtypes.AccessKey("AKIAIOSFODNN7EXAMPLE")
	exampleSecretKey = authtypes.SecretKey("wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY")
	exampleAmzDate   = "20130524T000000Z"
)

func dateKeyFor(secret authtypes.SecretKey) sigv4.GetDateKeyFN {
	return func(a *authtypes.Authorization, _ errs.RequestID) (authtypes.DateKey, error) {
		sc, err := sigv4.SplitScope(a.Scope)
		if err != nil {
			return nil, err
		}

		return sigv4.CalculateDateKey(secret, sc.Date)
	}
}

func TestSignHTTPRequestV4AWSExamples(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		url           string
		headers       map[string]string
		contentSha    authtypes.ContentSha256
		signedHeaders string
		signature     string
	}{
		{
			name:          "get bucket lifecycle",
			method:        http.MethodGet,
			url:           "https://examplebucket.s3.amazonaws.com/?lifecycle",
			contentSha:    authtypes.ContentSha256Empty,
			signedHeaders: "host;x-amz-content-sha256;x-amz-date",
			signature:     "fea454ca298b7da1c68078a5d1bdbfbbe0d65c699e0f91ac7a200a0136783543",
		},
		{
			name:          "list objects",
			method:        http.MethodGet,
			url:           "https://examplebucket.s3.amazonaws.com/?max-keys=2&prefix=J",
			contentSha:    authtypes.ContentSha256Empty,
			signedHeaders: "host;x-amz-content-sha256;x-amz-date",
			signature:     "34b48302e7b5fa45bde8084f4b7868a86f0a534bc59db6670ed5711ef69dc6f7",
		},
		{
			name:   "put object",
			method: http.MethodPut,
			url:    "https://examplebucket.s3.amazonaws.com/test$file.text",
			headers: map[string]string{
				"Date":                "Fri, 24 May 2013 00:00:00 GMT",
				"X-Amz-Storage-Class": "REDUCED_REDUNDANCY",
			},
			contentSha:    "44ce7dd67c959e0d3524ffac1771dfbba87d2b6b4b4e99e42034a8b803f8b072",
			signedHeaders: "date;host;x-amz-content-sha256;x-amz-date;x-amz-storage-class",
			signature:     "98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r, err := http.NewRequest(test.method, test.url, nil)
			if err != nil {
				t.Fatal(err)
			}
			for name, value := range test.headers {
				r.Header.Set(name, value)
			}
			header.Set(r.Header, header.HXAmzDate, header.Value(exampleAmzDate))
			header.Set(r.Header, header.HXAmzContentSHA256, test.contentSha)

			signature, err := sigv4.SignHTTPRequestV4(
				r, amz.S3, s3types.DefaultRegion, exampleAccessKey, dateKeyFor(exampleSecretKey))
			if err != nil {
				t.Fatal(err)
			}
			if signature.String() != test.signature {
				t.Errorf("signature = %s, want %s", signature, test.signature)
			}
			want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request," +
				"SignedHeaders=" + test.signedHeaders + ",Signature=" + test.signature
			if got := r.Header.Get("Authorization"); got != want {
				t.Errorf("Authorization = %q, want %q", got, want)
			}
		})
	}
}

func TestSignHTTPRequestV4Errors(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "http://host/", nil)
	header.Set(r.Header, header.HXAmzDate, header.Value(exampleAmzDate))
	_, err := sigv4.SignHTTPRequestV4(r, amz.S3, s3types.DefaultRegion, exampleAccessKey, dateKeyFor(exampleSecretKey))
	if !errors.Is(err, sigv4.ErrNoContentSha) {
		t.Errorf("no content sha header: %v", err)
	}

	header.Set(r.Header, header.HXAmzContentSHA256, authtypes.ContentSha256Empty)
	failing := func(*authtypes.Authorization, errs.RequestID) (authtypes.DateKey, error) {
		return nil, sigv4.ErrInvalidAccessKey
	}
	_, err = sigv4.SignHTTPRequestV4(r, amz.S3, s3types.DefaultRegion, exampleAccessKey, failing)
	if !errors.Is(err, sigv4.ErrInvalidAccessKey) {
		t.Errorf("failing date key lookup: %v", err)
	}
	if r.Header.Get("Authorization") != "" {
		t.Error("a failed signing set the Authorization header")
	}
}

func TestCalculateDateKey(t *testing.T) {
	if _, err := sigv4.CalculateDateKey(exampleSecretKey, "2013-05-24"); !errors.Is(err, sigv4.ErrInvalidScope) {
		t.Errorf("invalid date: %v", err)
	}
	key, err := sigv4.CalculateDateKey(exampleSecretKey, "20130524")
	if err != nil || len(key) != 32 {
		t.Errorf("date key: %d bytes, %v", len(key), err)
	}
	if _, err := sigv4.CalculateSigningKey(nil, "us-east-1", "s3", "aws4_request"); !errors.Is(err, sigv4.ErrInvalidAccessKey) {
		t.Errorf("empty date key: %v", err)
	}
}

func TestScope(t *testing.T) {
	scope := sigv4.GenerateAmzScope("20130524", amz.S3, s3types.NoRegion)
	if scope != "20130524/us-east-1/s3/aws4_request" {
		t.Errorf("GenerateAmzScope = %q", scope)
	}
	parts, err := sigv4.SplitScope(scope)
	if err != nil || parts.Date != "20130524" || parts.Region != "us-east-1" ||
		parts.Service != "s3" || parts.Resource != "aws4_request" {
		t.Errorf("SplitScope = %+v, %v", parts, err)
	}
	if _, err := sigv4.SplitScope("20130524/us-east-1/s3"); !errors.Is(err, sigv4.ErrInvalidScope) {
		t.Errorf("short scope: %v", err)
	}
}

func TestGetDate(t *testing.T) {
	r, _ := http.NewRequest(http.MethodGet, "http://host/", nil)
	r.Header.Set("Date", "Fri, 24 May 2013 00:00:00 GMT")
	if got := sigv4.GetAmzDate(r); got != exampleAmzDate {
		t.Errorf("GetAmzDate from the Date header = %q", got)
	}
	header.Set(r.Header, header.HXAmzDate, header.Value("20200101T010203Z"))
	if got := sigv4.GetAmzDate(r); got != "20200101T010203Z" {
		t.Errorf("GetAmzDate from X-Amz-Date = %q", got)
	}
}
