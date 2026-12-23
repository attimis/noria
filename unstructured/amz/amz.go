// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package amz common amazon constants
package amz

import (
	"fmt"
	"time"
)

type (
	AWSServiceType int
)

const (
	// S3 AWS service type
	S3 AWSServiceType = iota
	// SQS AWS service type
	SQS
)

const (
	DefaultDate = "20130524"
)

var (
	S3timeZone = time.FixedZone("GMT", 0)
)

// String converts from AWSServiceType to string
func (s AWSServiceType) String() string {
	if s < S3 || s > SQS {
		return "undefined"
	}
	return [...]string{
		"s3",
		"sqs",
	}[s]
}

func GetDate(t time.Time) string {
	t = t.UTC()
	return fmt.Sprintf("%d%02d%02dT%02d%02d%02dZ",
		t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second())
}
