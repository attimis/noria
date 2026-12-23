// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package s3client

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"

	"github.com/attimis/noria/unstructured/header"
	"github.com/attimis/noria/unstructured/s3types"
	"github.com/attimis/noria/unstructured/s3xml"
)

// BucketRegion returns the region of a bucket. Without UseRegion it is the
// configured region; with UseRegion it is asked of the store once and
// remembered.
func (c *Client) BucketRegion(ctx context.Context, bucket string) (string, error) {
	region, err := c.bucketRegion(ctx, bucket)

	return region.String(), err
}

func (c *Client) bucketRegion(ctx context.Context, bucket string) (s3types.Region, error) {
	if !c.useRegion || bucket == "" {
		return c.region, nil
	}
	c.regionsMu.Lock()
	region, ok := c.regions[bucket]
	c.regionsMu.Unlock()
	if ok {
		return region, nil
	}
	region, err := c.lookUpRegion(ctx, bucket)
	if err != nil {
		return s3types.NoRegion, err
	}
	c.regionsMu.Lock()
	c.regions[bucket] = region
	c.regionsMu.Unlock()

	return region, nil
}

// lookUpRegion asks for the location of a bucket (GET ?location), signed for
// the configured region. A store answers with the location, or, when the
// bucket is in another region, refuses the request with 400 and names the
// region in the error document.
func (c *Client) lookUpRegion(ctx context.Context, bucket string) (s3types.Region, error) {
	target := c.url(bucket, "", c.region)
	target.RawQuery = s3types.QLocation.String()
	req, err := c.request(ctx, http.MethodGet, target, c.region, nil, 0, "", nil)
	if err != nil {
		return s3types.NoRegion, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return s3types.NoRegion, err
	}
	defer resp.Body.Close()

	// AWS sends the region of the bucket also when it refuses the request
	// for the wrong region.
	if region := header.GetLast(resp.Header, header.HXAmzBucketRegion); region != header.VEmpty {
		return s3types.Region(region), nil
	}
	switch {
	case resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices:
		var location s3xml.LocationConstraintXML
		if err := xml.NewDecoder(io.LimitReader(resp.Body, maxErrorBody)).Decode(&location); err != nil {
			return s3types.NoRegion, errors.New("s3client: cannot decode the location of the bucket: " + err.Error())
		}

		return locationRegion(location.LocationConstraint), nil
	case resp.StatusCode == http.StatusBadRequest:
		respErr := newResponseError(resp)
		if respErr.Region == "" {
			return s3types.NoRegion, respErr
		}

		return s3types.Region(respErr.Region), nil
	default:
		return s3types.NoRegion, newResponseError(resp)
	}
}

// locationRegion turns a location constraint into a region: an empty one is
// us-east-1, and "EU" is the old name of eu-west-1.
func locationRegion(location s3types.Region) s3types.Region {
	switch location {
	case s3types.NoRegion:
		return s3types.DefaultRegion
	case "EU":
		return "eu-west-1"
	default:
		return location
	}
}
