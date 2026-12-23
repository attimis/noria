// Copyright 2026 Attimis Corporation
// SPDX-License-Identifier: Apache-2.0 OR Apache-2.0 WITH LLVM-exception

package s3client_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/attimis/noria/unstructured/s3client"
)

// newStore starts a fake store and returns a config whose requests reach it
// whatever host name they are for, so that tests can check the host names.
func newStore(t *testing.T, endpoint string, handler http.HandlerFunc) s3client.Config {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	addr := srv.Listener.Addr().String()
	dialer := &net.Dialer{}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, addr)
		},
	}
	t.Cleanup(transport.CloseIdleConnections)

	return s3client.Config{
		Endpoint:   endpoint,
		AccessKey:  "AKIDEXAMPLE",
		SecretKey:  "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
		HTTPClient: &http.Client{Transport: transport},
	}
}

func newClient(t *testing.T, cfg s3client.Config) *s3client.Client {
	t.Helper()
	c, err := s3client.New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	return c
}

// checkSigned fails unless the request is signed by AKIDEXAMPLE for region.
func checkSigned(t *testing.T, r *http.Request, region string) {
	t.Helper()
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=AKIDEXAMPLE/") ||
		!strings.Contains(auth, "/"+region+"/s3/aws4_request") {
		t.Errorf("Authorization = %q, want a signature for %s", auth, region)
	}
	if r.Header.Get("X-Amz-Date") == "" || r.Header.Get("X-Amz-Content-Sha256") == "" {
		t.Errorf("X-Amz-Date or X-Amz-Content-Sha256 missing: %v", r.Header)
	}
}

func TestNew(t *testing.T) {
	for _, endpoint := range []string{"", "https://", "http://[::1"} {
		if _, err := s3client.New(s3client.Config{Endpoint: endpoint}); err == nil {
			t.Errorf("New(%q) returned no error", endpoint)
		}
	}
}

func TestListBuckets(t *testing.T) {
	cfg := newStore(t, "store.test", func(w http.ResponseWriter, r *http.Request) {
		checkSigned(t, r, "us-east-1")
		if r.Host != "store.test" || r.URL.Path != "/" || r.Method != http.MethodGet {
			t.Errorf("request = %s %s%s", r.Method, r.Host, r.URL.Path)
		}
		if ua := r.Header.Get("User-Agent"); ua != s3client.DefaultUserAgent {
			t.Errorf("User-Agent = %q", ua)
		}
		io.WriteString(w, `<ListAllMyBucketsResult><Owner><ID>o</ID></Owner><Buckets>`+
			`<Bucket><Name>one</Name><CreationDate>2026-01-02T03:04:05.000Z</CreationDate></Bucket>`+
			`<Bucket><Name>two</Name><CreationDate>2026-01-02T03:04:05.000Z</CreationDate></Bucket>`+
			`</Buckets></ListAllMyBucketsResult>`)
	})
	// No scheme: https. The fake store speaks http, so give the scheme.
	cfg.Endpoint = "http://" + cfg.Endpoint

	result, err := newClient(t, cfg).ListBuckets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n := len(result.Buckets.Bucket); n != 2 || result.Buckets.Bucket[1].Name != "two" {
		t.Errorf("buckets = %+v", result.Buckets.Bucket)
	}
}

func TestListObjects(t *testing.T) {
	cfg := newStore(t, "http://store.test:9000", func(w http.ResponseWriter, r *http.Request) {
		checkSigned(t, r, "eu-central-1")
		// Path style: the bucket is in the path.
		if r.Host != "store.test:9000" || r.URL.Path != "/bkt/" {
			t.Errorf("request = %s%s", r.Host, r.URL.Path)
		}
		want := map[string]string{
			"list-type": "2", "encoding-type": "url", "prefix": "dir one/", "delimiter": "/",
			"continuation-token": "tok", "max-keys": "10", "start-after": "",
		}
		for name, value := range want {
			if got := r.URL.Query().Get(name); got != value {
				t.Errorf("query %s = %q, want %q", name, got, value)
			}
		}
		io.WriteString(w, `<ListBucketResult><Name>bkt</Name><Prefix>dir+one%2F</Prefix>`+
			`<Delimiter>%2F</Delimiter><EncodingType>url</EncodingType><IsTruncated>true</IsTruncated>`+
			`<NextContinuationToken>next</NextContinuationToken>`+
			`<Contents><Key>dir+one%2Fa%2Bb+c.txt</Key><Size>3</Size></Contents>`+
			`<CommonPrefixes><Prefix>dir+one%2Fsub%2F</Prefix></CommonPrefixes></ListBucketResult>`)
	})
	cfg.Region = "eu-central-1"
	cfg.PathStyle = true

	result, err := newClient(t, cfg).ListObjects(context.Background(), "bkt", s3client.ListObjectsOptions{
		Prefix: "dir one/", Delimiter: "/", ContinuationToken: "tok", MaxKeys: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Prefix != "dir one/" || result.Delimiter != "/" || result.EncodingType != "" {
		t.Errorf("prefix %q, delimiter %q, encoding %q", result.Prefix, result.Delimiter, result.EncodingType)
	}
	if len(result.Contents) != 1 || result.Contents[0].Key != "dir one/a+b c.txt" || result.Contents[0].Size != 3 {
		t.Errorf("contents = %+v", result.Contents)
	}
	if len(result.CommonPrefixes) != 1 || result.CommonPrefixes[0].Prefix != "dir one/sub/" {
		t.Errorf("common prefixes = %+v", result.CommonPrefixes)
	}
	if !result.IsTruncated || result.NextContinuationToken != "next" {
		t.Errorf("truncated %v, next %q", result.IsTruncated, result.NextContinuationToken)
	}
}

func TestGetObject(t *testing.T) {
	cfg := newStore(t, "http://store.test", func(w http.ResponseWriter, r *http.Request) {
		checkSigned(t, r, "us-east-1")
		if r.Header.Get("Accept-Encoding") != "identity" {
			t.Errorf("Accept-Encoding = %q", r.Header.Get("Accept-Encoding"))
		}
		switch r.Host + r.URL.Path {
		case "bkt.store.test/dir/file.txt":
			w.Header().Set("Content-Disposition", `attachment; filename="report.txt"`)
			io.WriteString(w, "hello")
		default:
			w.Header().Set("X-Amz-Request-Id", "from-header")
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `<Error><Code>NoSuchKey</Code><Message>The specified key does not exist.</Message>`+
				`<Resource>/bkt/missing</Resource><RequestId>req-1</RequestId><HostId>host-1</HostId></Error>`)
		}
	})
	c := newClient(t, cfg)

	resp, err := c.GetObject(context.Background(), "bkt", "dir/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "hello" || resp.Header.Get("Content-Disposition") == "" {
		t.Errorf("body %q, headers %v", body, resp.Header)
	}

	_, err = c.GetObject(context.Background(), "bkt", "missing")
	var respErr *s3client.ResponseError
	if !errors.As(err, &respErr) {
		t.Fatalf("err = %v, want a *ResponseError", err)
	}
	want := s3client.ResponseError{
		StatusCode: http.StatusNotFound, Code: "NoSuchKey", Message: "The specified key does not exist.",
		Resource: "/bkt/missing", RequestID: "req-1", HostID: "host-1",
	}
	if *respErr != want {
		t.Errorf("err = %+v, want %+v", *respErr, want)
	}
	if !strings.Contains(err.Error(), "404") || !strings.Contains(err.Error(), "NoSuchKey") {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestPutObject(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		opts        s3client.PutObjectOptions
		wantHash    string
		wantType    string
		wantStatus  int
		wantErrCode string
	}{
		{
			name:     "hash given",
			body:     "hello",
			opts:     s3client.PutObjectOptions{ContentSHA256: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"},
			wantHash: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
			wantType: "application/octet-stream",
		},
		{
			name:     "no hash: unsigned payload",
			body:     "hello",
			opts:     s3client.PutObjectOptions{ContentType: "text/plain"},
			wantHash: "UNSIGNED-PAYLOAD",
			wantType: "text/plain",
		},
		{
			name:     "empty object",
			body:     "",
			wantHash: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
			wantType: "application/octet-stream",
		},
		{
			name:        "refused",
			body:        "hello",
			wantHash:    "UNSIGNED-PAYLOAD",
			wantType:    "application/octet-stream",
			wantStatus:  http.StatusForbidden,
			wantErrCode: "AccessDenied",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newStore(t, "http://store.test", func(w http.ResponseWriter, r *http.Request) {
				checkSigned(t, r, "us-east-1")
				body, _ := io.ReadAll(r.Body)
				if r.Method != http.MethodPut || r.Host != "bkt.store.test" || r.URL.Path != "/k" {
					t.Errorf("request = %s %s%s", r.Method, r.Host, r.URL.Path)
				}
				if string(body) != tt.body || r.ContentLength != int64(len(tt.body)) {
					t.Errorf("body %q (length %d), want %q", body, r.ContentLength, tt.body)
				}
				if got := r.Header.Get("X-Amz-Content-Sha256"); got != tt.wantHash {
					t.Errorf("X-Amz-Content-Sha256 = %q, want %q", got, tt.wantHash)
				}
				if got := r.Header.Get("Content-Type"); got != tt.wantType {
					t.Errorf("Content-Type = %q, want %q", got, tt.wantType)
				}
				if tt.wantStatus != 0 {
					w.WriteHeader(tt.wantStatus)
					io.WriteString(w, `<Error><Code>`+tt.wantErrCode+`</Code></Error>`)
				}
			})
			err := newClient(t, cfg).PutObject(context.Background(), "bkt", "k",
				strings.NewReader(tt.body), int64(len(tt.body)), tt.opts)
			var respErr *s3client.ResponseError
			switch {
			case tt.wantErrCode == "" && err != nil:
				t.Errorf("err = %v", err)
			case tt.wantErrCode != "" && (!errors.As(err, &respErr) || respErr.Code != tt.wantErrCode):
				t.Errorf("err = %v, want %s", err, tt.wantErrCode)
			}
		})
	}

	c := newClient(t, s3client.Config{Endpoint: "store.test"})
	if err := c.PutObject(context.Background(), "bkt", "k", strings.NewReader("x"), -1, s3client.PutObjectOptions{}); err == nil {
		t.Error("PutObject with an unknown size returned no error")
	}
}

func TestDeleteObject(t *testing.T) {
	cfg := newStore(t, "http://store.test", func(w http.ResponseWriter, r *http.Request) {
		checkSigned(t, r, "us-east-1")
		if r.Method != http.MethodDelete || r.Host != "bkt.store.test" || r.URL.Path != "/dir/k" {
			t.Errorf("request = %s %s%s", r.Method, r.Host, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	if err := newClient(t, cfg).DeleteObject(context.Background(), "bkt", "dir/k"); err != nil {
		t.Fatal(err)
	}
}

// TestBucketRegion: with UseRegion, the region of a bucket is asked for once,
// signed for the configured region, and then used in the host name and the
// signature of every request to that bucket.
func TestBucketRegion(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		header     string
		body       string
		wantRegion string
	}{
		{
			name:       "refused, region in the error document",
			status:     http.StatusBadRequest,
			body:       `<Error><Code>AuthorizationHeaderMalformed</Code><Region>eu-west-2</Region></Error>`,
			wantRegion: "eu-west-2",
		},
		{
			name:       "refused, region in the header",
			status:     http.StatusMovedPermanently,
			header:     "ap-south-1",
			wantRegion: "ap-south-1",
		},
		{
			name:       "location constraint",
			status:     http.StatusOK,
			body:       `<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">eu-central-1</LocationConstraint>`,
			wantRegion: "eu-central-1",
		},
		{
			name:       "empty location constraint: us-east-1",
			status:     http.StatusOK,
			body:       `<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/"/>`,
			wantRegion: "us-east-1",
		},
		{
			name:       "EU: eu-west-1",
			status:     http.StatusOK,
			body:       `<LocationConstraint>EU</LocationConstraint>`,
			wantRegion: "eu-west-1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lookups atomic.Int32
			cfg := newStore(t, "http://s3.example.test", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RawQuery == "location" {
					lookups.Add(1)
					checkSigned(t, r, "us-west-1")
					if r.Host != "bkt.s3.us-west-1.example.test" {
						t.Errorf("location asked of %s", r.Host)
					}
					if tt.header != "" {
						w.Header().Set("X-Amz-Bucket-Region", tt.header)
					}
					w.WriteHeader(tt.status)
					io.WriteString(w, tt.body)

					return
				}
				checkSigned(t, r, tt.wantRegion)
				if want := "bkt.s3." + tt.wantRegion + ".example.test"; r.Host != want {
					t.Errorf("host = %s, want %s", r.Host, want)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			cfg.Region = "us-west-1"
			cfg.UseRegion = true
			c := newClient(t, cfg)

			for range 2 {
				if err := c.DeleteObject(context.Background(), "bkt", "k"); err != nil {
					t.Fatal(err)
				}
			}
			region, err := c.BucketRegion(context.Background(), "bkt")
			if err != nil || region != tt.wantRegion {
				t.Errorf("BucketRegion = %q, %v; want %q", region, err, tt.wantRegion)
			}
			if n := lookups.Load(); n != 1 {
				t.Errorf("region asked for %d times, want 1", n)
			}
		})
	}
}

func TestBucketRegionFailure(t *testing.T) {
	cfg := newStore(t, "http://s3.example.test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		io.WriteString(w, `<Error><Code>AccessDenied</Code></Error>`)
	})
	cfg.UseRegion = true
	_, err := newClient(t, cfg).ListObjects(context.Background(), "bkt", s3client.ListObjectsOptions{})
	var respErr *s3client.ResponseError
	if !errors.As(err, &respErr) || respErr.Code != "AccessDenied" {
		t.Errorf("err = %v, want AccessDenied", err)
	}
}

func TestBucketRegionWithoutUseRegion(t *testing.T) {
	c := newClient(t, s3client.Config{Endpoint: "store.test", Region: "eu-north-1"})
	region, err := c.BucketRegion(context.Background(), "bkt")
	if err != nil || region != "eu-north-1" {
		t.Errorf("BucketRegion = %q, %v", region, err)
	}
}
