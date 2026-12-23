// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package authtypes

type (
	// ContentSha256 **HEX** sha256 used in S3 signatures. Can be 'UNSIGNED-PAYLOAD'
	ContentSha256 string
)

const (
	// ContentSha256Empty for empty body
	ContentSha256Empty ContentSha256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	// ContentSha256UnsignedPayload unsigned-payload
	ContentSha256UnsignedPayload ContentSha256 = "UNSIGNED-PAYLOAD"
)

// String interface
func (cs ContentSha256) String() string {
	return string(cs)
}
