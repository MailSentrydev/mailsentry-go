# mailsentry-go

Official Go SDK for the [MailSentry](https://mailsentry.dev) email validation API.

## Requirements

- Go 1.21+
- Zero external dependencies

## Install

```bash
go get github.com/mailsentry/mailsentry-go
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	mailsentry "github.com/mailsentry/mailsentry-go"
)

func main() {
	client := mailsentry.NewClient("ms_live_your_api_key")

	result, err := client.Verify(context.Background(), "user@example.com")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Email: %s\n", result.Email)
	fmt.Printf("Score: %.0f\n", result.Score)
	fmt.Printf("Verdict: %s\n", result.Verdict)
}
```

## Usage

### Create a client

```go
// Default configuration
client := mailsentry.NewClient("ms_live_your_api_key")

// With options
client := mailsentry.NewClient("ms_live_your_api_key",
	mailsentry.WithBaseURL("https://custom.api.url"),
	mailsentry.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}),
)
```

### Verify a single email

```go
result, err := client.Verify(ctx, "user@example.com")
if err != nil {
	log.Fatal(err)
}

fmt.Printf("Verdict: %s (score: %.0f)\n", result.Verdict, result.Score)
fmt.Printf("Disposable: %v\n", result.Checks.Disposable.IsDisposable)
fmt.Printf("MX valid: %v\n", result.Checks.MXRecords.Valid)

if result.Checks.Typo.HasTypo && result.Checks.Typo.Suggestion != nil {
	fmt.Printf("Did you mean: %s?\n", *result.Checks.Typo.Suggestion)
}
```

### Bulk verify emails

```go
emails := []string{"alice@example.com", "bob@test.com", "bad@disposable.xyz"}

job, err := client.BulkVerify(ctx, emails)
if err != nil {
	log.Fatal(err)
}

fmt.Printf("Job ID: %s, Status: %s\n", job.ID, job.Status)
```

### Get bulk job results

```go
job, err := client.GetBulkJob(ctx, "job_abc123")
if err != nil {
	log.Fatal(err)
}

for _, r := range job.Results {
	fmt.Printf("%s — %s (%.0f)\n", r.Email, r.Verdict, r.Score)
}
```

### List bulk jobs

```go
jobs, err := client.ListBulkJobs(ctx)
if err != nil {
	log.Fatal(err)
}

for _, j := range jobs {
	fmt.Printf("%s — %s (%d emails)\n", j.ID, j.Status, j.TotalEmails)
}
```

### Error handling

The SDK returns `*mailsentry.Error` for API errors, which includes the HTTP status code and error message.

```go
result, err := client.Verify(ctx, "user@example.com")
if err != nil {
	var apiErr *mailsentry.Error
	if errors.As(err, &apiErr) {
		fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
	} else {
		fmt.Printf("Network error: %v\n", err)
	}
	return
}
```

## API reference

| Method | Description |
|---|---|
| `Verify(ctx, email)` | Validate a single email address |
| `BulkVerify(ctx, emails)` | Submit a batch for validation |
| `GetBulkJob(ctx, id)` | Get bulk job details and results |
| `ListBulkJobs(ctx)` | List recent bulk jobs (up to 20) |

## Types

- `ValidationResult` — Full single-email validation response with all 8 check layers
- `BulkJob` — Bulk verification job with status and results
- `BulkResult` — Individual email result within a bulk job
- `Checks` — All validation check results (syntax, MX, disposable, role-based, free provider, typo, SMTP, gibberish, spam trap, domain age, abuse)
- `Error` — API error with HTTP status code and message

## Links

- [Documentation](https://mailsentry.dev/docs)
- [API Reference](https://mailsentry.dev/docs)
- [Sign up](https://mailsentry.dev/signup) — Free plan with 1,000 checks/mo
