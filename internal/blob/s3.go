package blob

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// ErrNotFound is returned when the object does not exist.
var ErrNotFound = errors.New("objek tidak ditemukan")

// S3 is a minimal SigV4 client for S3-compatible storage (AWS S3, Cloudflare R2,
// MinIO). Only Put/Get/Delete are needed, so no SDK dependency is pulled in.
type S3 struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
	Client    *http.Client
}

func (s *S3) client() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func (s *S3) objectURL(key string) (string, string, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(s.Endpoint), "/")
	if endpoint == "" || s.Bucket == "" {
		return "", "", errors.New("object storage belum dikonfigurasi")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", "", fmt.Errorf("endpoint object storage tidak valid")
	}
	escapedKey := strings.Join(escapeSegments(strings.Split(strings.TrimLeft(key, "/"), "/")), "/")
	path := "/" + url.PathEscape(s.Bucket) + "/" + escapedKey
	parsed.Path = strings.TrimRight(parsed.Path, "/") + path
	parsed.RawQuery = ""
	canonicalURI := parsed.EscapedPath()
	return parsed.String(), canonicalURI, nil
}

func escapeSegments(segments []string) []string {
	out := make([]string, len(segments))
	for i, segment := range segments {
		out[i] = url.PathEscape(segment)
	}
	return out
}

func hmacSHA256(key []byte, value string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}

func (s *S3) sign(request *http.Request, payloadHash, canonicalURI string, now time.Time) {
	date := now.UTC().Format("20060102")
	amzDate := now.UTC().Format("20060102T150405Z")
	request.Header.Set("x-amz-content-sha256", payloadHash)
	request.Header.Set("x-amz-date", amzDate)

	headers := map[string]string{
		"host":                 request.URL.Host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	if contentType := request.Header.Get("Content-Type"); contentType != "" {
		headers["content-type"] = contentType
	}
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	var canonicalHeaders strings.Builder
	for _, name := range names {
		canonicalHeaders.WriteString(name + ":" + strings.TrimSpace(headers[name]) + "\n")
	}
	signedHeaders := strings.Join(names, ";")
	canonicalRequest := strings.Join([]string{
		request.Method,
		canonicalURI,
		request.URL.RawQuery,
		canonicalHeaders.String(),
		signedHeaders,
		payloadHash,
	}, "\n")
	scope := date + "/" + s.Region + "/s3/aws4_request"
	canonicalHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(canonicalHash[:])

	key := hmacSHA256([]byte("AWS4"+s.SecretKey), date)
	key = hmacSHA256(key, s.Region)
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(key, stringToSign))
	request.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+s.AccessKey+"/"+scope+
		", SignedHeaders="+signedHeaders+", Signature="+signature)
}

func (s *S3) Put(ctx context.Context, key, contentType string, data []byte) error {
	target, canonicalURI, err := s.objectURL(key)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(data))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", contentType)
	sum := sha256.Sum256(data)
	s.sign(request, hex.EncodeToString(sum[:]), canonicalURI, time.Now())
	response, err := s.client().Do(request)
	if err != nil {
		return fmt.Errorf("unggah objek: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return fmt.Errorf("unggah objek: status %d %s", response.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func (s *S3) Get(ctx context.Context, key string) ([]byte, error) {
	target, canonicalURI, err := s.objectURL(key)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	empty := sha256.Sum256(nil)
	s.sign(request, hex.EncodeToString(empty[:]), canonicalURI, time.Now())
	response, err := s.client().Do(request)
	if err != nil {
		return nil, fmt.Errorf("ambil objek: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("ambil objek: status %d", response.StatusCode)
	}
	return io.ReadAll(response.Body)
}

func (s *S3) Delete(ctx context.Context, key string) error {
	target, canonicalURI, err := s.objectURL(key)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, target, nil)
	if err != nil {
		return err
	}
	empty := sha256.Sum256(nil)
	s.sign(request, hex.EncodeToString(empty[:]), canonicalURI, time.Now())
	response, err := s.client().Do(request)
	if err != nil {
		return fmt.Errorf("hapus objek: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("hapus objek: status %d", response.StatusCode)
	}
	return nil
}
