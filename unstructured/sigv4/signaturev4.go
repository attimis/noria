// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package sigv4 signs HTTP requests with AWS Signature Version 4
package sigv4

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/attimis/noria/unstructured/amz"
	"github.com/attimis/noria/unstructured/authtypes"
	"github.com/attimis/noria/unstructured/errs"
	"github.com/attimis/noria/unstructured/header"
	"github.com/attimis/noria/unstructured/s3types"
	"github.com/attimis/noria/unstructured/urlutils"
)

type (
	// S3CanonicalRequestV4 canonical request format for s3 v4 signatures
	S3CanonicalRequestV4 string
	// AuthAlgorithm type of algorithm
	AuthAlgorithm string
	// GetDateKeyFN callback function to get the DateKey for the request
	GetDateKeyFN func(*authtypes.Authorization, errs.RequestID) (authtypes.DateKey, error)
)

const (
	AuthS3V4 AuthAlgorithm = "AWS4-HMAC-SHA256"
)

const (
	// ErrInvalidAccessKey error returned when the access key is wrong or unknown
	ErrInvalidAccessKey = errs.Error("The Access Key you provided does not exist in our records")
	// ErrInvalidScope is returned when the provided scope is not valid
	ErrInvalidScope = errs.Error("invalid scope provided")
	// ErrNoContentSha no X-Amz-Content-Sha256 header found
	ErrNoContentSha = errs.Error("no X-Amz-Content-Sha256 header found")

	// ScopeNumElems defines the number of elements expected in the scope string after splitting it
	ScopeNumElems = 4
)

// String interface
func (aa AuthAlgorithm) String() string {
	return string(aa)
}

// GenerateHmacSha256 - generates HMACSHA256 digest
func GenerateHmacSha256(key authtypes.SigningKey, message []byte) []byte {
	mac := hmac.New(sha256.New, key.Bytes())
	//nolint:revive // ignore return
	mac.Write(message)

	return mac.Sum(nil)
}

// CalculateSignatureV4 signs the string to sign with the key
func CalculateSignatureV4(
	signingKey authtypes.SigningKey,
	stringToSign string,
) authtypes.SignatureS3V4 {
	byteSignature := GenerateHmacSha256(signingKey, []byte(stringToSign))

	return authtypes.SignatureS3V4(hex.EncodeToString(byteSignature))
}

// CalculateDateKey uses the provided secretKey and date, to generate the associated DateKey
func CalculateDateKey(secretKey authtypes.SecretKey, date string) (authtypes.DateKey, error) {
	if _, err := time.Parse(authtypes.DateFmt, date); err != nil {
		return nil, ErrInvalidScope
	}
	dk := authtypes.DateKey(GenerateHmacSha256([]byte("AWS4"+secretKey.String()), []byte(date)))

	return dk, nil
}

// CalculateSigningKey generates the signing key from date key, region, service, and resource
func CalculateSigningKey(dateKey authtypes.DateKey, region, service, resource string) (authtypes.SigningKey, error) {
	if dateKey.IsZero() {
		return nil, ErrInvalidAccessKey
	}

	regionKey := GenerateHmacSha256(dateKey.Bytes(), []byte(region))
	serviceKey := GenerateHmacSha256(regionKey, []byte(service))

	return authtypes.SigningKey(GenerateHmacSha256(serviceKey, []byte(resource))), nil
}

// CreateStringToSign creates string to be signed
func CreateStringToSign(
	date, scope string,
	canonicalRequest S3CanonicalRequestV4,
) string {
	//revive:disable:unhandled-error // string builder returns nil error
	//revive:disable:add-constant // simple characters should not be defined
	var stringToSign strings.Builder
	stringToSign.WriteString(AuthS3V4.String())
	stringToSign.WriteString("\n")

	stringToSign.WriteString(date)
	stringToSign.WriteString("\n")

	stringToSign.WriteString(scope)
	stringToSign.WriteString("\n")

	hash := sha256.New()
	hash.Write([]byte(canonicalRequest))

	stringToSign.WriteString(hex.EncodeToString(hash.Sum(nil)))

	return stringToSign.String()
	//revive:enable:unhandled-error
	//revive:enable:add-constant
}

// SignHTTPRequestV4 signs the request with the given key and getDateKey function
func SignHTTPRequestV4(
	r *http.Request,
	service amz.AWSServiceType,
	region s3types.Region,
	key authtypes.AccessKey,
	getDateKey GetDateKeyFN,
) (authtypes.SignatureS3V4, error) {
	var (
		authBuilder strings.Builder
		reqID       = errs.GetRequestID(r)
	)
	contentSha, err := getContentSHA256(r)
	if err != nil {
		return "", errs.Wrap(err)
	}
	//revive:disable:unhandled-error // string builder returns nil error
	//revive:disable:add-constant // simple characters should not be defined
	authBuilder.WriteString(AuthS3V4.String())
	authBuilder.WriteString(" ")

	// Use original date if present.
	amzDate := GetAmzDate(r)
	date := amzDate[:strings.IndexByte(amzDate, 'T')]

	scope := GenerateAmzScope(date, service, region)

	authBuilder.WriteString("Credential=")
	authBuilder.WriteString(key.String())
	authBuilder.WriteString("/")
	authBuilder.WriteString(scope)
	authBuilder.WriteString(",")

	headersToSign := getHeadersToSign(r)

	authBuilder.WriteString("SignedHeaders=")
	authBuilder.WriteString(headersToSign)
	authBuilder.WriteString(",")

	canonicalRequest := createCanonicalRequestV4(r, headersToSign, contentSha)

	stringToSign := CreateStringToSign(
		header.GetFirst(r.Header, header.HXAmzDate).String(),
		scope,
		canonicalRequest,
	)

	authorization := new(authtypes.Authorization)
	authorization.AccessKey = key
	authorization.Scope = scope
	dateKey, err := getDateKey(authorization, reqID)
	if err != nil {
		return "", errs.Wrap(err)
	}
	sc, err := SplitScope(authorization.Scope)
	if err != nil {
		return "", errs.Wrap(err)
	}
	signingKey, err := CalculateSigningKey(dateKey, sc.Region, sc.Service, sc.Resource)
	if err != nil {
		return "", err
	}

	signature := CalculateSignatureV4(signingKey, stringToSign)

	authBuilder.WriteString("Signature=")
	authBuilder.WriteString(signature.String())

	// Replace the original Authorization header
	header.Set(r.Header, header.HAuthorization, header.Value(authBuilder.String()))

	return signature, nil
}

func createCanonicalRequestV4(
	r *http.Request,
	signedHeaders string,
	contentSha authtypes.ContentSha256,
) S3CanonicalRequestV4 {
	// Follows: https://docs.aws.amazon.com/IAM/latest/UserGuide/create-signed-request.html
	//revive:disable:unhandled-error // string builder returns nil error
	//revive:disable:add-constant // simple characters should not be defined
	var canonicalRequest strings.Builder
	canonicalRequest.WriteString(r.Method)
	canonicalRequest.WriteString("\n")
	canonicalRequest.WriteString(urlutils.URIPathEncode(r.URL.Path))
	canonicalRequest.WriteString("\n")

	values := r.URL.Query()

	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, urlutils.URIEncode(k))
	}

	sort.Strings(keys)

	first := true
	for _, k := range keys {
		if strings.EqualFold(k, urlutils.URIEncode(s3types.QXAmzSignature.String())) {
			continue
		}
		for _, v := range values[k] {
			if first {
				first = false
			} else {
				canonicalRequest.WriteString("&")
			}
			canonicalRequest.WriteString(k)
			canonicalRequest.WriteString("=")
			canonicalRequest.WriteString(urlutils.URIEncode(v))
		}
	}
	canonicalRequest.WriteString("\n")

	signedHeader := strings.Split(signedHeaders, ";")
	for _, headerName := range signedHeader {
		canonicalRequest.WriteString(strings.ToLower(headerName))
		canonicalRequest.WriteString(":")
		if headerName == header.HHost.Lower() {
			// NOTE: by the http standard *and* the s3 spec
			// the `Host` header must be trimmed
			canonicalRequest.WriteString(strings.TrimSpace(r.Host))
			canonicalRequest.WriteString("\n")
		} else {
			canonicalRequest.WriteString(header.GetAllString(r.Header, header.NewName(headerName), ","))
			canonicalRequest.WriteString("\n")
		}
	}

	canonicalRequest.WriteString("\n")
	canonicalRequest.WriteString(signedHeaders)
	canonicalRequest.WriteString("\n")
	canonicalRequest.WriteString(contentSha.String())

	return S3CanonicalRequestV4(canonicalRequest.String())
}

func getContentSHA256(r *http.Request) (authtypes.ContentSha256, error) {
	if r == nil {
		return "", errs.Error("nil request")
	}
	contentShaStr := header.GetLast(r.Header, header.HXAmzContentSHA256).String()
	if contentShaStr == "" {
		// Presigned (query-signed) requests don't require the x-amz-content-sha256
		// header — per AWS S3 spec the canonical request uses the literal
		// "UNSIGNED-PAYLOAD" placeholder. Detect by the X-Amz-Algorithm query param.
		if r.URL.Query().Get(s3types.QXAmzAlgorithm.String()) != "" {
			return authtypes.ContentSha256UnsignedPayload, nil
		}

		return "", ErrNoContentSha
	}

	return authtypes.ContentSha256(contentShaStr), nil
}

func getHeadersToSign(r *http.Request) string {
	// AKA: "Canonical Headers" list
	var headers []string
	// Include host and date by default
	headers = append(headers, header.HHost.Lower())
	// Add all headers starting with "x-amz-" and "Content-Type" if present
	for k := range r.Header {
		k = strings.ToLower(k)
		switch {
		case strings.HasPrefix(k, "x-amz-"),
			k == header.HContentMD5.Lower(),
			k == header.HContentType.Lower(),
			k == header.HDate.Lower():
			headers = append(headers, k)
		}
	}

	// Sort headers alphabetically as explained here:
	// https://docs.aws.amazon.com/AmazonS3/latest/API/sig-v4-header-based-auth.html
	sort.Strings(headers)

	// Construct the ';' separated list
	headersToSign := ""
	for _, h := range headers {
		if headersToSign != "" {
			headersToSign += ";"
		}
		headersToSign += h
	}

	return headersToSign
}

// GetAmzDate retrieves the Amazon date from the given request or generates one based on the current time
func GetAmzDate(r *http.Request) string {
	amzDate := header.GetFirst(r.Header, header.HXAmzDate).String()
	if amzDate == "" {
		t := time.Now().In(amz.S3timeZone)
		// Check if we have a date in the header
		dateStr := header.GetFirst(r.Header, header.HDate).String()
		if dateStr != "" {
			if t1, err := time.Parse(time.RFC1123, dateStr); err == nil {
				t = t1
			} else if t1, err = time.Parse(time.RFC1123Z, dateStr); err == nil {
				t = t1
			}
		}
		amzDate = fmt.Sprintf("%d%02d%02dT%02d%02d%02dZ",
			t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second())
	}

	return amzDate
}

// GenerateAmzScope generates a scope based on date and region
func GenerateAmzScope(date string, service amz.AWSServiceType, region s3types.Region) string {
	if date == "" {
		date = amz.DefaultDate
	}
	if region == s3types.NoRegion {
		region = s3types.DefaultRegion
	}
	var scopeSb strings.Builder
	//revive:disable:unhandled-error // string builder returns nil error
	scopeSb.WriteString(date)
	scopeSb.WriteString("/")
	scopeSb.WriteString(region.String())
	scopeSb.WriteString("/")
	scopeSb.WriteString(service.String())
	scopeSb.WriteString("/aws4_request")
	//revive:enable:unhandled-error
	return scopeSb.String()
}

// SplitScope splits the scope into ScopeComponents
func SplitScope(scope string) (authtypes.ScopeComponents, error) {
	split := strings.Split(scope, "/")
	if len(split) != ScopeNumElems {
		return authtypes.ScopeComponents{}, ErrInvalidScope
	}

	return authtypes.ScopeComponents{Date: split[0], Region: split[1], Service: split[2], Resource: split[3]}, nil
}
