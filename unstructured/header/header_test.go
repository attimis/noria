// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package header_test

import (
	"net/http"
	"testing"

	"github.com/attimis/noria/unstructured/header"
)

func TestHeader(t *testing.T) {
	h := http.Header{}
	header.Set(h, header.HXAmzDate, header.Value(" 20130524T000000Z "))
	if got := h.Get("X-Amz-Date"); got != "20130524T000000Z" {
		t.Errorf("Set stored %q", got)
	}
	h["x-amz-meta-a"] = []string{" one ", "", "two"}
	name := header.NewName("x-amz-meta-a")
	if name != "X-Amz-Meta-A" || name.Lower() != "x-amz-meta-a" {
		t.Errorf("NewName = %q", name)
	}
	if got := header.GetFirst(h, name); got != "one" {
		t.Errorf("GetFirst = %q", got)
	}
	if got := header.GetLast(h, name); got != "two" {
		t.Errorf("GetLast = %q", got)
	}
	if got := header.GetAllString(h, name, ","); got != "one,two" {
		t.Errorf("GetAllString = %q", got)
	}
	if got := header.GetAllString(h, name, "; "); got != "one; two" {
		t.Errorf("GetAllString with another separator = %q", got)
	}
	h["X-Amz-Meta-B"] = []string{"only"}
	if got := header.GetAllString(h, header.NewName("x-amz-meta-b"), ","); got != "only" {
		t.Errorf("GetAllString of one value = %q", got)
	}
	if got := header.GetAllString(h, header.HDate, ","); got != "" {
		t.Errorf("GetAllString of a missing header = %q", got)
	}
	if got := header.GetFirst(h, header.HDate); got != header.VEmpty {
		t.Errorf("GetFirst of a missing header = %q", got)
	}
	header.Set(h, header.HXAmzDate)
	if _, ok := h["X-Amz-Date"]; ok {
		t.Error("Set without values did not delete the header")
	}
}
