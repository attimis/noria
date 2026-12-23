// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package s3xml

import (
	"time"

	"github.com/attimis/noria/unstructured/errs"
)

type (
	// XMLTime is the correct time representation for S3
	XMLTime time.Time
)

// MarshalText implements marshaling for xmlTime
func (m XMLTime) MarshalText() ([]byte, error) { //nolint:unparam // as requested by prototype
	return []byte(time.Time(m).Format(time.RFC3339)), nil
}

// UnmarshalText implements unmarshaling for xmlTime
func (m *XMLTime) UnmarshalText(text []byte) error {
	t, err := time.Parse(time.RFC3339, string(text))
	if err == nil {
		*m = XMLTime(t)
	}

	return errs.Wrap(err)
}
