package exponentialcms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultTimeout is the timeout of a request when the client is given no HTTP client and no timeout.
const DefaultTimeout = 30 * time.Second

// Client is a client of an installation's content REST API. It is safe for concurrent use.
type Client struct {
	baseURL      *url.URL
	httpClient   *http.Client
	language     string
	imageAliases string
	token        string
	userAgent    string
	timeout      time.Duration
}

// NewClient gives a client of the API at baseURL (https://www.example.com/api/content/v1). Without options it
// runs as the anonymous user, reads the siteaccess languages and gives up on a request after [DefaultTimeout].
func NewClient(baseURL string, opts ...ClientOption) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBaseURL, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%w: %q is not an http or https address", ErrInvalidBaseURL, baseURL)
	}
	u.RawQuery = ""
	u.Fragment = ""
	c := &Client{baseURL: u, userAgent: UserAgent, timeout: DefaultTimeout}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: c.timeout}
	}
	return c, nil
}

// BaseURL is the address of the API the client sends its requests to.
func (c *Client) BaseURL() string {
	return c.baseURL.String()
}

// String describes the client without its token.
func (c *Client) String() string {
	return fmt.Sprintf("exponentialcms.Client(%s)", c.baseURL)
}

// GoString describes the client without its token (%#v).
func (c *Client) GoString() string {
	return c.String()
}

// request is one request of an operation, as a generated method describes it.
type request struct {
	operation           string
	method              string
	body                any
	path                []string
	query               url.Values
	header              http.Header
	acceptsLanguage     bool
	acceptsImageAliases bool
}

func newRequest(operation, method string, path []string, acceptsLanguage, acceptsImageAliases bool) *request {
	return &request{
		operation:           operation,
		method:              method,
		path:                path,
		query:               url.Values{},
		header:              http.Header{},
		acceptsLanguage:     acceptsLanguage,
		acceptsImageAliases: acceptsImageAliases,
	}
}

// url is the address of a request: the base URL, the path segments (each escaped, so a / in a remote id stays in
// its segment) and the query, with the client's language and image aliases when the operation takes them and the
// request sets none.
func (c *Client) url(r *request) (string, error) {
	u := *c.baseURL
	escaped := strings.TrimRight(c.baseURL.EscapedPath(), "/")
	for _, segment := range r.path {
		escaped += "/" + url.PathEscape(segment)
	}
	path, err := url.PathUnescape(escaped)
	if err != nil {
		return "", err
	}
	u.Path = path
	u.RawPath = escaped
	if r.acceptsLanguage && c.language != "" && r.query.Get("lang") == "" {
		r.query.Set("lang", c.language)
	}
	if r.acceptsImageAliases && c.imageAliases != "" && r.query.Get("imageAliases") == "" {
		r.query.Set("imageAliases", c.imageAliases)
	}
	u.RawQuery = r.query.Encode()
	return u.String(), nil
}

// do sends a request and reads its answer into out: the value of a 2xx answer, [ErrNotModified] for 304, an
// [*APIError] for any other status.
func (c *Client) do(ctx context.Context, r *request, out any) (*Response, error) {
	address, err := c.url(r)
	if err != nil {
		return nil, err
	}
	var payload io.Reader
	if r.body != nil {
		encoded, err := json.Marshal(r.body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, r.method, address, payload)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json, application/problem+json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for name, values := range r.header {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	resp := newResponse(res)
	if err != nil {
		return resp, err
	}
	switch {
	case res.StatusCode == http.StatusNotModified:
		return resp, ErrNotModified
	case res.StatusCode >= 200 && res.StatusCode < 300:
		if err := json.Unmarshal(body, out); err != nil {
			return resp, &DecodeError{Operation: r.operation, Body: body, Err: err}
		}
		return resp, nil
	default:
		return resp, newAPIError(resp, body)
	}
}

// joinValues writes the values of a list query parameter comma separated (style form, explode false).
func joinValues[T any](values []T, format func(T) string) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = format(v)
	}
	return strings.Join(parts, ",")
}

// Resolve reads the content at a URL alias of the site (GET /resolve), e.g. "/About-us". The alias is sent as
// urlAlias and as the deprecated path: a kernel before the 6.0.15 contract knows only path, a current one takes
// urlAlias when both are sent. params may be nil; its URLAlias and Path are set from alias.
func (c *Client) Resolve(ctx context.Context, alias string, params *ResolvePathParams) (*Content, *Response, error) {
	p := ResolvePathParams{}
	if params != nil {
		p = *params
	}
	p.URLAlias = alias
	p.Path = alias
	return c.ResolvePath(ctx, &p)
}
