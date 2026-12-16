# exponentialcms-client-go

The Go client of the [Exponential](https://github.com/se7enxweb/exponential) content REST API (`/api/content/v1`),
generated from the kernel's headless contract: the OpenAPI 3.1 document every installation serves at
`/api/openapi.json` and the kernel keeps as `share/api/exponential-core.openapi.json` (copied to `schema/`, with its
source commit and schema hash in `schema/SOURCE.json`).

Standard library only (`net/http`), `context.Context` on every call, generated types for every schema, functional
options for the client and typed errors with the RFC 9457 problem details of the API.

Nothing in `models_gen.go` and `operations_gen.go` is written by hand: `scripts/generate.sh` generates them from the
contract, and CI fails when the committed code differs from what the contract generates. The Contract workflow takes
the kernel's current contract every day, validates it as OpenAPI 3.1, regenerates the client and opens a pull request.

## Install

```sh
go get github.com/se7enxweb/exponentialcms-client-go@v0.0.1
```

The module needs Go 1.22 or later. Documentation: [pkg.go.dev](https://pkg.go.dev/github.com/se7enxweb/exponentialcms-client-go).

## Use

```go
import exponentialcms "github.com/se7enxweb/exponentialcms-client-go"

client, err := exponentialcms.NewClient("https://www.example.com/api/content/v1",
	exponentialcms.WithLanguage("eng-GB"),
	exponentialcms.WithAPIKey(os.Getenv("EXPONENTIAL_API_KEY")),
)
if err != nil {
	return err
}

page, resp, err := client.ListChildren(ctx, 2, &exponentialcms.ListChildrenParams{Limit: 10, Sort: exponentialcms.SortPublished})
if err != nil {
	return err
}
for _, item := range page.Items {
	fmt.Println(item.ID, item.Name, item.ClassIdentifier)
	if image, found, err := exponentialcms.FieldValue[exponentialcms.Image](&item, "image"); err == nil && found && image.URL != nil {
		fmt.Println("  image", *image.URL)
	}
}
fmt.Println("schema", resp.SchemaHash, "cache tags", resp.CacheTags)

content, _, err := client.GetContent(ctx, 57, nil)
switch {
case errors.Is(err, exponentialcms.ErrNotFound):
	fmt.Println("not there, or not readable")
case err != nil:
	return err
default:
	fmt.Println(content.Name)
}
```

- Every operation of the contract is a method of `Client`: `ListClasses`, `GetClass`, `GetContent`,
  `GetContentByRemoteID`, `GetLocation`, `ListChildren`, `ResolvePath`, `Search`, `GetVersion`,
  `GetOpenAPIDocument`. The optional parameters are a `...Params` struct (nil for none; a zero field is not sent).
  Each gives the value, the `*Response` (with `ETag`, `SchemaHash`, `CacheTags`, `RequestID`,
  `RateLimitRemaining`) and an error.
- Options: `WithLanguage` and `WithImageAliases` (what every request reads unless it sets its own),
  `WithBearerToken` / `WithAPIKey` (a personal API key `expk_...` or an OAuth2 access token; without one the
  requests run as the anonymous user), `WithUserAgent`, `WithTimeout` (30 seconds) and `WithHTTPClient`.
- An error answer is an `*APIError` with its problem details (`Code()`, `Problem.Title`, `Problem.Detail`,
  `Problem.RequestID`) and `RetryAfter`; `errors.Is` matches it against `ErrNotFound`, `ErrRateLimited`,
  `ErrUnauthorized`, `ErrForbidden` and `ErrBadRequest`. 304 to `IfNoneMatch` is `ErrNotModified`.
- The fields of a content are JSON values keyed by the attribute identifier; `Field` and `FieldValue` read one as a
  value type of the contract (`Image`, `RichText`, `Price`, `[]ContentReference` ...) or anything `encoding/json`
  reads.

The example command lists the content below a location, page by page:

```sh
go run github.com/se7enxweb/exponentialcms-client-go/examples/children@v0.0.1 https://www.example.com/api/content/v1 2 eng-GB
```

Every answer carries the server's schema hash (`X-Exponential-Schema`); `Response.SchemaMatches()` compares it with
`SchemaHash`, the hash this client was generated from, to know when the client should be regenerated.

## Your own classes

This client covers the kernel's core contract: the operations and value types every installation has. A class's
content comes as `Content` with its fields as JSON values. For types of your site's own classes, point the generator
at its document: `scripts/generate.sh` with `schema/exponential-core.openapi.json` replaced by
`https://www.example.com/api/openapi.json`.

## Other clients

The same contract, generated for other platforms. The contract itself is described in the
[headless guides](https://github.com/se7enxweb/exponential/tree/main/doc/eng-us/headless) and on
[eZpedia](https://ezpedia.exponential.earth/en/exp/headless).

- TypeScript: [@exponentialcms/client-typescript](https://www.npmjs.com/package/@exponentialcms/client-typescript) on npm
- Dart and Flutter: [exponentialcms_client](https://pub.dev/packages/exponentialcms_client) on pub.dev
- PHP: [se7enxweb/exponentialcms-client-php](https://packagist.org/packages/se7enxweb/exponentialcms-client-php) on Packagist
- Python: [exponentialcms-client](https://pypi.org/project/exponentialcms-client/) on PyPI
- Ruby: [exponentialcms-client](https://rubygems.org/gems/exponentialcms-client) on RubyGems
- Rust: [exponentialcms-client](https://crates.io/crates/exponentialcms-client) on crates.io
- .NET (C#): [ExponentialCMS.Client](https://www.nuget.org/packages/ExponentialCMS.Client) on NuGet
- PowerShell: [ExponentialCMS](https://www.powershellgallery.com/packages/ExponentialCMS) on the PowerShell Gallery, built on the .NET client
- Kotlin and Java (Android, JVM): [earth.exponential:exponentialcms-client](https://central.sonatype.com/artifact/earth.exponential/exponentialcms-client) on Maven Central
- Swift and Objective-C: [exponentialcms-client-swift](https://swiftpackageindex.com/se7enxweb/exponentialcms-client-swift) for Swift Package Manager
- C++/Qt (KDE): [exponentialcms-client-qt](https://github.com/se7enxweb/exponentialcms-client-qt)
- Vala/GObject (GNOME): [exponentialcms-client-vala](https://github.com/se7enxweb/exponentialcms-client-vala)
- C++/WinRT (Windows 10 and 11): [exponentialcms-client-cppwinrt](https://github.com/se7enxweb/exponentialcms-client-cppwinrt)
- C for Windows (WinHTTP; Windows 2000 to 11): [exponentialcms-client-win32](https://github.com/se7enxweb/exponentialcms-client-win32)
- C for 32-bit DOS (DJGPP, Watt-32): [exponentialcms-client-dos](https://github.com/se7enxweb/exponentialcms-client-dos)
- Haiku: [exponentialcms-client-haiku](https://github.com/se7enxweb/exponentialcms-client-haiku), native C++ on the Network Kit
- Amiga: [exponentialcms-client-amiga](https://github.com/se7enxweb/exponentialcms-client-amiga), AmigaOS 3.x, 4.x and MorphOS
- A Flutter reader app built on the Dart client: [exponentialcms-example-flutter](https://github.com/se7enxweb/exponentialcms-example-flutter)

## Versions

The first version is v0.0.1 (`ClientVersion` in `version.go`). A version is a tag `v<version>` on `main`; pushing
the tag publishes it (Go needs no registry), and the Release workflow makes the GitHub release and asks
proxy.golang.org for it, so that pkg.go.dev lists it. A published version is never changed or replaced.

## Licensing

MIT OR LGPL-2.1-or-later OR GPL-2.0-or-later, at your choice. See [LICENSING.md](LICENSING.md).
