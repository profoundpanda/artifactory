package backup

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// S3 talks to any S3-compatible object store (AWS S3, Cloudflare R2, MinIO,
// Google Cloud Storage's interoperability API, Backblaze B2) with SigV4.
type S3 struct {
	Endpoint  string
	Region    string
	Bucket    string
	Prefix    string
	AccessKey string
	SecretKey string
	PathStyle bool
	HTTP      *http.Client
}

func (s *S3) client() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return &http.Client{Timeout: 10 * time.Minute}
}

func (s *S3) region() string {
	if s.Region == "" {
		return "us-east-1"
	}
	return s.Region
}

func (s *S3) objectURL(key string) (*url.URL, error) {
	endpoint := s.Endpoint
	if endpoint == "" {
		endpoint = "https://s3." + s.region() + ".amazonaws.com"
	}
	u, err := url.Parse(strings.TrimSuffix(endpoint, "/"))
	if err != nil {
		return nil, err
	}
	full := strings.TrimPrefix(strings.Trim(s.Prefix, "/")+"/"+key, "/")
	if s.PathStyle {
		u.Path = "/" + s.Bucket + "/" + full
	} else {
		u.Host = s.Bucket + "." + u.Host
		u.Path = "/" + full
	}
	return u, nil
}

func (s *S3) do(ctx context.Context, method string, u *url.URL, body io.ReadSeeker, size int64) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		reader = body
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
	}
	s.sign(req, time.Now().UTC())
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		resp.Body.Close()
		return nil, fmt.Errorf("%s %s: %s: %s", method, u.Path, resp.Status, strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

func (s *S3) Put(ctx context.Context, key string, r io.ReadSeeker, size int64) error {
	u, err := s.objectURL(key)
	if err != nil {
		return err
	}
	resp, err := s.do(ctx, http.MethodPut, u, r, size)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (s *S3) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	u, err := s.objectURL(key)
	if err != nil {
		return nil, err
	}
	resp, err := s.do(ctx, http.MethodGet, u, nil, 0)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (s *S3) Exists(ctx context.Context, key string) (bool, error) {
	u, err := s.objectURL(key)
	if err != nil {
		return false, err
	}
	resp, err := s.do(ctx, http.MethodHead, u, nil, 0)
	if err == ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	resp.Body.Close()
	return true, nil
}

func (s *S3) Delete(ctx context.Context, key string) error {
	u, err := s.objectURL(key)
	if err != nil {
		return err
	}
	resp, err := s.do(ctx, http.MethodDelete, u, nil, 0)
	if err == ErrNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (s *S3) List(ctx context.Context, prefix string) ([]string, error) {
	base := strings.Trim(s.Prefix, "/")
	full := strings.TrimPrefix(base+"/"+prefix, "/")
	var out []string
	token := ""
	for {
		u, err := s.objectURL("")
		if err != nil {
			return nil, err
		}
		if s.PathStyle {
			u.Path = "/" + s.Bucket + "/"
		} else {
			u.Path = "/"
		}
		q := url.Values{"list-type": {"2"}, "prefix": {full}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		u.RawQuery = q.Encode()
		resp, err := s.do(ctx, http.MethodGet, u, nil, 0)
		if err != nil {
			return nil, err
		}
		var page struct {
			Contents []struct {
				Key string `xml:"Key"`
			} `xml:"Contents"`
			IsTruncated           bool   `xml:"IsTruncated"`
			NextContinuationToken string `xml:"NextContinuationToken"`
		}
		err = xml.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		for _, c := range page.Contents {
			out = append(out, strings.TrimPrefix(strings.TrimPrefix(c.Key, base), "/"))
		}
		if !page.IsTruncated {
			return out, nil
		}
		token = page.NextContinuationToken
	}
}

// sign adds AWS Signature Version 4 headers. Unless the caller set
// x-amz-content-sha256, bodies are sent unsigned, which S3-compatible
// services accept over HTTPS.
func (s *S3) sign(req *http.Request, now time.Time) {
	amzDate := now.Format("20060102T150405Z")
	day := now.Format("20060102")
	if req.Header.Get("x-amz-content-sha256") == "" {
		req.Header.Set("x-amz-content-sha256", "UNSIGNED-PAYLOAD")
	}
	req.Header.Set("x-amz-date", amzDate)

	headers := map[string]string{"host": req.URL.Host}
	for name, values := range req.Header {
		n := strings.ToLower(name)
		if strings.HasPrefix(n, "x-amz-") || n == "range" || n == "content-type" || n == "content-md5" {
			headers[n] = strings.TrimSpace(strings.Join(values, ","))
		}
	}
	names := make([]string, 0, len(headers))
	for n := range headers {
		names = append(names, n)
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, n := range names {
		canonHeaders.WriteString(n + ":" + headers[n] + "\n")
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{req.Method, encodePath(req.URL.Path), canonicalQuery(req.URL.Query()), canonHeaders.String(), signed, headers["x-amz-content-sha256"]}, "\n")
	scope := day + "/" + s.region() + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hexSHA256(canonical)
	key := hmacSHA256([]byte("AWS4"+s.SecretKey), day)
	key = hmacSHA256(key, s.region())
	key = hmacSHA256(key, "s3")
	key = hmacSHA256(key, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(key, toSign))
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", s.AccessKey, scope, signed, sig))
}

func encodePath(p string) string {
	segs := strings.Split(p, "/")
	for i, seg := range segs {
		segs[i] = awsEscape(seg)
	}
	return strings.Join(segs, "/")
}

func canonicalQuery(q url.Values) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		for _, v := range q[k] {
			parts = append(parts, awsEscape(k)+"="+awsEscape(v))
		}
	}
	return strings.Join(parts, "&")
}

func awsEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || ('0' <= c && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func hexSHA256(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}
