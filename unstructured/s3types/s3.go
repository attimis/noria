// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package s3types holds the types of S3 names: buckets, keys, regions, entity tags
package s3types

import (
	"html"
	"strings"
)

type (
	// Bucket represent a safe bucket name
	Bucket string
	// BucketStyle dns vs path
	BucketStyle bool
	// Key represents any S3 key
	Key string
	// ETag is an identifier (usually a hash) of object data
	ETag string
	// Region is a safe region name
	Region string
	// ChecksumAlgorithm is the algorithm used to checksum objects
	ChecksumAlgorithm string
	// StorageClass are the possible storageclasses
	StorageClass string
	// EncodingType tells us if some fields are url-encoded or not
	EncodingType string
	// S3URLQueryKey is a key in the Query part of the URL in an S3 request
	// e.g.: "http://s3.tld/path?KEY=value
	S3URLQueryKey string
)

const (
	// NoBucket is the empty S3 Bucket
	NoBucket Bucket = ""

	// DNSBucket use bucket in dns names
	DNSBucket BucketStyle = false
	// PathBucket use bucket in path
	PathBucket BucketStyle = true

	// NoKey is the empty S3 Key
	NoKey Key = ""

	// DefaultRegion is returned when no region is specified
	DefaultRegion Region = "us-east-1"
	// NoRegion is an error region
	NoRegion Region = ""

	// EncodingTypeURL tells us that some fields are url-encoded
	EncodingTypeURL EncodingType = "url"

	// QBucketRegion query parameter
	QBucketRegion S3URLQueryKey = "bucket-region"
	// QContinuationToken is the query parameter for the continuation token
	QContinuationToken S3URLQueryKey = "continuation-token"
	// QDelimiter is the query parameter for a delimiter
	QDelimiter S3URLQueryKey = "delimiter"
	// QEncodingType is the encoding in the response
	QEncodingType S3URLQueryKey = "encoding-type"
	// QListType is the query parameter for the listing type (v1/v2)
	QListType S3URLQueryKey = "list-type"
	// QLocation for GetBucketLocation
	QLocation S3URLQueryKey = "location"
	// QMaxKeys is the query parameter for the listing type (v1/v2)
	QMaxKeys S3URLQueryKey = "max-keys"
	// QPrefix is the query parameter for a prefix
	QPrefix S3URLQueryKey = "prefix"
	// QStartAfter is the query parameter for the "start-after" key
	QStartAfter S3URLQueryKey = "start-after"
	// QXAmzAlgorithm query parameter
	QXAmzAlgorithm S3URLQueryKey = "X-Amz-Algorithm"
	// QXAmzSignature query parameter
	QXAmzSignature S3URLQueryKey = "X-Amz-Signature"
)

// String converts Bucket to string
func (b Bucket) String() string {
	return string(b)
}

// String converts an S3 key to a string
func (k Key) String() string {
	return string(k)
}

// NewETag strips possible quotes from a raw Etag
func NewETag(raw string) ETag {
	const encodedQuote = "&#34;"
	if strings.HasPrefix(raw, encodedQuote) {
		raw = html.UnescapeString(raw)
	}
	rawUnquoted := strings.Trim(raw, "\"")

	return ETag(rawUnquoted)
}

// String converts ETag to string
func (e ETag) String() string {
	return string(e)
}

// Quoted returns a quoted ETag
func (e ETag) Quoted() string {
	return "\"" + e.String() + "\""
}

// MarshalText implements marshaling for XMLETag
func (e ETag) MarshalText() ([]byte, error) { //nolint:unparam // as requested by prototype
	return []byte(e.Quoted()), nil
}

// UnmarshalText implements unmarshaling for XMLETag
func (e *ETag) UnmarshalText(text []byte) error { //nolint:unparam // as requested by prototype
	*e = NewETag(string(text))

	return nil
}

// String converts the Region type
func (r Region) String() string {
	return string(r)
}

// String converts a storage class
func (s StorageClass) String() string {
	return string(s)
}

// String converts the encoding type
func (e EncodingType) String() string {
	return string(e)
}

// String converts a s3 url query key to string
func (q S3URLQueryKey) String() string {
	return string(q)
}
