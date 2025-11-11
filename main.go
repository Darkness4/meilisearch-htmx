package main

import (
	"bytes"
	"example/index"
	"example/record"
	"example/search"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"time"

	_ "embed"

	"github.com/meilisearch/meilisearch-go"
	"github.com/yuin/goldmark"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

//go:embed index.html
var html string

func main() {
	markdown := goldmark.New(
		// Required for proper anchor IDs. If you are NOT using Goldmark to render Markdown to HTML,
		// you'll need to implement your own solution by copying the implmentation of the Markdown-to-HTML renderer.
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithExtensions(
			meta.New(
				meta.WithStoresInDocument(),
			),
		),
	)

	// Render page as soon as possible
	f, err := os.Open("pages/2025-01-01-example/page.md")
	if err != nil {
		panic(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		panic(b)
	}
	doc := markdown.Parser().Parse(text.NewReader(b))
	var sb bytes.Buffer
	if err := markdown.Renderer().Render(&sb, b, doc); err != nil {
		panic(err)
	}
	renderedPage := sb.Bytes()

	index, err := index.BuildIndex(markdown)
	if err != nil {
		panic(err)
	}
	records := slices.Collect(record.FromIndex(index)) // Collect and send everything all at once
	fmt.Printf("%v\n", records)

	client := meilisearch.New(
		"http://localhost:7700",
		meilisearch.WithAPIKey("YK50yAklJnG13vz3TmyX1XKhJSkMo87p"),
	).Index("blog") // TODO: Replace this

	primaryKey := "objectID"

	tinfo, err := client.AddDocuments(records, &primaryKey)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v\n", tinfo)
	_, err = client.WaitForTask(tinfo.TaskUID, time.Second)
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(html))
	}))
	mux.Handle(
		"GET /blog/2025-01-01-example",
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write(renderedPage)
		}),
	)
	mux.Handle("GET /search", search.Handler(client))

	http.ListenAndServe(":8080", mux)
}
