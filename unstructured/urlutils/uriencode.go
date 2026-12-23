// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package urlutils

import (
	"fmt"
	"strings"
)

func byteToHex(b byte) string {
	return fmt.Sprintf("%%%0.2X", b)
}

// URIPathEncode replaces reserved characters in the URI path with their hex values
func URIPathEncode(input string) string {
	return uriEncodeInternal(input, false)
}

// URIEncode replaces reserved characters in the URI with their hex values
func URIEncode(input string) string {
	return uriEncodeInternal(input, true)
}

func uriEncodeInternal(input string, encodeSlash bool) string {
	var stringBuilder strings.Builder
	for _, ch := range []byte(input) {
		//revive:disable:unhandled-error // string builder returns nil error
		switch {
		case (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') ||
			ch == '_' || ch == '-' || ch == '~' || ch == '.':
			stringBuilder.WriteByte(ch)
		case ch == '/' && !encodeSlash:
			stringBuilder.WriteRune('/')
		default:
			stringBuilder.WriteString(byteToHex(ch))
		}
		//revive:enable:unhandled-error
	}

	return stringBuilder.String()
}
