// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package s3xml_test

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/attimis/noria/unstructured/s3types"
	"github.com/attimis/noria/unstructured/s3xml"
)

const listObjects = `<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>examplebucket</Name>
  <Prefix>photos%2F</Prefix>
  <KeyCount>2</KeyCount>
  <MaxKeys>1000</MaxKeys>
  <Delimiter>%2F</Delimiter>
  <EncodingType>url</EncodingType>
  <IsTruncated>true</IsTruncated>
  <NextContinuationToken>token</NextContinuationToken>
  <Contents>
    <Key>photos%2Fa+b.jpg</Key>
    <LastModified>2024-10-12T17:50:30.000Z</LastModified>
    <ETag>&quot;70ee1738b6b21e2c8a43f3a5ab0eee71&quot;</ETag>
    <Size>434234</Size>
    <StorageClass>STANDARD</StorageClass>
  </Contents>
  <Contents>
    <Key>photos%2Fb.jpg</Key>
    <LastModified>2024-10-13T08:00:00Z</LastModified>
    <ETag>&quot;9c8af9a76df052144598c115ef33e511&quot;</ETag>
    <Size>0</Size>
    <Owner><ID>abc</ID><DisplayName>someone</DisplayName></Owner>
    <StorageClass>GLACIER</StorageClass>
  </Contents>
  <CommonPrefixes><Prefix>photos%2F2024%2F</Prefix></CommonPrefixes>
</ListBucketResult>`

const listBuckets = `<?xml version="1.0" encoding="UTF-8"?>
<ListAllMyBucketsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Owner><ID>abc</ID><DisplayName>someone</DisplayName></Owner>
  <Buckets>
    <Bucket><Name>first</Name><CreationDate>2019-12-11T23:32:47+00:00</CreationDate></Bucket>
    <Bucket><Name>second</Name></Bucket>
  </Buckets>
</ListAllMyBucketsResult>`

func TestListBucketResultXML(t *testing.T) {
	var result s3xml.ListBucketResultXML
	if err := xml.Unmarshal([]byte(listObjects), &result); err != nil {
		t.Fatal(err)
	}
	if result.Name != "examplebucket" || result.Prefix != "photos%2F" || result.KeyCount != 2 ||
		result.MaxKeys != 1000 || !result.IsTruncated || result.NextContinuationToken != "token" ||
		result.EncodingType != s3types.EncodingTypeURL {
		t.Errorf("unexpected header fields: %+v", result)
	}
	if len(result.Contents) != 2 || len(result.CommonPrefixes) != 1 {
		t.Fatalf("got %d objects and %d prefixes", len(result.Contents), len(result.CommonPrefixes))
	}
	first, second := result.Contents[0], result.Contents[1]
	if first.Key != "photos%2Fa+b.jpg" || first.Size != 434234 || first.StorageClass != "STANDARD" ||
		first.ETag != "70ee1738b6b21e2c8a43f3a5ab0eee71" || first.Owner != nil {
		t.Errorf("unexpected first object: %+v", first)
	}
	want := time.Date(2024, 10, 12, 17, 50, 30, 0, time.UTC)
	if !time.Time(first.LastModified).Equal(want) {
		t.Errorf("LastModified = %s, want %s", time.Time(first.LastModified), want)
	}
	if second.Owner == nil || second.Owner.DisplayName != "someone" || second.StorageClass != "GLACIER" {
		t.Errorf("unexpected second object: %+v", second)
	}
	if result.CommonPrefixes[0].Prefix != "photos%2F2024%2F" {
		t.Errorf("unexpected prefix: %+v", result.CommonPrefixes[0])
	}
}

func TestListAllMyBucketsResultXML(t *testing.T) {
	var result s3xml.ListAllMyBucketsResultXML
	if err := xml.Unmarshal([]byte(listBuckets), &result); err != nil {
		t.Fatal(err)
	}
	buckets := result.Buckets.Bucket
	if result.Owner.ID != "abc" || len(buckets) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}
	if buckets[0].Name != "first" || buckets[0].CreationDate == nil ||
		time.Time(*buckets[0].CreationDate).Year() != 2019 {
		t.Errorf("unexpected first bucket: %+v", buckets[0])
	}
	if buckets[1].Name != "second" || buckets[1].CreationDate != nil {
		t.Errorf("unexpected second bucket: %+v", buckets[1])
	}
}

func TestRoundTrip(t *testing.T) {
	modified := s3xml.XMLTime(time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC))
	in := s3xml.ListBucketResultXML{
		XMLName:        xml.Name{Local: "ListBucketResult"},
		Name:           "b",
		KeyCount:       1,
		Contents:       []s3xml.ContentsXML{{Key: "k", Size: 7, LastModified: modified, ETag: "e"}},
		CommonPrefixes: []s3xml.CommonPrefixesXML{{Prefix: "p/"}},
	}
	data, err := xml.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<LastModified>2025-01-02T03:04:05Z</LastModified>") {
		t.Errorf("unexpected time format in %s", data)
	}
	if !strings.Contains(string(data), "<ETag>&#34;e&#34;</ETag>") {
		t.Errorf("the ETag is not quoted in %s", data)
	}
	var out s3xml.ListBucketResultXML
	if err := xml.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Contents) != 1 || out.Contents[0].Key != "k" || out.Contents[0].Size != 7 ||
		out.Contents[0].ETag != "e" || !time.Time(out.Contents[0].LastModified).Equal(time.Time(modified)) ||
		len(out.CommonPrefixes) != 1 || out.CommonPrefixes[0].Prefix != "p/" {
		t.Errorf("round trip changed the listing: %+v", out)
	}
}

func TestXMLTimeRejectsOtherFormats(t *testing.T) {
	var parsed s3xml.XMLTime
	if err := parsed.UnmarshalText([]byte("Fri, 24 May 2013 00:00:00 GMT")); err == nil {
		t.Error("no error for a non RFC 3339 time")
	}
	if !time.Time(parsed).IsZero() {
		t.Error("time was set despite the error")
	}
}

func TestLocationConstraintXML(t *testing.T) {
	for doc, want := range map[string]s3types.Region{
		`<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">eu-west-2</LocationConstraint>`: "eu-west-2",
		`<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/"/>`:                              s3types.NoRegion,
	} {
		var location s3xml.LocationConstraintXML
		if err := xml.Unmarshal([]byte(doc), &location); err != nil {
			t.Fatal(err)
		}
		if location.LocationConstraint != want {
			t.Errorf("%s: region %q, want %q", doc, location.LocationConstraint, want)
		}
	}
}
