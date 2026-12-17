package exponentialcms_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	exponentialcms "github.com/se7enxweb/exponentialcms-client-go"
)

// installation is a stand-in installation: it answers every request with status, contentType and body and keeps
// the requests it got.
type installation struct {
	*httptest.Server
	requests []*http.Request
	bodies   []string
}

func serve(t *testing.T, status int, contentType, body string, headers map[string]string) *installation {
	t.Helper()
	in := &installation{}
	in.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		in.requests = append(in.requests, r)
		data, _ := io.ReadAll(r.Body)
		in.bodies = append(in.bodies, string(data))
		for name, value := range headers {
			w.Header().Set(name, value)
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(in.Close)
	return in
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func newClient(t *testing.T, in *installation, opts ...exponentialcms.ClientOption) *exponentialcms.Client {
	t.Helper()
	client, err := exponentialcms.NewClient(in.URL+"/api/content/v1", opts...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func problem(status int, code, title string) string {
	return fmt.Sprintf(`{"type":"urn:exponential:problem:%s","title":"%s","status":%d,"detail":null,"code":"%s","requestId":"req-1"}`, code, title, status, code)
}

func TestGetVersionReadsTheHeadersOfTheAnswer(t *testing.T) {
	in := serve(t, 200, "application/json", fixture(t, "version.json"), map[string]string{
		"ETag":                     `"v1"`,
		"X-Exponential-Schema":     "89e87004e090",
		"X-Exponential-Cache-Tags": "exp-schema, c57 l59",
		"X-Request-Id":             "req-7",
		"X-RateLimit-Remaining":    "99",
	})
	client := newClient(t, in, exponentialcms.WithLanguage("eng-GB"))

	version, resp, err := client.GetVersion(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if version.API != 1 || version.SchemaHash != "89e87004e090" || !version.GraphQL.Enabled {
		t.Errorf("version = %+v", version)
	}
	r := in.requests[0]
	if r.URL.Path != "/api/content/v1/version" || r.URL.RawQuery != "" {
		t.Errorf("request = %s (getVersion takes no lang)", r.URL)
	}
	if got := r.Header.Get("Accept"); got != "application/json, application/problem+json" {
		t.Errorf("Accept = %q", got)
	}
	if got := r.Header.Get("User-Agent"); got != exponentialcms.UserAgent {
		t.Errorf("User-Agent = %q", got)
	}
	if resp.ETag != `"v1"` || resp.SchemaHash != "89e87004e090" || resp.RequestID != "req-7" {
		t.Errorf("response = %+v", resp)
	}
	if strings.Join(resp.CacheTags, " ") != "exp-schema c57 l59" {
		t.Errorf("cache tags = %q", resp.CacheTags)
	}
	if resp.RateLimitRemaining == nil || *resp.RateLimitRemaining != 99 {
		t.Errorf("rate limit remaining = %v", resp.RateLimitRemaining)
	}
	if matches, known := resp.SchemaMatches(); matches || !known {
		t.Errorf("schema matches = %v, %v", matches, known)
	}
}

func TestListChildrenSendsTheParametersAndTheClientDefaults(t *testing.T) {
	in := serve(t, 200, "application/json", fixture(t, "page.json"), nil)
	client := newClient(t, in,
		exponentialcms.WithLanguage("ger-DE"),
		exponentialcms.WithImageAliases("original", "large"),
		exponentialcms.WithAPIKey("expk_test"),
	)

	page, _, err := client.ListChildren(context.Background(), 2, &exponentialcms.ListChildrenParams{
		Limit: 2,
		Sort:  exponentialcms.SortName,
		Order: exponentialcms.OrderDesc,
		Class: "article,folder",
		Depth: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	r := in.requests[0]
	if r.URL.Path != "/api/content/v1/locations/2/children" {
		t.Errorf("path = %s", r.URL.Path)
	}
	want := "class=article%2Cfolder&depth=2&imageAliases=original%2Clarge&lang=ger-DE&limit=2&order=DESC&sort=NAME"
	if r.URL.RawQuery != want {
		t.Errorf("query = %s, want %s", r.URL.RawQuery, want)
	}
	if got := r.Header.Get("Authorization"); got != "Bearer expk_test" {
		t.Errorf("Authorization = %q", got)
	}
	if page.Total != 42 || len(page.Items) != 2 || page.NextCursor == nil || *page.NextCursor != "ZXhwOjk=" || page.Links.Prev != nil {
		t.Errorf("page = %+v", page)
	}
	first := page.Items[0]
	if first.ClassIdentifier != "article" || first.Location == nil || first.Location.ID != 59 {
		t.Errorf("first = %+v", first)
	}
	if first.Published == nil || !first.Published.Equal(time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("published = %v", first.Published)
	}

	image, found, err := exponentialcms.FieldValue[exponentialcms.Image](&first, "image")
	if err != nil || !found {
		t.Fatalf("image: %v, %v", found, err)
	}
	if image.Width == nil || *image.Width != 800 || image.FocalPoint == nil || image.FocalPoint.X != 50 || image.Variations[0].Alias != "large" {
		t.Errorf("image = %+v", image)
	}
	var empty exponentialcms.Image
	if found, err := first.Field("empty", &empty); found || err != nil {
		t.Errorf("empty field: %v, %v", found, err)
	}
	if found, err := first.Field("missing", &empty); found || err != nil {
		t.Errorf("missing field: %v, %v", found, err)
	}
	if _, err := first.Field("title", &empty); err == nil {
		t.Error("a text field read as an image gives no error")
	}
	var related []exponentialcms.ContentReference
	if found, err := first.Field("related", &related); !found || err != nil || related[0].ID != 60 {
		t.Errorf("related = %+v, %v, %v", related, found, err)
	}
}

func TestARequestLanguageReplacesTheClientLanguage(t *testing.T) {
	in := serve(t, 200, "application/json", fixture(t, "content.json"), nil)
	client := newClient(t, in, exponentialcms.WithLanguage("ger-DE"))

	content, _, err := client.GetContent(context.Background(), 57, &exponentialcms.GetContentParams{Lang: "eng-GB"})
	if err != nil {
		t.Fatal(err)
	}
	if content.Name != "Hello" {
		t.Errorf("name = %q", content.Name)
	}
	if got := in.requests[0].URL.RawQuery; got != "lang=eng-GB" {
		t.Errorf("query = %s", got)
	}
}

func TestPathParametersAreEscaped(t *testing.T) {
	in := serve(t, 200, "application/json", fixture(t, "content.json"), nil)
	client := newClient(t, in)

	if _, _, err := client.GetContentByRemoteID(context.Background(), "a b/c", nil); err != nil {
		t.Fatal(err)
	}
	if got := in.requests[0].URL.EscapedPath(); got != "/api/content/v1/content/remote/a%20b%2Fc" {
		t.Errorf("path = %s", got)
	}
}

func TestResolvePathAndSearch(t *testing.T) {
	in := serve(t, 200, "application/json", fixture(t, "content.json"), nil)
	client := newClient(t, in)
	if _, _, err := client.Resolve(context.Background(), "/about/company", nil); err != nil {
		t.Fatal(err)
	}
	if got := in.requests[0].URL.Query().Get("urlAlias"); got != "/about/company" {
		t.Errorf("urlAlias = %q", got)
	}
	if got := in.requests[0].URL.Query().Get("path"); got != "/about/company" {
		t.Errorf("path = %q", got)
	}

	in = serve(t, 200, "application/json", fixture(t, "page.json"), nil)
	client = newClient(t, in)
	page, _, err := client.Search(context.Background(), "hello world", &exponentialcms.SearchParams{ParentLocationID: 2, Cursor: "ZXhwOjk="})
	if err != nil {
		t.Fatal(err)
	}
	q := in.requests[0].URL.Query()
	if q.Get("q") != "hello world" || q.Get("parentLocationId") != "2" || q.Get("cursor") != "ZXhwOjk=" {
		t.Errorf("query = %s", in.requests[0].URL.RawQuery)
	}
	if page.Items[1].Name != "Second" {
		t.Errorf("items = %+v", page.Items)
	}
}

func TestGetOpenAPIDocument(t *testing.T) {
	in := serve(t, 200, "application/json", `{"openapi":"3.1.0","paths":{}}`, nil)
	document, _, err := newClient(t, in).GetOpenAPIDocument(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(document["openapi"]) != `"3.1.0"` || in.requests[0].URL.Path != "/api/content/v1/openapi.json" {
		t.Errorf("document = %s", document["openapi"])
	}
}

func TestAnErrorAnswerGivesItsProblemDetails(t *testing.T) {
	in := serve(t, 404, "application/problem+json", problem(404, "not_found", "Not found"), nil)
	content, resp, err := newClient(t, in).GetContent(context.Background(), 999, nil)
	if content != nil || resp == nil {
		t.Errorf("content = %v, response = %v", content, resp)
	}
	if !errors.Is(err, exponentialcms.ErrNotFound) || errors.Is(err, exponentialcms.ErrForbidden) {
		t.Errorf("errors.Is: %v", err)
	}
	var apiErr *exponentialcms.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("not an APIError: %v", err)
	}
	if apiErr.Code() != exponentialcms.ProblemCodeNotFound || apiErr.Problem.RequestID == nil || *apiErr.Problem.RequestID != "req-1" {
		t.Errorf("problem = %+v", apiErr.Problem)
	}
	if err.Error() != "exponentialcms: 404 Not found (not_found)" {
		t.Errorf("message = %q", err.Error())
	}
}

func TestARateLimitedAnswerSaysWhenToRetry(t *testing.T) {
	in := serve(t, 429, "application/problem+json", problem(429, "rate_limited", "Too many requests"), map[string]string{"Retry-After": "30"})
	_, _, err := newClient(t, in).ListClasses(context.Background(), nil)
	var apiErr *exponentialcms.APIError
	if !errors.Is(err, exponentialcms.ErrRateLimited) || !errors.As(err, &apiErr) || apiErr.RetryAfter != 30*time.Second {
		t.Errorf("error = %v", err)
	}
}

func TestAnErrorThatIsNotProblemDetailsKeepsItsBody(t *testing.T) {
	in := serve(t, 502, "text/html", "<h1>Bad gateway</h1>", nil)
	_, _, err := newClient(t, in).GetVersion(context.Background(), nil)
	var apiErr *exponentialcms.APIError
	if !errors.As(err, &apiErr) || apiErr.Problem != nil || apiErr.StatusCode != 502 || !strings.Contains(string(apiErr.Body), "Bad gateway") {
		t.Errorf("error = %v", err)
	}
	if err.Error() != "exponentialcms: 502 Bad Gateway" {
		t.Errorf("message = %q", err.Error())
	}
}

func TestACurrentETagIsNotModified(t *testing.T) {
	in := serve(t, 304, "", "", map[string]string{"ETag": `"v1"`})
	_, resp, err := newClient(t, in).GetContent(context.Background(), 57, &exponentialcms.GetContentParams{IfNoneMatch: `"v1"`})
	if !errors.Is(err, exponentialcms.ErrNotModified) {
		t.Errorf("error = %v", err)
	}
	if resp == nil || resp.ETag != `"v1"` {
		t.Errorf("response = %+v", resp)
	}
	if got := in.requests[0].Header.Get("If-None-Match"); got != `"v1"` {
		t.Errorf("If-None-Match = %q", got)
	}
}

func TestAnAnswerThatDoesNotFollowTheContractIsADecodeError(t *testing.T) {
	in := serve(t, 200, "application/json", `{"api":"one"}`, nil)
	_, _, err := newClient(t, in).GetVersion(context.Background(), nil)
	var decodeErr *exponentialcms.DecodeError
	if !errors.As(err, &decodeErr) || decodeErr.Operation != "getVersion" || !strings.Contains(string(decodeErr.Body), "one") {
		t.Errorf("error = %v", err)
	}
}

func TestTheContextCancelsTheRequest(t *testing.T) {
	in := serve(t, 200, "application/json", fixture(t, "version.json"), nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := newClient(t, in).GetVersion(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
}

func TestTheBaseURLMustBeAnHTTPAddress(t *testing.T) {
	for _, address := range []string{"not a url", "ftp://www.example.com/api", "mailto:info@example.com", "https://"} {
		if _, err := exponentialcms.NewClient(address); !errors.Is(err, exponentialcms.ErrInvalidBaseURL) {
			t.Errorf("%s: %v", address, err)
		}
	}
}

func TestTheTokenIsNotPrinted(t *testing.T) {
	client, err := exponentialcms.NewClient("https://www.example.com/api/content/v1", exponentialcms.WithAPIKey("expk_secret"))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{fmt.Sprint(client), fmt.Sprintf("%+v", client), fmt.Sprintf("%#v", client)} {
		if strings.Contains(text, "expk_secret") {
			t.Errorf("printed: %s", text)
		}
	}
}

func TestOptions(t *testing.T) {
	if _, err := exponentialcms.NewClient("https://www.example.com", exponentialcms.WithHTTPClient(nil)); err == nil {
		t.Error("WithHTTPClient(nil) is accepted")
	}
	if _, err := exponentialcms.NewClient("https://www.example.com", exponentialcms.WithTimeout(-time.Second)); err == nil {
		t.Error("a negative timeout is accepted")
	}
	in := serve(t, 200, "application/json", fixture(t, "version.json"), nil)
	client := newClient(t, in, exponentialcms.WithUserAgent("reader/1.0"), exponentialcms.WithHTTPClient(&http.Client{Timeout: time.Second}))
	if _, _, err := client.GetVersion(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if got := in.requests[0].Header.Get("User-Agent"); got != "reader/1.0" {
		t.Errorf("User-Agent = %q", got)
	}
	if client.BaseURL() != in.URL+"/api/content/v1" {
		t.Errorf("base URL = %s", client.BaseURL())
	}
}

func TestPostsAJSONBody(t *testing.T) {
	in := serve(t, 200, "application/json", `{"id":5,"kind":"node","nodeId":59,"name":"About us","folderId":0,"readable":true,"url":"/About-us"}`, nil)
	client := newClient(t, in)
	bookmark, _, err := client.BookmarksAdd(context.Background(), &exponentialcms.BookmarksAddRequest{NodeID: 59})
	if err != nil {
		t.Fatal(err)
	}
	if bookmark.ID != 5 {
		t.Errorf("id = %d", bookmark.ID)
	}
	r := in.requests[0]
	if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
		t.Errorf("%s %s", r.Method, r.Header.Get("Content-Type"))
	}
	if got := in.bodies[0]; got != `{"nodeId":59}` {
		t.Errorf("body = %s", got)
	}
}

func TestARefusedDeleteIsAProblem(t *testing.T) {
	in := serve(t, 403, "application/problem+json", problem(403, "forbidden", "Forbidden"), nil)
	client := newClient(t, in)
	_, _, err := client.AccountAPIKeysRevoke(context.Background(), 7)
	var apiErr *exponentialcms.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 403 {
		t.Fatalf("err = %v", err)
	}
	if in.requests[0].Method != http.MethodDelete || in.requests[0].URL.Path != "/api/content/v1/account/api-keys/7" {
		t.Errorf("%s %s", in.requests[0].Method, in.requests[0].URL.Path)
	}
}
