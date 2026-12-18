package publish

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// Object is one remote object under the site prefix.
type Object struct {
	Key  string // relative to the site prefix
	Size int64
	ETag string
}

// Client is the subset of OSS we need; it keeps the SDK at one boundary.
type Client interface {
	List(prefix string) ([]Object, error)
	Put(key string, r io.Reader, size int64, contentType string) error
	Delete(key string) error
}

// CacheControl is applied to every object: correct after every deploy, cheap
// because unchanged objects are skipped and 304s carry no body.
const CacheControl = "public, no-cache"

// OSSClient implements Client on top of the official SDK.
type OSSClient struct {
	bucket *oss.Bucket
	prefix string // normalized, trailing slash
}

// NewOSSClient builds a client for endpoint + bucket, scoped to prefix.
func NewOSSClient(endpoint, ak, sk, stsToken, bucketName, prefix string) (*OSSClient, error) {
	opts := []oss.ClientOption{}
	if stsToken != "" {
		opts = append(opts, oss.SecurityToken(stsToken))
	}
	raw, err := oss.New(endpoint, ak, sk, opts...)
	if err != nil {
		return nil, fmt.Errorf("init oss client: %w", err)
	}
	b, err := raw.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("open bucket %q: %w", bucketName, err)
	}
	return &OSSClient{bucket: b, prefix: prefix}, nil
}

// List returns every object under prefix, paginated. Keys are returned
// relative to prefix; directory markers are dropped.
func (c *OSSClient) List(prefix string) ([]Object, error) {
	marker := ""
	var out []Object
	for {
		res, err := c.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(1000))
		if err != nil {
			return nil, err
		}
		for _, o := range res.Objects {
			key := strings.TrimPrefix(o.Key, prefix)
			if key == "" || strings.HasSuffix(key, "/") {
				continue
			}
			out = append(out, Object{Key: key, Size: o.Size, ETag: o.ETag})
		}
		if !res.IsTruncated {
			return out, nil
		}
		marker = res.NextMarker
		if marker == "" {
			return out, nil
		}
	}
}

// key joins the site prefix with a path relative to it.
func (c *OSSClient) key(rel string) string { return c.prefix + rel }

// Put uploads one object with its Content-Type and the site Cache-Control.
func (c *OSSClient) Put(key string, r io.Reader, size int64, contentType string) error {
	return c.bucket.PutObject(c.key(key),
		r,
		oss.ContentType(contentType),
		oss.CacheControl(CacheControl),
		oss.ContentLength(size),
	)
}

// Delete removes one object.
func (c *OSSClient) Delete(key string) error {
	return c.bucket.DeleteObject(c.key(key))
}

// ExitCode classifies an error into the CLI exit codes from the spec:
// 3 auth/permission, 4 network, 1 anything else, 0 when err is nil.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var se *oss.ServiceError
	if errors.As(err, &se) {
		switch se.Code {
		case "AccessDenied", "InvalidAccessKeyId", "SignatureDoesNotMatch", "InvalidAccessKeySecret":
			return 3
		case "NoSuchBucket", "InvalidBucketName":
			return 2
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return 4
	}
	return 1
}
