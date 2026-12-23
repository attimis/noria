// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

// Package s3client is a small client for an S3 store: it lists buckets and
// objects, and gets, puts and deletes objects, signing each request with
// AWS Signature Version 4.
package s3client

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/attimis/noria/unstructured/amz"
	"github.com/attimis/noria/unstructured/authtypes"
	"github.com/attimis/noria/unstructured/errs"
	"github.com/attimis/noria/unstructured/header"
	"github.com/attimis/noria/unstructured/s3types"
	"github.com/attimis/noria/unstructured/s3xml"
	"github.com/attimis/noria/unstructured/sigv4"
)

// DefaultUserAgent is sent when Config.UserAgent is empty.
const DefaultUserAgent = "attimis-noria"

// Config says where a store is and how to sign for it.
type Config struct {
	// Endpoint is the address of the store, "host[:port]" or
	// "scheme://host[:port]". Without a scheme, https is used.
	Endpoint string
	// AccessKey and SecretKey are the credentials requests are signed with.
	AccessKey string
	SecretKey string
	// Region is the region requests are signed for; us-east-1 when empty.
	Region string
	// UseRegion puts the region into the host name, as AWS does
	// ([bucket.]s3.<region>.<endpoint host without "s3.">), and looks up the
	// region of each bucket before the first request to it.
	UseRegion bool
	// PathStyle puts the bucket into the path (host/bucket/key) in place of
	// the host name (bucket.host/key).
	PathStyle bool
	// HTTPClient sends the requests; http.DefaultClient when nil.
	HTTPClient *http.Client
	// UserAgent is sent with every request; DefaultUserAgent when empty.
	UserAgent string
}

// Client sends requests to one store. It is safe for concurrent use.
type Client struct {
	scheme     string
	host       string
	accessKey  authtypes.AccessKey
	secretKey  authtypes.SecretKey
	region     s3types.Region
	useRegion  bool
	style      s3types.BucketStyle
	httpClient *http.Client
	userAgent  string

	regionsMu sync.Mutex
	regions   map[string]s3types.Region // bucket → region, when useRegion
}

// New returns a client for the store cfg describes.
func New(cfg Config) (*Client, error) {
	raw := strings.TrimSpace(cfg.Endpoint)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	endpoint, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if endpoint.Host == "" {
		return nil, errors.New("s3client: endpoint has no host: " + cfg.Endpoint)
	}
	c := &Client{
		scheme:     endpoint.Scheme,
		host:       endpoint.Host,
		accessKey:  authtypes.AccessKey(cfg.AccessKey),
		secretKey:  authtypes.SecretKey(cfg.SecretKey),
		region:     s3types.Region(cfg.Region),
		useRegion:  cfg.UseRegion,
		style:      s3types.DNSBucket,
		httpClient: cfg.HTTPClient,
		userAgent:  cfg.UserAgent,
		regions:    map[string]s3types.Region{},
	}
	if c.region == s3types.NoRegion {
		c.region = s3types.DefaultRegion
	}
	if cfg.PathStyle {
		c.style = s3types.PathBucket
	}
	if c.httpClient == nil {
		c.httpClient = http.DefaultClient
	}
	if c.userAgent == "" {
		c.userAgent = DefaultUserAgent
	}

	return c, nil
}

// ListBuckets lists the buckets of the account. With UseRegion, only the
// buckets of the configured region are listed.
func (c *Client) ListBuckets(ctx context.Context) (*s3xml.ListAllMyBucketsResultXML, error) {
	target := c.url("", "", c.region)
	if c.useRegion {
		target.RawQuery = url.Values{s3types.QBucketRegion.String(): {c.region.String()}}.Encode()
	}
	req, err := c.request(ctx, http.MethodGet, target, c.region, nil, 0, "", nil)
	if err != nil {
		return nil, err
	}
	result := &s3xml.ListAllMyBucketsResultXML{}
	if err := c.doXML(req, result); err != nil {
		return nil, err
	}

	return result, nil
}

// ListObjectsOptions narrows a listing. The zero value lists the first page
// of the whole bucket.
type ListObjectsOptions struct {
	// Prefix limits the listing to keys that start with it.
	Prefix string
	// Delimiter groups the keys that contain it after the prefix into
	// CommonPrefixes, as folders.
	Delimiter string
	// StartAfter lists only keys after it.
	StartAfter string
	// ContinuationToken asks for the page after the one whose
	// NextContinuationToken it is.
	ContinuationToken string
	// MaxKeys limits the size of the page; the store's limit (1000 for AWS)
	// when 0.
	MaxKeys int
}

// ListObjects lists one page of the objects of a bucket. When IsTruncated is
// set in the result, NextContinuationToken asks for the next page. The keys
// and prefixes of the result are plain, not URL-encoded.
func (c *Client) ListObjects(
	ctx context.Context,
	bucket string,
	opts ListObjectsOptions,
) (*s3xml.ListBucketResultXML, error) {
	// Keys are asked for URL-encoded, since XML cannot carry every byte a key
	// may hold, and decoded below.
	query := url.Values{
		s3types.QListType.String():     {"2"},
		s3types.QEncodingType.String(): {s3types.EncodingTypeURL.String()},
	}
	for name, value := range map[s3types.S3URLQueryKey]string{
		s3types.QPrefix:            opts.Prefix,
		s3types.QDelimiter:         opts.Delimiter,
		s3types.QStartAfter:        opts.StartAfter,
		s3types.QContinuationToken: opts.ContinuationToken,
	} {
		if value != "" {
			query.Set(name.String(), value)
		}
	}
	if opts.MaxKeys > 0 {
		query.Set(s3types.QMaxKeys.String(), strconv.Itoa(opts.MaxKeys))
	}
	region, err := c.bucketRegion(ctx, bucket)
	if err != nil {
		return nil, err
	}
	target := c.url(bucket, "", region)
	target.RawQuery = query.Encode()
	req, err := c.request(ctx, http.MethodGet, target, region, nil, 0, "", nil)
	if err != nil {
		return nil, err
	}
	result := &s3xml.ListBucketResultXML{}
	if err := c.doXML(req, result); err != nil {
		return nil, err
	}
	decodeListing(result)

	return result, nil
}

// GetObject downloads an object. The caller reads and closes the body of the
// response. A status other than 2xx is returned as a *ResponseError.
func (c *Client) GetObject(ctx context.Context, bucket, key string) (*http.Response, error) {
	region, err := c.bucketRegion(ctx, bucket)
	if err != nil {
		return nil, err
	}
	// The transport must not ask for, and then undo, compression: the bytes
	// are returned as the store sends them.
	headers := map[string]string{header.HAcceptEncoding.String(): "identity"}
	req, err := c.request(ctx, http.MethodGet, c.url(bucket, key, region), region, nil, 0, "", headers)
	if err != nil {
		return nil, err
	}

	return c.do(req)
}

// PutObjectOptions describes the body of an upload.
type PutObjectOptions struct {
	// ContentType is stored with the object; application/octet-stream when
	// empty.
	ContentType string
	// ContentSHA256 is the SHA-256 of the body in hex. When empty the body is
	// sent unsigned (UNSIGNED-PAYLOAD).
	ContentSHA256 string
}

// PutObject uploads size bytes of body as an object.
func (c *Client) PutObject(
	ctx context.Context,
	bucket, key string,
	body io.Reader,
	size int64,
	opts PutObjectOptions,
) error {
	if size < 0 {
		return errors.New("s3client: the size of the body must be known")
	}
	region, err := c.bucketRegion(ctx, bucket)
	if err != nil {
		return err
	}
	contentType := opts.ContentType
	if contentType == "" {
		contentType = header.VApplicationOctet.String()
	}
	payloadHash := authtypes.ContentSha256(opts.ContentSHA256)
	if payloadHash == "" {
		payloadHash = authtypes.ContentSha256UnsignedPayload
	}
	if size == 0 {
		payloadHash = authtypes.ContentSha256Empty
	}
	headers := map[string]string{header.HContentType.String(): contentType}
	req, err := c.request(ctx, http.MethodPut, c.url(bucket, key, region), region, body, size, payloadHash, headers)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}

	return drain(resp)
}

// DeleteObject deletes an object. Deleting a key that does not exist is not an
// error for S3.
func (c *Client) DeleteObject(ctx context.Context, bucket, key string) error {
	region, err := c.bucketRegion(ctx, bucket)
	if err != nil {
		return err
	}
	req, err := c.request(ctx, http.MethodDelete, c.url(bucket, key, region), region, nil, 0, "", nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}

	return drain(resp)
}

// url returns the address of a bucket or an object in a region. The host is
//
//	with UseRegion:    [bucket.]s3.region.(host without "s3." prefix)
//	without UseRegion: [bucket.]host
//
// and the bucket goes into the path in place of the host for path style.
func (c *Client) url(bucket, key string, region s3types.Region) *url.URL {
	host := c.host
	if c.useRegion {
		host = "s3." + region.String() + "." + strings.TrimPrefix(host, "s3.")
	}
	path := "/"
	if bucket != "" {
		if c.style == s3types.DNSBucket {
			host = bucket + "." + host
		} else {
			path += bucket + "/"
		}
	}

	return &url.URL{Scheme: c.scheme, Host: host, Path: path + key}
}

// request builds a request and signs it for region. A nil body means an
// empty payload; an empty payloadHash means the hash of an empty payload.
func (c *Client) request(
	ctx context.Context,
	method string,
	target *url.URL,
	region s3types.Region,
	body io.Reader,
	size int64,
	payloadHash authtypes.ContentSha256,
	headers map[string]string,
) (*http.Request, error) {
	if body == nil || size == 0 {
		body = http.NoBody
		size = 0
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, err
	}
	req.ContentLength = size
	header.Set(req.Header, header.HUserAgent, header.Value(c.userAgent))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	if payloadHash == "" {
		payloadHash = authtypes.ContentSha256Empty
	}
	header.Set(req.Header, header.HXAmzDate, header.Value(amz.GetDate(time.Now().UTC())))
	header.Set(req.Header, header.HXAmzContentSHA256, payloadHash)
	if _, err = sigv4.SignHTTPRequestV4(req, amz.S3, region, c.accessKey, c.dateKey); err != nil {
		return nil, err
	}

	return req, nil
}

// dateKey derives the key for the day of a signature from the secret key.
func (c *Client) dateKey(a *authtypes.Authorization, _ errs.RequestID) (authtypes.DateKey, error) {
	sc, err := sigv4.SplitScope(a.Scope)
	if err != nil {
		return nil, err
	}

	return sigv4.CalculateDateKey(c.secretKey, sc.Date)
}

// do sends a request. A status other than 2xx is returned as a
// *ResponseError, with the body of the response read and closed.
func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		defer resp.Body.Close()

		return nil, newResponseError(resp)
	}

	return resp, nil
}

// doXML sends a request and decodes the XML document of the response into v.
func (c *Client) doXML(req *http.Request, v any) error {
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := xml.NewDecoder(resp.Body).Decode(v); err != nil {
		return errors.New("s3client: cannot decode the response: " + err.Error())
	}

	return nil
}

// drain reads what is left of the body of a response and closes it, so that
// the connection can be reused.
func drain(resp *http.Response) error {
	_, err := io.Copy(io.Discard, resp.Body)
	if closeErr := resp.Body.Close(); err == nil {
		err = closeErr
	}

	return err
}

// decodeListing undoes the URL encoding of the keys of a listing
// (encoding-type=url).
func decodeListing(result *s3xml.ListBucketResultXML) {
	if result.EncodingType != s3types.EncodingTypeURL {
		return
	}
	decode := func(v string) string {
		if d, err := url.QueryUnescape(v); err == nil {
			return d
		}

		return v
	}
	result.Prefix = decode(result.Prefix)
	result.Delimiter = decode(result.Delimiter)
	result.StartAfter = decode(result.StartAfter)
	for i := range result.Contents {
		result.Contents[i].Key = decode(result.Contents[i].Key)
	}
	for i := range result.CommonPrefixes {
		result.CommonPrefixes[i].Prefix = decode(result.CommonPrefixes[i].Prefix)
	}
	result.EncodingType = ""
}
