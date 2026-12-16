package exponentialcms

import (
	"net/http"
	"strconv"
	"strings"
)

// Response is the HTTP answer of an operation with the headers a client acts on. Its Body is already read and
// closed.
type Response struct {
	*http.Response

	// ETag is the version of this answer; send it back as IfNoneMatch to get [ErrNotModified] while it is current.
	ETag string

	// SchemaHash is X-Exponential-Schema: the schema hash of the contract the installation answered with.
	SchemaHash string

	// CacheTags are X-Exponential-Cache-Tags: the cache tags of the answer, for purging.
	CacheTags []string

	// RequestID is X-Request-Id: the id of the request in the installation's logs.
	RequestID string

	// RateLimitRemaining is X-RateLimit-Remaining: the requests left in the current window; nil without it.
	RateLimitRemaining *int
}

func newResponse(res *http.Response) *Response {
	r := &Response{
		Response:   res,
		ETag:       res.Header.Get("ETag"),
		SchemaHash: res.Header.Get("X-Exponential-Schema"),
		RequestID:  res.Header.Get("X-Request-Id"),
	}
	r.CacheTags = strings.FieldsFunc(res.Header.Get("X-Exponential-Cache-Tags"), func(c rune) bool {
		return c == ',' || c == ' '
	})
	if remaining, err := strconv.Atoi(strings.TrimSpace(res.Header.Get("X-RateLimit-Remaining"))); err == nil {
		r.RateLimitRemaining = &remaining
	}
	return r
}

// SchemaMatches tells whether the installation answered with the contract this client was generated from
// ([SchemaHash]); known is false when the answer names no schema hash.
//
// A different hash is not an error: the client still reads every answer of the core contract. It says that the
// installation's classes or the kernel changed, and a client generated from its contract would know more.
func (r *Response) SchemaMatches() (matches, known bool) {
	if r == nil || r.SchemaHash == "" {
		return false, false
	}
	return r.SchemaHash == SchemaHash, true
}
