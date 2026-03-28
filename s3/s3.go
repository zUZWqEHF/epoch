// Package s3 implements an S3-compatible object storage client.
//
// Works with AWS S3, GCS (HMAC keys), MinIO, and other S3-compatible stores.
package s3

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// ErrNotFound is returned when a key does not exist.
var ErrNotFound = fmt.Errorf("not found")

// Config holds S3-compatible storage configuration.
type Config struct {
	Endpoint  string // e.g. "storage.googleapis.com"
	AccessKey string
	SecretKey string
	Bucket    string
	Prefix    string // key prefix, e.g. "epoch/"
	Region    string
	UseSSL    bool
}

// Client is an S3-compatible object storage client.
type Client struct {
	mc     *minio.Client
	bucket string
	prefix string
}

// New creates a new S3 client.
func New(cfg *Config) *Client {
	endpoint := cfg.Endpoint
	if endpoint == "" {
		endpoint = "storage.googleapis.com"
	}
	endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "https://"), "http://")

	mc, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV2(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		log.Fatalf("s3: create client: %v", err)
	}
	return &Client{mc: mc, bucket: cfg.Bucket, prefix: cfg.Prefix}
}

func (c *Client) fullKey(key string) string {
	return c.prefix + key
}

// Put uploads data from a seekable reader.
func (c *Client) Put(ctx context.Context, key string, body io.ReadSeeker, size int64) error {
	_, err := c.mc.PutObject(ctx, c.bucket, c.fullKey(key), body, size, minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})
	return err
}

// PutStream uploads data from a non-seekable reader.
func (c *Client) PutStream(ctx context.Context, key string, body io.Reader, size int64) error {
	_, err := c.mc.PutObject(ctx, c.bucket, c.fullKey(key), body, size, minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})
	return err
}

// PutLargeFile uploads a file with automatic multipart for large files.
func (c *Client) PutLargeFile(ctx context.Context, key string, filePath string) error {
	_, err := c.mc.FPutObject(ctx, c.bucket, c.fullKey(key), filePath, minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})
	return err
}

// Get downloads data. Caller must close the returned ReadCloser.
func (c *Client) Get(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	obj, err := c.mc.GetObject(ctx, c.bucket, c.fullKey(key), minio.GetObjectOptions{})
	if err != nil {
		return nil, 0, mapError(err)
	}
	info, err := obj.Stat()
	if err != nil {
		obj.Close()
		return nil, 0, mapError(err)
	}
	return obj, info.Size, nil
}

// Head checks if a key exists and returns its size.
func (c *Client) Head(ctx context.Context, key string) (int64, error) {
	info, err := c.mc.StatObject(ctx, c.bucket, c.fullKey(key), minio.StatObjectOptions{})
	if err != nil {
		return 0, mapError(err)
	}
	return info.Size, nil
}

// Delete removes a key.
func (c *Client) Delete(ctx context.Context, key string) error {
	return c.mc.RemoveObject(ctx, c.bucket, c.fullKey(key), minio.RemoveObjectOptions{})
}

// List returns keys matching a prefix.
func (c *Client) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string
	fullPrefix := c.fullKey(prefix)
	stripPrefix := c.fullKey("")

	for obj := range c.mc.ListObjects(ctx, c.bucket, minio.ListObjectsOptions{
		Prefix:    fullPrefix,
		Recursive: true,
	}) {
		if obj.Err != nil {
			return nil, obj.Err
		}
		key := strings.TrimPrefix(obj.Key, stripPrefix)
		if key != "" {
			keys = append(keys, key)
		}
	}
	return keys, nil
}

// Exists checks if a key exists.
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	_, err := c.Head(ctx, key)
	if err == ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func mapError(err error) error {
	resp := minio.ToErrorResponse(err)
	if resp.StatusCode == 404 || resp.Code == "NoSuchKey" || resp.Code == "NotFound" {
		return ErrNotFound
	}
	return err
}
