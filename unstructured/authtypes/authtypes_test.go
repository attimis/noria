// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package authtypes_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/attimis/noria/unstructured/authtypes"
)

func TestContentSha256Empty(t *testing.T) {
	sum := sha256.Sum256(nil)
	if got := hex.EncodeToString(sum[:]); got != authtypes.ContentSha256Empty.String() {
		t.Errorf("ContentSha256Empty = %s, want %s", authtypes.ContentSha256Empty, got)
	}
}
