package mailsentry

// ValidationResult represents the full response from a single email verification.
type ValidationResult struct {
	Email             string  `json:"email"`
	Score             float64 `json:"score"`
	Verdict           string  `json:"verdict"`
	Recommendation    string  `json:"recommendation"`
	VerificationLevel string  `json:"verification_level"`
	Warning           *string `json:"warning"`
	Checks            Checks  `json:"checks"`
	ResponseTimeMs    float64 `json:"response_time_ms"`
}

// Checks contains the results of all validation layers.
type Checks struct {
	Syntax       SyntaxCheck       `json:"syntax"`
	MXRecords    MXRecordsCheck    `json:"mx_records"`
	Disposable   DisposableCheck   `json:"disposable"`
	RoleBased    RoleBasedCheck    `json:"role_based"`
	FreeProvider FreeProviderCheck `json:"free_provider"`
	Typo         TypoCheck         `json:"typo"`
	SMTP         SMTPCheck         `json:"smtp"`
	Gibberish    GibberishCheck    `json:"gibberish"`
	SpamTrap     SpamTrapCheck     `json:"spam_trap"`
	DomainAge    DomainAgeCheck    `json:"domain_age"`
	Abuse        AbuseCheck        `json:"abuse"`
}

// SyntaxCheck indicates whether the email address has valid syntax.
type SyntaxCheck struct {
	Valid bool `json:"valid"`
}

// MXRecordsCheck indicates whether the domain has valid MX records.
type MXRecordsCheck struct {
	Valid   bool     `json:"valid"`
	Records []string `json:"records"`
}

// DisposableCheck indicates whether the email uses a disposable provider.
type DisposableCheck struct {
	IsDisposable bool `json:"is_disposable"`
}

// RoleBasedCheck indicates whether the email is a role-based address (e.g., info@, admin@).
type RoleBasedCheck struct {
	IsRoleBased bool `json:"is_role_based"`
}

// FreeProviderCheck indicates whether the email uses a free provider (e.g., Gmail, Yahoo).
type FreeProviderCheck struct {
	IsFree bool    `json:"is_free"`
	Name   *string `json:"name"`
}

// TypoCheck indicates whether the email domain appears to contain a typo.
type TypoCheck struct {
	HasTypo    bool    `json:"has_typo"`
	Suggestion *string `json:"suggestion"`
}

// SMTPCheck indicates whether SMTP verification succeeded.
type SMTPCheck struct {
	Valid    *bool `json:"valid"`
	CatchAll bool  `json:"catch_all"`
}

// GibberishCheck indicates whether the local part of the email appears to be gibberish.
type GibberishCheck struct {
	IsGibberish bool    `json:"is_gibberish"`
	Score       float64 `json:"score"`
}

// SpamTrapCheck indicates whether the email may be a spam trap.
type SpamTrapCheck struct {
	IsPotentialTrap bool    `json:"is_potential_trap"`
	Type            *string `json:"type"`
}

// DomainAgeCheck contains information about the domain's age.
type DomainAgeCheck struct {
	DomainCreated *string `json:"domain_created"`
	AgeDays       *int    `json:"age_days"`
}

// AbuseCheck indicates whether the email is associated with abusive or toxic behavior.
type AbuseCheck struct {
	IsToxic bool    `json:"is_toxic"`
	Type    *string `json:"type"`
}

// BulkResult represents a single email result within a bulk verification job.
type BulkResult struct {
	Email   string   `json:"email"`
	Score   float64  `json:"score"`
	Verdict string   `json:"verdict"`
	Issues  []string `json:"issues"`
}

// BulkJob represents the response from creating or retrieving a bulk verification job.
type BulkJob struct {
	ID          string       `json:"id"`
	UserID      string       `json:"user_id,omitempty"`
	Filename    *string      `json:"filename"`
	TotalEmails int          `json:"total_emails,omitempty"`
	Total       int          `json:"total,omitempty"`
	Processed   int          `json:"processed,omitempty"`
	Status      string       `json:"status"`
	Results     []BulkResult `json:"results"`
	CreatedAt   string       `json:"created_at,omitempty"`
	CompletedAt *string      `json:"completed_at,omitempty"`
}

// bulkListResponse is the internal wrapper for the list bulk jobs endpoint.
type bulkListResponse struct {
	Jobs []BulkJob `json:"jobs"`
}

// bulkVerifyRequest is the request body for creating a bulk verification job.
type bulkVerifyRequest struct {
	Emails   []string `json:"emails"`
	Filename string   `json:"filename,omitempty"`
}

// verifyRequest is the request body for a single email verification.
type verifyRequest struct {
	Email string `json:"email"`
}

// errorResponse is the JSON error body returned by the API.
type errorResponse struct {
	Error string `json:"error"`
}
