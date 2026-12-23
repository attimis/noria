// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package urlutils_test

import (
	"strings"
	"testing"

	"github.com/attimis/noria/unstructured/urlutils"
)

func TestURIEncode(t *testing.T) {
	const in = "a b/c+d~e_f-g.h%i"
	if got := urlutils.URIEncode(in); got != "a%20b%2Fc%2Bd~e_f-g.h%25i" {
		t.Errorf("URIEncode = %q", got)
	}
	if got := urlutils.URIPathEncode(in); got != "a%20b/c%2Bd~e_f-g.h%25i" {
		t.Errorf("URIPathEncode = %q", got)
	}
	if got := urlutils.URIEncode("日"); got != strings.ToUpper("%e6%97%a5") {
		t.Errorf("URIEncode of non-ASCII = %q", got)
	}
}
