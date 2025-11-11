package search

import (
	"example/record"
	"html/template"
	"net/http"

	_ "embed"

	"github.com/Masterminds/sprig/v3"
	"github.com/meilisearch/meilisearch-go"
	"github.com/rs/zerolog/log"
)

//go:embed search.tpl
var searchTemplate string

func funcsMap() template.FuncMap {
	m := sprig.HtmlFuncMap()
	m["noescape"] = func(s string) template.HTML { return template.HTML(s) }
	return m
}

type RecordWithFormat struct {
	record.Record `json:",inline"`
	Formatted     record.Record `json:"_formatted"`
}

func recordsGroupByLvl0(
	records []RecordWithFormat,
) (m map[string][]RecordWithFormat, keys []string) {
	m = make(map[string][]RecordWithFormat)

	for _, r := range records {
		if _, ok := m[r.HierarchyLvl0]; !ok {
			keys = append(keys, r.HierarchyLvl0)
			m[r.HierarchyLvl0] = make([]RecordWithFormat, 0, 1)
		}
		m[r.HierarchyLvl0] = append(m[r.HierarchyLvl0], r)
	}
	return
}

func Handler(meili meilisearch.SearchReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		q := r.URL.Query().Get("q")

		if q == "" {
			return
		}

		res, err := meili.SearchWithContext(ctx, q, &meilisearch.SearchRequest{
			AttributesToHighlight: []string{"*"},
			AttributesToCrop:      []string{"content"},
			CropLength:            30,
		})
		if err != nil {
			log.Err(err).Msg("Error searching")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var records []RecordWithFormat
		if err := res.Hits.DecodeInto(&records); err != nil {
			log.Err(err).Msg("Error decoding search results")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		groupedRecords, lvl0s := recordsGroupByLvl0(records)

		if err := template.Must(template.New("base").
			Funcs(funcsMap()).
			Parse(searchTemplate)).
			Execute(w, map[string]any{
				"Lvl0s":          lvl0s,
				"GroupedRecords": groupedRecords,
			}); err != nil {
			log.Err(err).Msg("template error")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/html")
	}
}
