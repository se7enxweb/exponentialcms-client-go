package exponentialcms

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

// ClientOption sets up a [Client]; give them to [NewClient].
type ClientOption func(*Client) error

// WithHTTPClient sends the requests with h, for proxies, certificates, transports or middleware of your own. Its
// own Timeout applies; [WithTimeout] is not used with it.
func WithHTTPClient(h *http.Client) ClientOption {
	return func(c *Client) error {
		if h == nil {
			return errors.New("exponentialcms: WithHTTPClient needs a client")
		}
		c.httpClient = h
		return nil
	}
}

// WithBearerToken sends token as Authorization: Bearer <token>: an OAuth2 access token or a personal API key.
// Without one the requests run as the anonymous user; an empty token sends none.
func WithBearerToken(token string) ClientOption {
	return func(c *Client) error {
		c.token = strings.TrimSpace(token)
		return nil
	}
}

// WithAPIKey sends a personal API key (expk_...) with the scope read or graphql:read: the same as
// [WithBearerToken].
func WithAPIKey(key string) ClientOption {
	return WithBearerToken(key)
}

// WithLanguage is the translation every content operation reads (lang, eng-GB) unless a request sets its own;
// default: the siteaccess languages in order.
func WithLanguage(language string) ClientOption {
	return func(c *Client) error {
		c.language = strings.TrimSpace(language)
		return nil
	}
}

// WithImageAliases are the image aliases every image field lists (imageAliases) unless a request sets its own.
func WithImageAliases(aliases ...string) ClientOption {
	return func(c *Client) error {
		c.imageAliases = strings.Join(aliases, ",")
		return nil
	}
}

// WithUserAgent is the User-Agent of every request (default [UserAgent]).
func WithUserAgent(userAgent string) ClientOption {
	return func(c *Client) error {
		c.userAgent = userAgent
		return nil
	}
}

// WithTimeout is the timeout of a request, from connecting to the end of the answer (default [DefaultTimeout]; 0
// for none). Not used with [WithHTTPClient].
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) error {
		if timeout < 0 {
			return errors.New("exponentialcms: WithTimeout needs a timeout of 0 or more")
		}
		c.timeout = timeout
		return nil
	}
}
