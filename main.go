package main

import (
	"example/index"
	"example/record"
	"example/search"
	"fmt"
	"net/http"
	"slices"
	"time"

	_ "embed"

	"github.com/meilisearch/meilisearch-go"
)

//go:embed index.html
var html string

func main() {
	index, err := index.BuildIndex()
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
	mux.Handle("GET /search", search.Handler(client))

	http.ListenAndServe(":8080", mux)
}
