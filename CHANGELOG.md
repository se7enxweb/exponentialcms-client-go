# Changelog

## 0.0.2

- Updated: The client is generated from the kernel's extended contract `share/api/exponential-extended.openapi.json`
  (schema `50720e4973cc`, published by se7enxweb/exponential since `d867300022`), every kernel feature set, instead of the core document (schema
  `da5fb4df49c5`). The scripts take `CONTRACT=core|extended`; this client defaults to extended.
- Added: The operations of the editorial, media and access feature sets (drafts, versions, diff, locks, locations,
  translations, approval, scheduling, preview tokens, uploads, image aliases and focal points, access checks) and every
  other kernel feature set of the extended contract.
- Updated: `GET /resolve` takes `urlAlias`; `path` is deprecated and still accepted.
- Updated: `Content` is one object schema instead of an `allOf`, every cacheable GET takes `If-None-Match`, and eztags
  fields carry `<field>_tags`.
- Added: Every operation of the contract, not only the GET ones: POST, PUT, PATCH and DELETE methods of `Client`,
  with the JSON request body as a typed argument (`client.BookmarksAdd(ctx, &BookmarksAddRequest{NodeID: 59})`).
  `scripts/generate.py` also learned list query parameters (comma separated), maps of typed values, values of several
  types and schemas without a type (kept as `json.RawMessage`), and ignores the validation keywords the server checks.
- Added: `Client.Resolve(ctx, alias, params)` sends the alias as `urlAlias` and as the deprecated `path`, so it reads
  the same content from kernels before the 6.0.15 contract and current ones.
- Updated: `Content` is no longer an alias of `ContentBase` (the contract dropped `allOf`); both have `Field`, and
  `FieldValue` takes either (`FieldReader`).
- Added: Tests of a POST with a JSON body and a refused DELETE (RFC 9457 problem).
- Updated: Every cacheable GET takes `If-None-Match`, so `GetVersion`, `ListClasses` and `GetOpenAPIDocument` have a
  `params` argument now (nil for none).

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
