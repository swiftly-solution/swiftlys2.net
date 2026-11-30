package docs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

const (
	owner    = "swiftly-solution"
	repo     = "swiftlys2.net-docs"
	docsPath = "docs"
)

func fileURL(path string) string {
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", owner, repo, dumps.LatestRef, path)
}

var commit = dumps.CommitTarget{Owner: owner, Repo: repo, Ref: dumps.LatestRef, Path: docsPath}

type Meta []MetaEntry

type MetaEntry struct {
	Key      string
	Page     string
	Title    string
	Category string
	Children Meta
}

func (m *Meta) UnmarshalJSON(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	if _, err := dec.Token(); err != nil {
		return err
	}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		var e struct {
			Page     string `json:"page"`
			Title    string `json:"title"`
			Category string `json:"category"`
			Children Meta   `json:"children"`
		}
		if err := dec.Decode(&e); err != nil {
			return err
		}
		*m = append(*m, MetaEntry{t.(string), e.Page, e.Title, e.Category, e.Children})
	}
	return nil
}

func fetchMeta(ctx context.Context, dir string) (Meta, error) {
	path := docsPath + "/_meta.json"
	if dir != "" {
		path = docsPath + "/" + dir + "/_meta.json"
	}
	return dumps.FetchJSON[Meta](ctx, fileURL(path))
}

func resolve(ctx context.Context, m Meta, dir string) (Meta, error) {
	out := make(Meta, len(m))
	for i, e := range m {
		switch {
		case e.Category != "":
			sub := e.Category
			if dir != "" {
				sub = dir + "/" + e.Category
			}
			child, err := fetchMeta(ctx, sub)
			if err != nil {
				return nil, err
			}
			if child, err = resolve(ctx, child, sub); err != nil {
				return nil, err
			}
			out[i] = MetaEntry{Key: e.Key, Title: e.Title, Children: child}
		case e.Children != nil:
			child, err := resolve(ctx, e.Children, dir)
			if err != nil {
				return nil, err
			}
			out[i] = MetaEntry{Key: e.Key, Title: e.Title, Children: child}
		case e.Page != "":
			page := e.Page
			if dir != "" {
				page = dir + "/" + e.Page
			}
			out[i] = MetaEntry{Key: e.Key, Title: e.Title, Page: page}
		default:
			out[i] = e
		}
	}
	return out, nil
}

func GetMeta(ctx context.Context) (Meta, error) {
	return dumps.Cached(ctx, "docs-meta:"+dumps.LatestRef, commit, func(ctx context.Context) (Meta, error) {
		root, err := fetchMeta(ctx, "")
		if err != nil {
			return nil, err
		}
		return resolve(ctx, root, "")
	})
}

func PageSource(ctx context.Context, page string) (string, error) {
	return dumps.Cached(ctx, "docs-page:"+dumps.LatestRef+":"+page, commit, func(ctx context.Context) (string, error) {
		b, err := dumps.Fetch(ctx, fileURL(docsPath+"/"+page))
		return string(b), err
	})
}

var (
	frontmatterRe = regexp.MustCompile(`^---\s*\n([\s\S]*?)\n---`)
	titleRe       = regexp.MustCompile(`(?m)^title:\s*(.+)$`)
)

func FrontmatterTitle(src string) string {
	m := frontmatterRe.FindStringSubmatch(src)
	if m == nil {
		return ""
	}
	if t := titleRe.FindStringSubmatch(m[1]); t != nil {
		return strings.TrimSpace(t[1])
	}
	return ""
}

func StripFrontmatter(src string) string {
	if loc := frontmatterRe.FindStringIndex(src); loc != nil {
		return src[loc[1]:]
	}
	return src
}

type PageRef struct {
	Slug string
	Page string
}

func Flatten(m Meta, prefix string) []PageRef {
	var out []PageRef
	for _, e := range m {
		slug := e.Key
		if prefix != "" {
			slug = prefix + "/" + e.Key
		}
		if e.Page != "" {
			out = append(out, PageRef{slug, e.Page})
		}
		out = append(out, Flatten(e.Children, slug)...)
	}
	return out
}

func FindPage(m Meta, parts []string) (PageRef, bool) {
	cur := m
	for i, key := range parts {
		var entry *MetaEntry
		for j := range cur {
			if cur[j].Key == key {
				entry = &cur[j]
				break
			}
		}
		if entry == nil {
			return PageRef{}, false
		}
		if i == len(parts)-1 {
			return PageRef{strings.Join(parts, "/"), entry.Page}, entry.Page != ""
		}
		if entry.Children == nil {
			return PageRef{}, false
		}
		cur = entry.Children
	}
	return PageRef{}, false
}

func Href(slug string) string {
	if slug == "_index" {
		return "/docs"
	}
	return "/docs/" + slug
}

func Titles(ctx context.Context, refs []PageRef) map[string]string {
	out := make(map[string]string, len(refs))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, r := range refs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if src, err := PageSource(ctx, r.Page); err == nil {
				if t := FrontmatterTitle(src); t != "" {
					mu.Lock()
					out[r.Page] = t
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return out
}

type DocPageInfo struct {
	Slug, Page, Title string
}

func Pages(ctx context.Context) ([]DocPageInfo, error) {
	m, err := GetMeta(ctx)
	if err != nil {
		return nil, err
	}
	refs := Flatten(m, "")
	titles := Titles(ctx, refs)
	out := make([]DocPageInfo, len(refs))
	for i, r := range refs {
		t := titles[r.Page]
		if t == "" {
			t = r.Slug
		}
		out[i] = DocPageInfo{r.Slug, r.Page, t}
	}
	return out, nil
}

type Slugger map[string]int

func (s Slugger) Slug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}
	orig := b.String()
	slug := orig
	for {
		if _, taken := s[slug]; !taken {
			break
		}
		s[orig]++
		slug = fmt.Sprintf("%s-%d", orig, s[orig])
	}
	s[slug] = 0
	return slug
}
