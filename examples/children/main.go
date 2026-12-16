// Command children lists the content below a location, page by page.
//
//	go run github.com/se7enxweb/exponentialcms-client-go/examples/children@latest https://www.example.com/api/content/v1 [location id, default 2] [language]
//
// A key in EXPONENTIAL_API_KEY is sent as the bearer token; without one the requests run as the anonymous user.
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	exponentialcms "github.com/se7enxweb/exponentialcms-client-go"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: children <base url> [location id] [language]")
	}
	location := int64(2)
	if len(args) > 1 {
		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("the location id %q is not a number", args[1])
		}
		location = id
	}
	opts := []exponentialcms.ClientOption{exponentialcms.WithAPIKey(os.Getenv("EXPONENTIAL_API_KEY"))}
	if len(args) > 2 {
		opts = append(opts, exponentialcms.WithLanguage(args[2]))
	}
	client, err := exponentialcms.NewClient(args[0], opts...)
	if err != nil {
		return err
	}

	params := &exponentialcms.ListChildrenParams{Limit: 50}
	for {
		page, _, err := client.ListChildren(context.Background(), location, params)
		if err != nil {
			return err
		}
		for _, item := range page.Items {
			fmt.Printf("%d\t%s\t%s\n", item.ID, item.ClassIdentifier, item.Name)
		}
		if page.NextCursor == nil {
			return nil
		}
		params.Cursor = *page.NextCursor
	}
}
