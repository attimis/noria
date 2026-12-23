# noria

Go types and helpers for working with data stores, from Attimis. Named after the
waterwheel that lifts water in buckets.

The code is taken from Attimis' own services. The module has no dependencies
outside the Go standard library.

## Packages

| Package | Contents |
|---|---|
| `unstructured/authtypes` | Named types for credentials, signatures and payload hashes |
| `unstructured/s3types` | Named types for buckets, keys, regions, entity tags |
| `unstructured/errs` | Error type, error wrapping that names the caller, request id |
| `unstructured/s3xml` | The XML documents returned by the S3 list operations |
| `unstructured/amz` | AWS service names and the request date format |
| `unstructured/urlutils` | URI encoding as AWS canonical requests need it |
| `unstructured/sigv4` | AWS Signature Version 4 signing of HTTP requests |
| `unstructured/header` | Typed HTTP header names and helpers used by the signing code |
| `unstructured/iowrap` | Wrappers around `io.ReadCloser`: read from one object, close another |
| `unstructured/s3client` | A small S3 client: list buckets and objects, get, put and delete objects |

## Example

```go
c, err := s3client.New(s3client.Config{
	Endpoint:  "https://s3.amazonaws.com",
	AccessKey: "AKIAIOSFODNN7EXAMPLE",
	SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	Region:    "us-east-1",
})
if err != nil {
	return err
}

list, err := c.ListObjects(ctx, "examplebucket", s3client.ListObjectsOptions{Prefix: "photos/", Delimiter: "/"})
if err != nil {
	return err
}
for _, o := range list.Contents {
	fmt.Println(o.Key, o.Size)
}

resp, err := c.GetObject(ctx, "examplebucket", "photos/cat.jpg")
if err != nil {
	var respErr *s3client.ResponseError
	if errors.As(err, &respErr) && respErr.Code == "NoSuchKey" {
		// not there
	}
	return err
}
defer resp.Body.Close()
```

A status other than 2xx comes back as a `*s3client.ResponseError`, with the
code and message of the store's error document.

### Signing a request yourself

```go
req, _ := http.NewRequest(http.MethodGet, "https://examplebucket.s3.amazonaws.com/?list-type=2", nil)

// The date and the payload hash are part of the signature: set them first.
header.Set(req.Header, header.HXAmzDate, header.Value(amz.GetDate(time.Now())))
header.Set(req.Header, header.HXAmzContentSHA256, authtypes.ContentSha256Empty)

secretKey := authtypes.SecretKey("wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY")
getDateKey := func(a *authtypes.Authorization, _ errs.RequestID) (authtypes.DateKey, error) {
	sc, err := sigv4.SplitScope(a.Scope)
	if err != nil {
		return nil, err
	}

	return sigv4.CalculateDateKey(secretKey, sc.Date)
}

_, err := sigv4.SignHTTPRequestV4(req, amz.S3, s3types.DefaultRegion, "AKIAIOSFODNN7EXAMPLE", getDateKey)
if err != nil {
	return err
}

resp, err := http.DefaultClient.Do(req)
if err != nil {
	return err
}
defer resp.Body.Close()

var result s3xml.ListBucketResultXML
err = xml.NewDecoder(resp.Body).Decode(&result)
```

## Plugins

The network plugin protocol and its examples are in the plugin SDK,
`github.com/attimis/plugin-sdk` (package `go/obplugin`).

## License

Licensed under the Apache License 2.0 ([LICENSE](LICENSE)) or, at your option,
the Apache License 2.0 with LLVM Exceptions ([LICENSE-LLVM-exception](LICENSE-LLVM-exception)).

SPDX-License-Identifier: `Apache-2.0 OR Apache-2.0 WITH LLVM-exception`
