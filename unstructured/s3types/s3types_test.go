// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package s3types_test

import (
	"testing"

	"github.com/attimis/noria/unstructured/s3types"
)

func TestETag(t *testing.T) {
	// The inputs are what servers send in the ETag header or element; the
	// raw string literals only spare escaping the quotes.
	for in, want := range map[string]s3types.ETag{
		`"abc"`:         "abc",   // quoted, as S3 sends it
		`abc`:           "abc",   // already unquoted
		`&#34;abc&#34;`: "abc",   // quotes HTML-escaped, as some servers send them in XML
		`"abc-2"`:       "abc-2", // multipart upload tag
		``:              "",      // no tag at all: stays empty, nothing is added
	} {
		if got := s3types.NewETag(in); got != want {
			t.Errorf("NewETag(%q) = %q, want %q", in, got, want)
		}
		var parsed s3types.ETag
		if err := parsed.UnmarshalText([]byte(in)); err != nil || parsed != want {
			t.Errorf("UnmarshalText(%q) = %q, %v", in, parsed, err)
		}
	}
	tag := s3types.ETag("abc")
	if tag.String() != "abc" || tag.Quoted() != `"abc"` {
		t.Errorf("String() = %q, Quoted() = %q", tag.String(), tag.Quoted())
	}
	if text, err := tag.MarshalText(); err != nil || string(text) != `"abc"` {
		t.Errorf("MarshalText() = %q, %v", text, err)
	}
}
