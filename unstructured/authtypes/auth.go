// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package authtypes holds the types of S3 credentials, signatures and payload hashes
package authtypes

type (
	// AccessKey is the S3 "public key" or Storage Account for Azure
	AccessKey string
	// SecretKey is the S3 "private key"
	SecretKey string
	// DateKey is an intermediate secret key, derived from the actual secret key and the amz date
	DateKey []byte
	// SigningKey is an intermediate secret key, derived from the actual secret key plus the access key scope
	SigningKey []byte

	// ScopeComponents holds the components that come from AWS Scope
	ScopeComponents struct {
		Date     string
		Region   string
		Service  string
		Resource string
	}
	// Authorization structure containing information on an authorization header
	Authorization struct {
		AccessKey     AccessKey
		Scope         string
		Signature     string // an S3 SigV2 or SigV4 signature
		AmzDate       string
		Expiration    string
		SignedHeaders string
	}
	// SignatureS3V4 signature v4 type. Hex-Encoded
	SignatureS3V4 string
)

const (
	// DateFmt defines the format string for the date as used in the AWS Credential header
	DateFmt = "20060102"
)

// String interface
func (s SignatureS3V4) String() string {
	return string(s)
}

// String converts the "public key" to string
func (a *AccessKey) String() string {
	return string(*a)
}

// String converts the "private key" to string
func (s *SecretKey) String() string {
	return string(*s)
}

// Bytes converts the intermediate "private key" to []byte
func (s *SigningKey) Bytes() []byte {
	return []byte(*s)
}

// Bytes converts the intermediate "date key" to []byte
func (d DateKey) Bytes() []byte {
	return []byte(d)
}

// IsZero checks if the given date key is empty
func (d *DateKey) IsZero() bool {
	return d == nil || len(d.Bytes()) == 0
}
