# Changelog

## 0.0.1

- Added: The Go client of the content REST API `/api/content/v1`, generated from the kernel's core contract
  (OpenAPI 3.1, schema da5fb4df49c5): a type for every schema and a method of `Client` for every operation, with
  `context.Context` and a parameters struct.
- Added: Functional options for the client (language, image aliases, bearer token or API key, user agent, timeout,
  HTTP client); only the standard library.
- Added: Typed errors: `*APIError` with the RFC 9457 problem details and `Retry-After`, matched by `errors.Is`
  against `ErrNotFound`, `ErrRateLimited` and the other sentinels; `ErrNotModified` for `If-None-Match`; the headers
  of an answer (ETag, schema hash, cache tags, request id) in `*Response`.
- Added: The example command `examples/children`, which lists the content below a location page by page.
- Added: CI validates the contract, checks that the generated client is current, runs gofmt, go vet, staticcheck and
  the tests on Linux, Windows and macOS with Go 1.22 and the current Go; the Contract workflow regenerates the client
  from the kernel's current contract and opens a pull request.
