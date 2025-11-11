package index

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/yuin/goldmark"
	meta "github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

func BuildIndex() (index Index, err error) {
	// Initiliaze goldmark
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

	// First, read the directory that is supposed to hold articles
	//
	// In my blog, articles are stored in "pages" with the following pattern:
	//
	//   pages/YYYY-MM-DD-title/page.md
	entries, err := os.ReadDir("pages")
	if err != nil {
		return index, err
	}

	// Sort the files in reverse order
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Name() > entries[j].Name()
	})

	index = newIndex() // TODO: To be implemented
	for _, entry := range entries {
		// We are looking for directories (YYYY-MM-DD-title/)
		if !entry.IsDir() {
			continue
		}
		// It's a directory, so we expect a page.md.
		f, err := os.Open(filepath.Join("pages", entry.Name(), "page.md"))
		if err != nil {
			continue
		}
		finfo, err := f.Stat()
		if err != nil {
			log.Err(err).
				Str("entry", entry.Name()).
				Msg("ignored for index, failed to stat page.md")
			continue
		}
		if finfo.IsDir() {
			continue
		}
		b, err := io.ReadAll(f)
		if err != nil {
			// NB: I prefer to crash here since this is compile-time.
			// You would properly handle this error.
			log.Fatal().Err(err).Msg("read file failure")
		}

		document := markdown.Parser().Parse(text.NewReader(b))

		headers := extractHeaders(document, b)
		hierarchy := buildHierarchy(headers)

		date, err := extractDate(entry.Name())
		if err != nil {
			log.Fatal().Err(err).Msg("failed to read date")
		}
		metaData := document.OwnerDocument().Meta()
		index.Pages = append(index.Pages, Page{
			EntryName:     entry.Name(),
			PublishedDate: date,
			Title:         fmt.Sprintf("%v", metaData["title"]),
			Description:   fmt.Sprintf("%v", metaData["description"]),
			Href: path.Join(
				"/blog",
				entry.Name(),
			), // NOTE: You'll need to change this as this matches my blog HREF
			Hierarchy: hierarchy,
		})
	}

	return index, nil
}

// extractDate extracts the date from the filename
func extractDate(filename string) (time.Time, error) {
	// Split the filename by "-"
	parts := strings.Split(filename, "-")

	// Check if there are enough parts in the filename
	if len(parts) < 3 {
		return time.Time{}, fmt.Errorf("invalid filename format: %s", filename)
	}

	// Extract the date part (YYYY-MM-DD)
	dateStr := strings.Join(parts[:3], "-")

	// Parse the date string into a time.Time object
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return time.Time{}, err
	}

	return date, nil
}

func newIndex() Index {
	return Index{
		Pages: make([]Page, 0, 1), // We know there will be at least 1 page.
	}
}

type Index struct {
	Pages []Page
}

type Page struct {
	EntryName     string    // 2025-11-10-dialog-hyperscript-picocss
	PublishedDate time.Time // 2025-11-10
	Title         string    // Modal dialog with Hyperscript and PicoCSS
	Href          string    // /blog/2025-11-10-dialog-hyperscript-picocss
	// We are not using Description for indexing. You can add it if you want it to be searchable.
	Description string
	Hierarchy   []*Header
}

type Header struct {
	Level  int
	Text   string
	Anchor string
	// We are also not using Content for indexing. But if you plan to use Meilisearch for docsearch,
	// I would heavily recommend using it.
	// This, however, drastically increase the difficulty of indexing, as you'll need to properly
	// Extract the content of each section, and clean it.
	Content  string
	Children []*Header
}

// headerInfo is used to track position of headers so we can extract their content
type headerInfo struct {
	header *Header
	node   *ast.Heading
	start  int // Start position after this heading
	end    int // End position (start of next heading or EOF)
}

// extractHeaders walks the AST and extracts all headers with their content
func extractHeaders(n ast.Node, source []byte) []*Header {
	var headers []*Header
	var headingInfos []headerInfo

	// First pass: collect all headings and their positions
	ast.Walk(n, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if heading, ok := node.(*ast.Heading); ok {
			text := extractHeaderText(heading, source)

			// Extract anchor (id attribute), this requires `parser.WithAutoHeadingID()`
			t, _ := heading.AttributeString("id")
			anchor := string(t.([]byte))

			header := &Header{
				Level:    heading.Level,
				Text:     text,
				Anchor:   anchor,
				Content:  "",
				Children: []*Header{},
			}

			headers = append(headers, header)

			// Track position info - content starts after this heading ends
			// Use the stop position of the last line of the heading
			lastLine := heading.Lines().At(heading.Lines().Len() - 1)
			headingInfos = append(headingInfos, headerInfo{
				header: header,
				node:   heading,
				start:  lastLine.Stop,
			})
		}
		return ast.WalkContinue, nil
	})

	// (Optional) If you need content parsing, this is the implementation.
	// You'll need to implement `cleanContent`.
	// // Second pass: determine content ranges and extract content
	// for i := range headingInfos {
	// 	// Find the end position (start of next heading at same or higher level)
	// 	endPos := len(source)
	// 	currentLevel := headingInfos[i].header.Level

	// 	for j := i + 1; j < len(headingInfos); j++ {
	// 		nextLevel := headingInfos[j].header.Level
	// 		// Stop at next heading of same or higher level (lower level number = higher in hierarchy)
	// 		if nextLevel <= currentLevel {
	// 			// Get the start of the next heading's first line
	// 			endPos = headingInfos[j].node.Lines().At(0).Start
	// 			break
	// 		}
	// 	}

	// 	headingInfos[i].end = endPos

	// 	// Extract content between start and end positions
	// 	contentBytes := source[headingInfos[i].start:headingInfos[i].end]
	// 	headingInfos[i].header.Content = cleanContent(contentBytes)
	// }

	return headers
}

// extractHeaderText extracts the text content from a heading node
func extractHeaderText(heading *ast.Heading, source []byte) string {
	var buf bytes.Buffer
	for child := heading.FirstChild(); child != nil; child = child.NextSibling() {
		if textNode, ok := child.(*ast.Text); ok {
			buf.Write(textNode.Segment.Value(source))
		}
	}
	return buf.String()
}

// buildHierarchy converts a flat list of headers into a hierarchical structure
func buildHierarchy(headers []*Header) []*Header {
	if len(headers) == 0 {
		return []*Header{}
	}

	var root []*Header
	var stack []*Header

	for _, header := range headers {
		// Pop stack until we find a parent with lower level
		for len(stack) > 0 && stack[len(stack)-1].Level >= header.Level {
			stack = stack[:len(stack)-1]
		}

		if len(stack) == 0 {
			// Top-level header
			root = append(root, header)
		} else {
			// Add as child to the parent
			parent := stack[len(stack)-1]
			parent.Children = append(parent.Children, header)
		}

		// Push current header onto stack
		stack = append(stack, header)
	}

	return root
}
