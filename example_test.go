package exponentialcms_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	exponentialcms "github.com/se7enxweb/exponentialcms-client-go"
)

func ExampleNewClient() {
	client, err := exponentialcms.NewClient("https://www.example.com/api/content/v1",
		exponentialcms.WithLanguage("eng-GB"),
		exponentialcms.WithImageAliases("original", "large"),
		exponentialcms.WithAPIKey(os.Getenv("EXPONENTIAL_API_KEY")),
	)
	if err != nil {
		log.Fatal(err)
	}
	version, resp, err := client.GetVersion(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(version.Kernel, resp.SchemaHash)
}

func ExampleClient_ListChildren() {
	client, err := exponentialcms.NewClient("https://www.example.com/api/content/v1")
	if err != nil {
		log.Fatal(err)
	}
	params := &exponentialcms.ListChildrenParams{Limit: 50, Sort: exponentialcms.SortPublished}
	for {
		page, _, err := client.ListChildren(context.Background(), 2, params)
		if err != nil {
			log.Fatal(err)
		}
		for _, item := range page.Items {
			fmt.Println(item.ID, item.Name)
		}
		if page.NextCursor == nil {
			break
		}
		params.Cursor = *page.NextCursor
	}
}

func ExampleFieldValue() {
	client, err := exponentialcms.NewClient("https://www.example.com/api/content/v1")
	if err != nil {
		log.Fatal(err)
	}
	content, _, err := client.GetContent(context.Background(), 57, nil)
	if errors.Is(err, exponentialcms.ErrNotFound) {
		fmt.Println("not there, or not readable")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	image, found, err := exponentialcms.FieldValue[exponentialcms.Image](content, "image")
	if err == nil && found && image.URL != nil {
		fmt.Println(*image.URL)
	}
}
