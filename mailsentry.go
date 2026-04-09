// Package mailsentry provides a Go client for the MailSentry email validation API.
//
// Create a client with NewClient and call Verify, BulkVerify, GetBulkJob, or
// ListBulkJobs to interact with the API. An API key is required for all requests.
//
//	client := mailsentry.NewClient("ms_live_abc123")
//	result, err := client.Verify(ctx, "user@example.com")
package mailsentry

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	// DefaultBaseURL is the default MailSentry API base URL.
	DefaultBaseURL = "https://mailsentry.dev"

	headerAPIKey     = "X-API-Key"
	headerContentType = "Content-Type"
	contentTypeJSON  = "application/json"
)

// Error represents an API error returned by MailSentry.
type Error struct {
	// StatusCode is the HTTP status code of the response.
	StatusCode int
	// Message is the error message from the API.
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	return fmt.Sprintf("mailsentry: %d %s", e.StatusCode, e.Message)
}

// Client is a MailSentry API client. Use NewClient to create one.
type Client struct {
	// APIKey is the API key used for authentication.
	APIKey string
	// BaseURL is the base URL of the MailSentry API.
	BaseURL string
	// HTTPClient is the underlying HTTP client used for requests.
	HTTPClient *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets a custom base URL for the API.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.BaseURL = strings.TrimRight(url, "/")
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.HTTPClient = hc
	}
}

// NewClient creates a new MailSentry client with the given API key and options.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		APIKey:     apiKey,
		BaseURL:    DefaultBaseURL,
		HTTPClient: http.DefaultClient,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Verify validates a single email address and returns the full validation result.
func (c *Client) Verify(ctx context.Context, email string) (*ValidationResult, error) {
	body := verifyRequest{Email: email}
	var result ValidationResult
	if err := c.do(ctx, http.MethodPost, "/api/v1/verify", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// BulkVerify submits a batch of email addresses for validation and returns the job.
// Batch size limits depend on your plan (free: 100, starter: 500, pro: 1000,
// business: 5000, enterprise: 10000).
func (c *Client) BulkVerify(ctx context.Context, emails []string) (*BulkJob, error) {
	body := bulkVerifyRequest{Emails: emails}
	var job BulkJob
	if err := c.do(ctx, http.MethodPost, "/api/v1/bulk", body, &job); err != nil {
		return nil, err
	}
	return &job, nil
}

// GetBulkJob retrieves the details and results of a bulk validation job by ID.
func (c *Client) GetBulkJob(ctx context.Context, id string) (*BulkJob, error) {
	var job BulkJob
	if err := c.do(ctx, http.MethodGet, "/api/v1/bulk/"+id, nil, &job); err != nil {
		return nil, err
	}
	return &job, nil
}

// ListBulkJobs returns up to 20 recent bulk validation jobs.
func (c *Client) ListBulkJobs(ctx context.Context) ([]BulkJob, error) {
	var resp bulkListResponse
	if err := c.do(ctx, http.MethodGet, "/api/v1/bulk", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Jobs, nil
}

// do performs an HTTP request against the MailSentry API and decodes the response
// into dst. If the API returns a non-2xx status, an *Error is returned.
func (c *Client) do(ctx context.Context, method, path string, reqBody any, dst any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("mailsentry: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("mailsentry: failed to create request: %w", err)
	}

	req.Header.Set(headerAPIKey, c.APIKey)
	if reqBody != nil {
		req.Header.Set(headerContentType, contentTypeJSON)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("mailsentry: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("mailsentry: failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr errorResponse
		if json.Unmarshal(respBody, &apiErr) == nil && apiErr.Error != "" {
			return &Error{StatusCode: resp.StatusCode, Message: apiErr.Error}
		}
		return &Error{StatusCode: resp.StatusCode, Message: http.StatusText(resp.StatusCode)}
	}

	if dst != nil {
		if err := json.Unmarshal(respBody, dst); err != nil {
			return fmt.Errorf("mailsentry: failed to decode response: %w", err)
		}
	}

	return nil
}
