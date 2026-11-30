package apidocs

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/highlight"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/schema"
)

type ApiNavType struct {
	Slug string `json:"slug" proto:"1"`
	Name string `json:"name" proto:"2"`
	Kind string `json:"kind" proto:"3"`
}

type ApiNavCategory struct {
	Slug  string       `json:"slug" proto:"1"`
	Name  string       `json:"name" proto:"2"`
	Types []ApiNavType `json:"types" proto:"3"`
}

func (d *Dump) Nav() []ApiNavCategory {
	out := make([]ApiNavCategory, len(d.Categories))
	for i, c := range d.Categories {
		out[i] = ApiNavCategory{Slugify(c.Category), c.Category, make([]ApiNavType, len(c.Types))}
		for j, t := range c.Types {
			out[i].Types[j] = ApiNavType{Slugify(t.Name), t.Name, t.Type}
		}
	}
	return out
}

type FlatEntry struct {
	CategorySlug string `json:"categorySlug" proto:"1"`
	TypeSlug     string `json:"typeSlug" proto:"2"`
	Label        string `json:"label" proto:"3"`
}

type ApiTypePage struct {
	Category       string              `json:"category" proto:"1"`
	Namespace      string              `json:"namespace" proto:"2"`
	Type           ApiType             `json:"type" proto:"3"`
	Links          map[string]TypeLink `json:"links" proto:"4"`
	SchemaProjects map[string]string   `json:"schemaProjects" proto:"5"`
	Neighbors      []FlatEntry         `json:"neighbors" proto:"6"`
	Highlights     map[string]string   `json:"highlights" proto:"7"`
}

const schemaDefsPrefix = "SwiftlyS2.Shared.SchemaDefinitions."

func SchemaClassName(values ...string) string {
	for _, v := range values {
		if name, ok := strings.CutPrefix(strings.TrimSuffix(v, ".html"), schemaDefsPrefix); ok && name != "" && !strings.Contains(name, ".") {
			return name
		}
	}
	return ""
}

var (
	uidRe  = regexp.MustCompile(`"(?:uid|url)":"([^"\\]+)"`)
	xrefRe = regexp.MustCompile(`<xref href=\\"([^"\\]+)\\"`)
)

func (d *Dump) Page(c *ApiCategory, t *ApiType, sd *schema.Dump) ApiTypePage {
	d.index()
	p := ApiTypePage{Category: c.Category, Namespace: c.Namespace, Type: *t, Links: map[string]TypeLink{}, SchemaProjects: map[string]string{}}
	p.Highlights = map[string]string{}
	highlightDecl := func(code string) {
		if _, done := p.Highlights[code]; !done && code != "" {
			p.Highlights[code] = highlight.Code("csharp", code)
		}
	}
	highlightDecl(t.Declaration)
	for _, list := range t.MemberLists() {
		for _, m := range list {
			highlightDecl(m.Declaration)
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(t)
	raw := buf.String()
	var refs []string
	for _, m := range uidRe.FindAllStringSubmatch(raw, -1) {
		refs = append(refs, m[1])
	}
	for _, m := range xrefRe.FindAllStringSubmatch(raw, -1) {
		refs = append(refs, m[1])
	}
	for _, r := range refs {
		if e, ok := d.byUID[r]; ok {
			p.Links[r] = e.TypeLink
		} else if name := SchemaClassName(r); name != "" && sd != nil {
			if l := sd.Resolve(name, "server"); l != nil {
				p.SchemaProjects[name] = l.Project
			}
		}
	}
	for i, f := range d.flat {
		if f.CategorySlug == Slugify(c.Category) && f.TypeSlug == Slugify(t.Name) {
			p.Neighbors = d.flat[max(i-1, 0):min(i+2, len(d.flat))]
			break
		}
	}
	return p
}

type ApiDocsSearchResult struct {
	CategorySlug string  `json:"categorySlug" proto:"1"`
	TypeSlug     string  `json:"typeSlug" proto:"2"`
	TypeName     string  `json:"typeName" proto:"3"`
	MemberName   *string `json:"memberName,omitempty" proto:"4"`
	Snippet      string  `json:"snippet" proto:"5"`
	Anchor       *string `json:"anchor,omitempty" proto:"6"`
}

func snippet(s string) string {
	if r := []rune(s); len(r) > 160 {
		return string(r[:160]) + "…"
	}
	return s
}

func (d *Dump) Search(q string) []ApiDocsSearchResult {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []ApiDocsSearchResult{}
	if q == "" {
		return out
	}
	for _, c := range d.Categories {
		cs := Slugify(c.Category)
		for _, t := range c.Types {
			if len(out) >= 20 {
				return out
			}
			ts := Slugify(t.Name)
			summary := StripMarkup(t.Summary)
			if strings.Contains(strings.ToLower(t.Name), q) || strings.Contains(strings.ToLower(c.Category), q) {
				s := t.Name
				if t.Summary != "" {
					s = snippet(summary)
				}
				out = append(out, ApiDocsSearchResult{cs, ts, t.Name, nil, s, nil})
				continue
			}
			if t.Summary != "" && strings.Contains(strings.ToLower(summary), q) {
				out = append(out, ApiDocsSearchResult{cs, ts, t.Name, nil, snippet(summary), nil})
				continue
			}
			for _, members := range [][]ApiMember{t.Constructors, t.Properties, t.Methods, t.Fields, t.Operators} {
				for _, m := range members {
					if len(out) >= 20 {
						return out
					}
					ms := StripMarkup(m.Summary)
					if !strings.Contains(strings.ToLower(m.Name), q) && (m.Summary == "" || !strings.Contains(strings.ToLower(ms), q)) {
						continue
					}
					s := m.Name
					if m.Summary != "" {
						s = snippet(ms)
					}
					name, anchor := m.Name, Slugify(m.UID)
					out = append(out, ApiDocsSearchResult{cs, ts, t.Name, &name, s, &anchor})
				}
			}
		}
	}
	return out
}

type BranchInput struct {
	Branch string `query:"branch" enum:"stable,beta" default:"stable" proto:"1"`
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"api-docs"} }
	load := func(ctx context.Context, branch string) (*Dump, error) {
		d, err := GetDump(ctx, branch)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		return d, nil
	}

	type NavOutput struct {
		Body struct {
			Categories []ApiNavCategory `json:"categories" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/api-docs/nav", func(ctx context.Context, in *BranchInput) (*NavOutput, error) {
		d, err := load(ctx, in.Branch)
		if err != nil {
			return nil, err
		}
		out := &NavOutput{}
		out.Body.Categories = d.Nav()
		return out, nil
	}, tag)

	type TypeInput struct {
		Branch   string `query:"branch" enum:"stable,beta" default:"stable" proto:"1"`
		Category string `query:"category" required:"true" minLength:"1" maxLength:"256" proto:"2"`
		Type     string `query:"type" required:"true" minLength:"1" maxLength:"256" proto:"3"`
	}
	type TypeOutput struct {
		Body ApiTypePage `proto:"1"`
	}
	server.Get(api, "/api/api-docs/type", func(ctx context.Context, in *TypeInput) (*TypeOutput, error) {
		d, err := load(ctx, in.Branch)
		if err != nil {
			return nil, err
		}
		c, t := d.Find(in.Category, in.Type)
		if t == nil {
			return nil, dumps.NotFound()
		}
		sd, _ := schema.GetDump(ctx, "cs2", dumps.LatestRef)
		return &TypeOutput{d.Page(c, t, sd)}, nil
	}, tag)

	type SearchInput struct {
		Branch string `query:"branch" enum:"stable,beta" default:"stable" proto:"1"`
		Q      string `query:"q" maxLength:"256" proto:"2"`
	}
	type SearchOutput struct {
		Body struct {
			Results []ApiDocsSearchResult `json:"results" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/api-docs/search", func(ctx context.Context, in *SearchInput) (*SearchOutput, error) {
		out := &SearchOutput{}
		out.Body.Results = []ApiDocsSearchResult{}
		if strings.TrimSpace(in.Q) == "" {
			return out, nil
		}
		d, err := load(ctx, in.Branch)
		if err != nil {
			return nil, err
		}
		out.Body.Results = d.Search(in.Q)
		return out, nil
	}, tag)
}
