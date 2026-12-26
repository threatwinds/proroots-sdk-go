package proroots

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// APIContract is the Proroots server API contract version this SDK targets.
const APIContract = 1

const (
	// DefaultBaseURL is the default local Proroots server address.
	DefaultBaseURL       = "http://127.0.0.1:8080"
	defaultCallTimeout   = 30 * time.Second
	defaultUploadTimeout = 5 * time.Minute
	maxJSONResponseBytes = 16 << 20
	wsReadLimit          = 8 << 20
)

// ErrNotFound is returned when the Proroots server answers HTTP 404.
var ErrNotFound = errors.New("proroots: not found")

// APIError represents an HTTP error returned by the Proroots server.
type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("proroots: %s %s: %d %s", e.Method, e.Path, e.StatusCode, e.Body)
	}
	return fmt.Sprintf("proroots: %s %s: HTTP %d", e.Method, e.Path, e.StatusCode)
}

// Is enables errors.Is(err, ErrNotFound) for 404 responses.
func (e *APIError) Is(target error) bool {
	return target == ErrNotFound && e.StatusCode == http.StatusNotFound
}

// Options configures a Client.
type Options struct {
	// BaseURL of the Proroots server (defaults to PROROOTS_URL, live runtime.json discovery, or http://127.0.0.1:8080).
	BaseURL string
	// AuthToken is the optional bearer token (defaults to PROROOTS_AUTH_TOKEN or PROROOTS_API_KEY).
	AuthToken string
	// ConfigDir overrides PROROOTS_CONFIG_DIR when discovering a local runtime.json listener.
	ConfigDir string
	// HTTPClient overrides the underlying HTTP client (optional).
	HTTPClient *http.Client
	// CallTimeout bounds ordinary JSON API requests (default 30s).
	CallTimeout time.Duration
	// UploadTimeout bounds multipart attachment uploads (default 5m).
	UploadTimeout time.Duration
}

// Client is a thin, thread-safe client for a running Proroots server.
type Client struct {
	baseURL       string
	authToken     string
	httpClient    *http.Client
	callTimeout   time.Duration
	uploadTimeout time.Duration
}

// NewClient constructs a Proroots client from Options (falling back to
// PROROOTS_URL, live local runtime.json discovery, DefaultBaseURL, and
// PROROOTS_AUTH_TOKEN / PROROOTS_API_KEY environment variables).
func NewClient(opts Options) *Client {
	base := strings.TrimSpace(opts.BaseURL)
	if base == "" {
		base = strings.TrimSpace(os.Getenv("PROROOTS_URL"))
	}
	if base == "" {
		base = DiscoverRuntimeURL(opts.ConfigDir)
	}
	if base == "" {
		base = DefaultBaseURL
	}
	token := strings.TrimSpace(opts.AuthToken)
	if token == "" {
		token = strings.TrimSpace(os.Getenv("PROROOTS_AUTH_TOKEN"))
	}
	if token == "" {
		token = strings.TrimSpace(os.Getenv("PROROOTS_API_KEY"))
	}
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	callTimeout := opts.CallTimeout
	if callTimeout <= 0 {
		callTimeout = defaultCallTimeout
	}
	uploadTimeout := opts.UploadTimeout
	if uploadTimeout <= 0 {
		uploadTimeout = defaultUploadTimeout
	}
	return &Client{
		baseURL:       strings.TrimRight(base, "/"),
		authToken:     token,
		httpClient:    hc,
		callTimeout:   callTimeout,
		uploadTimeout: uploadTimeout,
	}
}

// BaseURL returns the normalized base URL configured on the client.
func (c *Client) BaseURL() string { return c.baseURL }

// checkTransportSecurity refuses sending a bearer token over cleartext HTTP/WS
// to any non-loopback host.
func (c *Client) checkTransportSecurity() error {
	if c.authToken == "" {
		return nil
	}
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return fmt.Errorf("proroots: invalid base URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme == "https" || scheme == "wss" {
		return nil
	}
	host := strings.ToLower(strings.Trim(u.Hostname(), "[]"))
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("proroots: refusing to transmit auth token over cleartext %s:// to non-loopback host %q; use https://", scheme, host)
}

func escapeSegment(seg string) (string, error) {
	if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, "/\\?#\r\n\x00") {
		return "", fmt.Errorf("proroots: invalid identifier %q", seg)
	}
	for i := 0; i < len(seg); i++ {
		if seg[i] < 0x20 || seg[i] == 0x7f {
			return "", fmt.Errorf("proroots: invalid identifier %q", seg)
		}
	}
	return url.PathEscape(seg), nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body, out any) error {
	var rawBody []byte
	var contentType string
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("proroots: encode request: %w", err)
		}
		rawBody = b
		contentType = "application/json"
	}
	return c.doRaw(ctx, method, path, rawBody, contentType, nil, out)
}

func (c *Client) doRaw(ctx context.Context, method, path string, body []byte, contentType string, headers map[string]string, out any) error {
	if err := c.checkTransportSecurity(); err != nil {
		return err
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.callTimeout)
		defer cancel()
	}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("proroots: build request: %w", err)
	}
	if c.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.authToken)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("proroots: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &APIError{
			Method:     method,
			Path:       path,
			StatusCode: resp.StatusCode,
			Body:       strings.TrimSpace(string(detail)),
		}
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJSONResponseBytes)).Decode(out); err != nil {
		return fmt.Errorf("proroots: %s %s: decode response: %w", method, path, err)
	}
	return nil
}

// CheckContract verifies the server is reachable and agrees on APIContract.
func (c *Client) CheckContract(ctx context.Context) (ServerConfig, error) {
	cfg, err := c.GetConfig(ctx)
	if err != nil {
		return ServerConfig{}, err
	}
	if cfg.APIContract != APIContract {
		return cfg, fmt.Errorf("proroots: SDK expects API contract %d, server reports %d (version %s)", APIContract, cfg.APIContract, cfg.Version)
	}
	return cfg, nil
}
