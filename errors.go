package exponentialcms

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrNotModified is the error of a 304 answer: the ETag sent as IfNoneMatch is current, and the copy the caller
	// has is the answer.
	ErrNotModified = errors.New("exponentialcms: not modified")

	// ErrInvalidBaseURL is the error of [NewClient] when the base URL is not an http or https address.
	ErrInvalidBaseURL = errors.New("exponentialcms: the base URL is not valid")

	// ErrBadRequest matches an [*APIError] of status 400: a parameter is not valid.
	ErrBadRequest = errors.New("exponentialcms: bad request")

	// ErrUnauthorized matches an [*APIError] of status 401: the key or token is not valid.
	ErrUnauthorized = errors.New("exponentialcms: unauthorized")

	// ErrForbidden matches an [*APIError] of status 403: not allowed for this user.
	ErrForbidden = errors.New("exponentialcms: forbidden")

	// ErrNotFound matches an [*APIError] of status 404: not there, not readable by this user, or the API is off.
	ErrNotFound = errors.New("exponentialcms: not found")

	// ErrRateLimited matches an [*APIError] of status 429: over the rate limit; wait [APIError.RetryAfter].
	ErrRateLimited = errors.New("exponentialcms: rate limited")
)

// APIError is an error answer of the installation (or of a server in front of it).
type APIError struct {
	// StatusCode is the HTTP status.
	StatusCode int

	// Problem are the RFC 9457 problem details of the answer (code, title, detail, requestId); nil when the answer
	// is not problem details.
	Problem *Problem

	// Body is the body of the answer.
	Body []byte

	// RetryAfter is Retry-After: how long to wait before the next request; 0 without it.
	RetryAfter time.Duration

	// Response is the answer with its headers.
	Response *Response
}

func newAPIError(resp *Response, body []byte) *APIError {
	e := &APIError{StatusCode: resp.StatusCode, Body: body, Response: resp}
	var problem Problem
	if json.Unmarshal(body, &problem) == nil && (problem.Code != "" || problem.Title != "") {
		e.Problem = &problem
	}
	if value := strings.TrimSpace(resp.Header.Get("Retry-After")); value != "" {
		if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
			e.RetryAfter = time.Duration(seconds) * time.Second
		} else if at, err := http.ParseTime(value); err == nil && time.Until(at) > 0 {
			e.RetryAfter = time.Until(at)
		}
	}
	return e
}

// Error describes the answer: its status and, with problem details, their title and code.
func (e *APIError) Error() string {
	if e.Problem != nil {
		return fmt.Sprintf("exponentialcms: %d %s (%s)", e.StatusCode, e.Problem.Title, e.Problem.Code)
	}
	return fmt.Sprintf("exponentialcms: %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

// Is lets errors.Is match the error against [ErrBadRequest], [ErrUnauthorized], [ErrForbidden], [ErrNotFound]
// and [ErrRateLimited] by its status.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrBadRequest:
		return e.StatusCode == http.StatusBadRequest
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized
	case ErrForbidden:
		return e.StatusCode == http.StatusForbidden
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	}
	return false
}

// Code is the code of the problem details (not_found, rate_limited ...); empty without problem details.
func (e *APIError) Code() ProblemCode {
	if e.Problem == nil {
		return ""
	}
	return e.Problem.Code
}

// DecodeError is a 2xx answer that is not what the contract describes.
type DecodeError struct {
	// Operation is the operationId of the request.
	Operation string

	// Body is the body of the answer.
	Body []byte

	// Err is why it could not be read.
	Err error
}

// Error describes the operation and why its answer could not be read.
func (e *DecodeError) Error() string {
	return fmt.Sprintf("exponentialcms: the answer of %s is not what the contract describes: %v", e.Operation, e.Err)
}

// Unwrap is the error of encoding/json.
func (e *DecodeError) Unwrap() error {
	return e.Err
}
