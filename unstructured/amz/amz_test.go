// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package amz_test

import (
	"testing"
	"time"

	"github.com/attimis/noria/unstructured/amz"
)

func TestGetDate(t *testing.T) {
	at := time.Date(2013, time.May, 24, 2, 0, 0, 0, time.FixedZone("CEST", 2*60*60))
	if got := amz.GetDate(at); got != "20130524T000000Z" {
		t.Errorf("GetDate = %q", got)
	}
}

func TestAWSServiceType(t *testing.T) {
	if amz.S3.String() != "s3" || amz.SQS.String() != "sqs" || amz.AWSServiceType(7).String() != "undefined" {
		t.Errorf("String() = %q, %q, %q", amz.S3, amz.SQS, amz.AWSServiceType(7))
	}
}
