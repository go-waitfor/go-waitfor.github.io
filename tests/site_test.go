package checks

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

const output = "../public"

type page struct {
	ids      map[string]bool
	links    []string
	examples map[string][]string
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func readPage(t *testing.T, name string) page {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("ZgotmplZ")) {
		t.Errorf("%s: invalid template output", name)
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	p := page{ids: map[string]bool{}, examples: map[string][]string{}}
	section := ""
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if id := attr(n, "id"); id != "" {
			if p.ids[id] {
				t.Errorf("%s: duplicate ID %q", name, id)
			}
			p.ids[id] = true
		}
		for _, key := range []string{"href", "src"} {
			if ref := attr(n, key); ref != "" {
				p.links = append(p.links, ref)
			}
		}
		if id := attr(n, "data-hextra-search-id"); id != "" {
			section = id
		}
		if n.Data == "code" && n.Parent.Data == "pre" {
			var code strings.Builder
			for child := range n.Descendants() {
				if child.Type == html.TextNode {
					code.WriteString(child.Data)
				}
			}
			key := section + "." + attr(n, "data-lang")
			p.examples[key] = append(p.examples[key], code.String())
		}
	}
	return p
}

func loadJSON(t *testing.T, name string, into any) {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, into); err != nil {
		t.Fatal(err)
	}
}

func TestSite(t *testing.T) {
	pages := map[string]page{}
	err := filepath.WalkDir(output, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (filepath.Ext(name) != ".html" && filepath.Ext(name) != ".svg") {
			return nil
		}
		route := strings.TrimSuffix(strings.TrimPrefix(filepath.ToSlash(name), output), "index.html")
		pages[route] = readPage(t, name)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var routes map[string][]string
	loadJSON(t, "routes.json", &routes)
	anchors := 0
	for route, ids := range routes {
		for _, id := range ids {
			if !pages[route].ids[id] {
				t.Errorf("missing public target %s#%s", route, id)
			}
			anchors++
		}
	}

	matches, err := filepath.Glob(output + "/en.search-data*.json")
	if err != nil || len(matches) != 1 {
		t.Fatalf("expected one Hextra search index, got %v (%v)", matches, err)
	}
	var index map[string]struct {
		Title string
		Data  map[string]string
	}
	loadJSON(t, matches[0], &index)
	for route, rec := range index {
		if _, ok := pages[route]; !ok || rec.Title == "" || len(rec.Data) == 0 {
			t.Errorf("invalid search entry %s", route)
		}
		for key := range rec.Data {
			id, _, _ := strings.Cut(key, "#")
			if id != "" && !pages[route].ids[id] {
				t.Errorf("missing search fragment %s#%s", route, id)
			}
		}
	}

	links := 0
	for route, p := range pages {
		if strings.HasSuffix(route, "/") && index[route].Title == "" {
			t.Errorf("missing from search: %s", route)
		}
		base := url.URL{Scheme: "https", Host: "go-waitfor.github.io", Path: route}
		for _, ref := range p.links {
			u, err := base.Parse(ref)
			if err != nil {
				t.Errorf("%s: %v", route, err)
				continue
			}
			if u.Host != base.Host {
				continue
			}
			links++
			if target, ok := pages[u.Path]; ok {
				if u.Fragment != "" && !target.ids[u.Fragment] {
					t.Errorf("%s: broken fragment %s", route, ref)
				}
			} else if info, err := os.Stat(filepath.Join(output, u.Path)); err != nil || info.IsDir() {
				t.Errorf("%s: broken link or asset %s", route, ref)
			}
		}
	}
	t.Logf("%d preserved topics, %d anchors, %d indexed pages, %d internal links and assets", len(routes), anchors, len(index), links)
}
