package hyblock

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Sentinel errors for use with errors.Is.
var (
	// ErrMissingAPIKey is returned when no API key is configured.
	ErrMissingAPIKey = errors.New("hyblock: missing API key — set HYBLOCK_API_KEY or pass a key to NewClient")
	// ErrInvalidInput is returned for local validation failures and when the
	// API rejects a parameter as invalid.
	ErrInvalidInput = errors.New("hyblock: invalid input")
	// ErrBadRequest is returned for HTTP 400 responses.
	ErrBadRequest = errors.New("hyblock: bad request")
	// ErrUnauthorized is returned when the API key is absent or invalid.
	ErrUnauthorized = errors.New("hyblock: unauthorized — check HYBLOCK_API_KEY")
	// ErrForbidden is returned when the current plan cannot access an endpoint or history depth.
	ErrForbidden = errors.New("hyblock: forbidden — endpoint or history depth is not available on the current plan")
	// ErrNotFound is returned for HTTP 404 responses.
	ErrNotFound = errors.New("hyblock: resource not found")
	// ErrGone is returned for decommissioned endpoints (HTTP 410).
	ErrGone = errors.New("hyblock: endpoint is decommissioned")
	// ErrRateLimited is returned after rate-limit retries are exhausted.
	ErrRateLimited = errors.New("hyblock: rate limit exceeded")
	// ErrServerError is returned for HTTP 5xx responses after retries are exhausted.
	ErrServerError = errors.New("hyblock: server error")
)

// ParamError describes a client-side request validation failure.
type ParamError struct {
	// Field is the invalid or missing parameter name.
	Field string
	// Message explains the validation failure.
	Message string
}

// Error implements the error interface.
func (e *ParamError) Error() string {
	if e == nil {
		return "hyblock: invalid parameter"
	}
	if e.Field == "" {
		return "hyblock: invalid parameter: " + e.Message
	}
	return fmt.Sprintf("hyblock: invalid parameter %s: %s", e.Field, e.Message)
}

// Is allows errors.Is to classify local validation failures as ErrInvalidInput.
func (e *ParamError) Is(target error) bool { return target == ErrInvalidInput }

func newParamError(field, format string, args ...any) *ParamError {
	return &ParamError{Field: field, Message: fmt.Sprintf(format, args...)}
}

// APIError represents a typed error response from the Hyblock API.
type APIError struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// ErrorCode is the machine-readable API error code, when present.
	ErrorCode string
	// Message is the human-readable API error message.
	Message string
	// RawBody is a copy of the response body.
	RawBody []byte
	// RetryAfter is the raw Retry-After response header, when present.
	RetryAfter string
	// Retried is the number of retry attempts made before this error was returned.
	Retried int
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e == nil {
		return "hyblock: api error"
	}
	if e.ErrorCode != "" {
		return fmt.Sprintf("hyblock: api error: status=%d code=%s message=%s", e.StatusCode, e.ErrorCode, e.Message)
	}
	return fmt.Sprintf("hyblock: api error: status=%d message=%s", e.StatusCode, e.Message)
}

// IsRateLimit reports whether the error is an HTTP 429 response.
func (e *APIError) IsRateLimit() bool { return e != nil && e.StatusCode == 429 }

// RateLimitError is returned when rate-limit retries are exhausted.
type RateLimitError struct {
	// APIError is the underlying API error.
	APIError *APIError
}

// Error implements the error interface.
func (e *RateLimitError) Error() string {
	if e == nil || e.APIError == nil {
		return ErrRateLimited.Error()
	}
	return e.APIError.Error()
}

// Unwrap returns the underlying APIError.
func (e *RateLimitError) Unwrap() error {
	if e == nil || e.APIError == nil {
		return nil
	}
	return e.APIError
}

var (
	planRE         = regexp.MustCompile(`(?i)\b(free|advanced|professional)\b`)
	requiredPlanRE = regexp.MustCompile(`(?i)\b(?:requires?|upgrade to|available on|available with)\s+(?:the\s+|an?\s+)?(free|advanced|professional)\b|\b(free|advanced|professional)\s+(?:plan\s+)?(?:is\s+)?required\b`)
)

func detectRequiredPlan(message string) string {
	// Prefer a plan explicitly named as required. A message can mention
	// the caller's current plan as well, so taking the first name is unsafe.
	if match := requiredPlanRE.FindStringSubmatch(message); len(match) > 0 {
		for _, name := range match[1:] {
			if name != "" {
				return strings.ToUpper(name[:1]) + strings.ToLower(name[1:])
			}
		}
	}
	plans := planRE.FindAllString(message, -1)
	if len(plans) == 0 {
		return ""
	}
	for _, name := range plans[1:] {
		if !strings.EqualFold(name, plans[0]) {
			return "" // ambiguous; leave the original message available
		}
	}
	return strings.ToUpper(plans[0][:1]) + strings.ToLower(plans[0][1:])
}

// PlanError is returned for HTTP 403 responses caused by plan restrictions.
type PlanError struct {
	// APIError is the underlying API error.
	APIError *APIError
	// RequiredPlan is the required plan inferred from the API message,
	// or empty when the message does not identify it unambiguously.
	RequiredPlan string
}

// Error implements the error interface.
func (e *PlanError) Error() string {
	if e == nil || e.APIError == nil {
		return ErrForbidden.Error()
	}
	return e.APIError.Error()
}

// Unwrap returns the underlying APIError.
func (e *PlanError) Unwrap() error {
	if e == nil || e.APIError == nil {
		return nil
	}
	return e.APIError
}

// wrappedError exposes both the concrete error and one or more sentinel
// errors to errors.Is/errors.As.
type wrappedError struct {
	base      error
	sentinels []error
}

func (e *wrappedError) Error() string { return e.base.Error() }

// Unwrap returns all wrapped errors. The multi-error form is supported by
// errors.Is and errors.As in Go 1.20 and later.
func (e *wrappedError) Unwrap() []error {
	out := make([]error, 0, len(e.sentinels)+1)
	out = append(out, e.base)
	out = append(out, e.sentinels...)
	return out
}

// newAPIError parses an error body and wraps it with suitable concrete and
// sentinel error types.
func newAPIError(statusCode int, body []byte, retryAfter string, retried int) error {
	apiErr := &APIError{
		StatusCode: statusCode,
		Message:    strings.TrimSpace(string(body)),
		RawBody:    append([]byte(nil), body...),
		RetryAfter: retryAfter,
		Retried:    retried,
	}

	var payload struct {
		Detail    json.RawMessage `json:"detail"`
		Message   string          `json:"message"`
		ErrorCode string          `json:"error_code"`
	}
	if json.Unmarshal(body, &payload) == nil {
		if payload.Message != "" {
			apiErr.Message = payload.Message
		}
		if payload.ErrorCode != "" {
			apiErr.ErrorCode = payload.ErrorCode
		}
		if len(payload.Detail) != 0 && string(payload.Detail) != "null" {
			var detail struct {
				ErrorCode string `json:"error_code"`
				Message   string `json:"message"`
			}
			if err := json.Unmarshal(payload.Detail, &detail); err == nil {
				if detail.ErrorCode != "" {
					apiErr.ErrorCode = detail.ErrorCode
				}
				if detail.Message != "" {
					apiErr.Message = detail.Message
				}
			} else {
				var detailString string
				if err := json.Unmarshal(payload.Detail, &detailString); err == nil && detailString != "" {
					apiErr.Message = detailString
				}
			}
		}
	}
	if apiErr.Message == "" {
		apiErr.Message = fmt.Sprintf("unexpected HTTP status %d", statusCode)
	}

	var base error = apiErr
	var sentinels []error
	switch statusCode {
	case 400:
		sentinels = append(sentinels, ErrBadRequest)
		if strings.EqualFold(apiErr.Message, "Forbidden") {
			sentinels = append(sentinels, ErrUnauthorized)
		}
	case 401:
		sentinels = append(sentinels, ErrUnauthorized)
	case 403:
		base = &PlanError{APIError: apiErr, RequiredPlan: detectRequiredPlan(apiErr.Message)}
		sentinels = append(sentinels, ErrForbidden)
	case 404:
		sentinels = append(sentinels, ErrNotFound)
	case 410:
		sentinels = append(sentinels, ErrGone)
	case 422:
		// 422 is intentionally not retried. It usually maps to INVALID_INPUT.
	case 429:
		base = &RateLimitError{APIError: apiErr}
		sentinels = append(sentinels, ErrRateLimited)
	default:
		if statusCode >= 500 {
			sentinels = append(sentinels, ErrServerError)
		}
	}
	if strings.EqualFold(apiErr.ErrorCode, "INVALID_INPUT") {
		sentinels = append(sentinels, ErrInvalidInput)
	}
	if len(sentinels) == 0 {
		return base
	}
	return &wrappedError{base: base, sentinels: sentinels}
}
