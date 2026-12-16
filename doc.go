// Package exponentialcms is the Go client of the Exponential content REST API (/api/content/v1), generated from
// the kernel's headless contract (OpenAPI 3.1).
//
// The types and the operations are generated from the contract (models_gen.go, operations_gen.go); the client
// around them uses net/http and nothing else. Every operation takes a context.Context and gives the value, the
// [Response] with the headers of the answer, and an error:
//
//	client, err := exponentialcms.NewClient("https://www.example.com/api/content/v1",
//	    exponentialcms.WithLanguage("eng-GB"),
//	    exponentialcms.WithAPIKey(os.Getenv("EXPONENTIAL_API_KEY")),
//	)
//	if err != nil {
//	    return err
//	}
//	page, _, err := client.ListChildren(ctx, 2, &exponentialcms.ListChildrenParams{Limit: 10})
//
// An error answer of the installation is an [*APIError] with its RFC 9457 problem details; errors.Is matches it
// against [ErrNotFound], [ErrRateLimited] and the other sentinels. An answer to IfNoneMatch whose ETag is current
// is [ErrNotModified].
//
// The fields of a content are JSON values keyed by the attribute identifier; [ContentBase.Field] and [FieldValue]
// read one as a value type of the contract ([Image], [RichText], [Price], []ContentReference ...).
//
// Every answer carries the installation's schema hash ([Response.SchemaHash]); [SchemaHash] is the one this client
// was generated from.
package exponentialcms
