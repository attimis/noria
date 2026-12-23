// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package s3xml holds the S3 xml documents of the list operations.
//
// # The neutral model
//
// Besides the xml tag, fields carry a neutral tag that says where their value
// belongs in a store-neutral description of buckets and objects: one model
// that a listing can be translated to and from, whatever store it came
// from, without conversion code written per type.
//
// The tag names the field in the neutral model. A dot descends into a
// nested value: neutral:"Properties.ContentLength" is the ContentLength of the
// object's Properties. neutral:"*" marks a wrapper that exists only in the
// xml; its fields are mapped as if they belonged to the parent. A field
// without a neutral tag has no counterpart in the neutral model.
//
// S3 spells the position in a listing differently in the two versions of
// ListObjects, where the neutral model has one name for it. Those fields
// carry neutral-list-v1 or neutral-list-v2 instead: the neutral name that
// holds for a listing of that version only.
//
// Nothing in this module reads the tag, and encoding/xml ignores it. It is
// kept so that a translator can be driven by the types alone, and it is not
// part of the module's compatibility promise.
package s3xml

import (
	"encoding/xml"

	"github.com/attimis/noria/unstructured/s3types"
)

//nolint:tagliatelle // xml no-camel-case is imposed by S3
type (
	// BucketXML implements S3 xml document
	BucketXML struct {
		XMLName      xml.Name `xml:"Bucket"`
		Name         string   `xml:"Name" neutral:"Name"`
		CreationDate *XMLTime `xml:"CreationDate" neutral:"Properties.CreationTime"`
	}

	// BucketsXML implements S3 xml document
	BucketsXML struct {
		XMLName xml.Name    `xml:"Buckets"`
		Bucket  []BucketXML `neutral:"Buckets"`
	}

	// CommonPrefixesXML implements S3 xml document
	CommonPrefixesXML struct {
		XMLName xml.Name `xml:"CommonPrefixes"`
		Prefix  string   `xml:"Prefix" neutral:"CommonPrefixes"`
	}

	// ListBucketResultXML implements S3 xml document
	ListBucketResultXML struct {
		XMLName        xml.Name
		Name           string              `xml:"Name" neutral:"Name"`
		Prefix         string              `xml:"Prefix" neutral:"Prefix"`
		StartAfter     string              `xml:"StartAfter,omitempty" neutral:"StartAfter"`
		Marker         string              `xml:"Marker,omitempty" neutral-list-v1:"Marker"`
		NextMarker     string              `xml:"NextMarker,omitempty" neutral-list-v1:"NextMarker"`
		Delimiter      string              `xml:"Delimiter,omitempty" neutral:"Delimiter"`
		MaxKeys        int                 `xml:"MaxKeys,omitempty" neutral:"MaxResults"`
		KeyCount       int                 `xml:"KeyCount" neutral:"KeyCount"`
		IsTruncated    bool                `xml:"IsTruncated" neutral:"IsTruncated"`
		Contents       []ContentsXML       `neutral:"Objects"`
		CommonPrefixes []CommonPrefixesXML `neutral:"*"`

		ContinuationToken     string               `xml:"ContinuationToken,omitempty" neutral-list-v2:"Marker"`
		NextContinuationToken string               `xml:"NextContinuationToken,omitempty" neutral-list-v2:"NextMarker"`
		EncodingType          s3types.EncodingType `xml:"EncodingType,omitempty" neutral:"EncodingType"`
	}

	// ListAllMyBucketsResultXML implements S3 xml document
	ListAllMyBucketsResultXML struct {
		XMLName xml.Name
		Owner   OwnerXML   `neutral:"Owner"`
		Buckets BucketsXML `neutral:"*"`
	}

	// OwnerXML implements S3 xml document
	OwnerXML struct {
		XMLName     xml.Name `xml:"Owner"`
		ID          string   `xml:"ID,omitempty" neutral:"ID"`
		DisplayName string   `xml:"DisplayName,omitempty" neutral:"Name"`
	}

	// RestoreStatusXML implements S3 xml document
	RestoreStatusXML struct {
		XMLName             xml.Name `xml:"RestoreStatus,omitempty"`
		IsRestoreInProgress *bool    `xml:"IsRestoreInProgress,omitempty"`
		RestoreExpiryDate   XMLTime  `xml:"RestoreExpiryDate,omitempty"`
	}

	// ContentsXML implements S3 xml document
	ContentsXML struct {
		XMLName           xml.Name                  `xml:"Contents"`
		Key               string                    `xml:"Key" neutral:"Name"`
		ChecksumAlgorithm s3types.ChecksumAlgorithm `xml:"ChecksumAlgorithm,omitempty"`
		LastModified      XMLTime                   `xml:"LastModified,omitempty" neutral:"Properties.LastModified"`
		ETag              s3types.ETag              `xml:"ETag,omitempty" neutral:"Properties.Etag"`
		Size              int64                     `xml:"Size" neutral:"Properties.ContentLength"`
		Owner             *OwnerXML                 `xml:"Owner,omitempty" neutral:"Properties.Owner"`
		StorageClass      s3types.StorageClass      `xml:"StorageClass,omitempty" neutral:"Properties.StorageClass"`
		RestoreStatus     *RestoreStatusXML
	}

	// LocationConstraintXML implements S3 xml document
	LocationConstraintXML struct {
		XMLName            xml.Name
		LocationConstraint s3types.Region `xml:",chardata"`
	}
)
