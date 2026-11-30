package search

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/apidocs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/convars"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/docs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/gameevents"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/panorama"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/protobuf"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/schema"
)

const maxPerGroup = 5

type GlobalSearchItem struct {
	Label    string `json:"label" proto:"1"`
	Sublabel string `json:"sublabel,omitempty" proto:"2"`
	Href     string `json:"href" proto:"3"`
}

type GlobalSearchGroup struct {
	Source string             `json:"source" proto:"1"`
	Total  int32              `json:"total" proto:"2"`
	Items  []GlobalSearchItem `json:"items" proto:"3"`
}

func group(source string, items []GlobalSearchItem) GlobalSearchGroup {
	g := GlobalSearchGroup{Source: source, Total: int32(len(items)), Items: items}
	if len(items) > maxPerGroup {
		g.Items = items[:maxPerGroup]
	}
	if g.Items == nil {
		g.Items = []GlobalSearchItem{}
	}
	return g
}

func has(s, q string) bool { return strings.Contains(strings.ToLower(s), q) }

var enc = dumps.EncodeURIComponent

func Global(ctx context.Context, game, q string) []GlobalSearchGroup {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return []GlobalSearchGroup{}
	}
	sources := []func() []GlobalSearchItem{
		func() (items []GlobalSearchItem) {
			d, err := schema.GetDump(ctx, game, dumps.LatestRef)
			if err != nil {
				return nil
			}
			for _, c := range d.Classes {
				if has(c.Name, q) || has(schema.InterfaceName(c.Name), q) {
					items = append(items, GlobalSearchItem{c.Name, c.Project, "/schema-viewer/" + game + "/" + c.Project + "/" + enc(c.Name)})
				}
			}
			return items
		},
		func() (items []GlobalSearchItem) {
			d, err := convars.GetDump(ctx, game, dumps.LatestRef)
			if err != nil {
				return nil
			}
			for _, c := range d.Convars {
				if has(c.Name, q) {
					items = append(items, GlobalSearchItem{c.Name, c.Module, "/convars-viewer/" + game + "/" + c.Module + "/" + enc(c.Name)})
				}
			}
			for _, c := range d.Commands {
				if has(c.Name, q) {
					items = append(items, GlobalSearchItem{c.Name, c.Module, "/convars-viewer/" + game + "/" + c.Module + "/" + enc(c.Name)})
				}
			}
			return items
		},
		func() (items []GlobalSearchItem) {
			d, err := protobuf.GetDump(ctx, game, dumps.LatestRef)
			if err != nil {
				return nil
			}
			for _, f := range d.Files {
				for _, m := range f.Messages {
					if has(m.Name, q) || has(protobuf.CSharpName(m.Name), q) {
						items = append(items, GlobalSearchItem{m.Name, f.FileName, "/protobuf-viewer/" + game + "/" + enc(f.FileName) + "/" + enc(m.Name)})
					}
				}
				for _, e := range f.Enums {
					if has(e.Name, q) || has(protobuf.CSharpName(e.Name), q) {
						items = append(items, GlobalSearchItem{e.Name, f.FileName, "/protobuf-viewer/" + game + "/" + enc(f.FileName) + "/" + enc(e.Name)})
					}
				}
			}
			return items
		},
		func() (items []GlobalSearchItem) {
			d, err := schema.GetEntitiesDump(ctx, game, dumps.LatestRef)
			if err != nil {
				return nil
			}
			for _, c := range d.EntityClasses {
				if has(c.ClassName, q) || has(schema.InterfaceName(c.ClassName), q) {
					items = append(items, GlobalSearchItem{Label: c.ClassName, Href: "/entity-viewer/" + game + "/" + enc(c.ClassName)})
				}
			}
			return items
		},
		func() (items []GlobalSearchItem) {
			d, err := gameevents.GetDump(ctx, game, dumps.LatestRef)
			if err != nil {
				return nil
			}
			for _, e := range d.Events {
				if has(e.Name, q) || has(gameevents.InterfaceName(e.Name), q) {
					items = append(items, GlobalSearchItem{Label: e.Name, Href: "/gameevents-viewer/" + game + "/" + enc(e.Name)})
				}
			}
			return items
		},
		func() (items []GlobalSearchItem) {
			d, err := panorama.GetDump(ctx, game, dumps.LatestRef)
			if err != nil {
				return nil
			}
			for _, p := range d.Properties {
				if has(p.Name, q) {
					items = append(items, GlobalSearchItem{Label: p.Name, Href: "/panorama-viewer/" + game + "/" + enc(p.Name)})
				}
			}
			return items
		},
		func() (items []GlobalSearchItem) {
			m, err := docs.GetMeta(ctx)
			if err != nil {
				return nil
			}
			var walk func(docs.Meta, string)
			walk = func(m docs.Meta, prefix string) {
				for _, e := range m {
					slug := e.Key
					if prefix != "" {
						slug = prefix + "/" + e.Key
					}
					title := e.Title
					if title == "" {
						title = e.Key
					}
					if e.Page != "" && has(title, q) {
						items = append(items, GlobalSearchItem{Label: title, Href: "/docs/" + slug})
					}
					walk(e.Children, slug)
				}
			}
			walk(m, "")
			return items
		},
		func() (items []GlobalSearchItem) {
			d, err := apidocs.GetDump(ctx, "stable")
			if err != nil {
				return nil
			}
			for _, c := range d.Nav() {
				for _, t := range c.Types {
					if has(t.Name, q) {
						items = append(items, GlobalSearchItem{t.Name, "api", apidocs.Href("stable", apidocs.TypeLink{CategorySlug: c.Slug, TypeSlug: t.Slug})})
					}
				}
			}
			return items
		},
	}
	results := make([][]GlobalSearchItem, len(sources))
	var wg sync.WaitGroup
	for i, f := range sources {
		wg.Add(1)
		go func() { defer wg.Done(); results[i] = f() }()
	}
	wg.Wait()

	out := []GlobalSearchGroup{}
	for i, source := range []string{"schema", "convars", "protobuf", "entities", "gameevents", "panorama"} {
		out = append(out, group(source, results[i]))
	}
	docsGroup := group("docs", append(results[6], results[7]...))
	return append(out, docsGroup)
}

type SearchDocument struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Owner       string `json:"owner,omitempty"`
	Project     string `json:"project,omitempty"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

var spaceRun = regexp.MustCompile(`\s+`)

func docID(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return spaceRun.ReplaceAllString(strings.Join(keep, "::"), "_")
}

func BaseURL(r *http.Request) string {
	host := r.Host
	if host == "" {
		host = "localhost:8080"
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if proto == "" {
		proto = "https"
		if strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.0.0.1") {
			proto = "http"
		}
	}
	return proto + "://" + host
}

func export(w http.ResponseWriter, r *http.Request) {
	game := r.URL.Query().Get("game")
	if _, ok := dumps.GetGame(game); !ok {
		server.WriteError(w, server.Error400("unknown game"))
		return
	}
	ctx := r.Context()
	sd, err1 := schema.GetDump(ctx, game, dumps.LatestRef)
	cd, err2 := convars.GetDump(ctx, game, dumps.LatestRef)
	ed, err3 := schema.GetEntitiesDump(ctx, game, dumps.LatestRef)
	if err1 != nil || err2 != nil || err3 != nil {
		server.WriteError(w, dumps.Unavailable())
		return
	}
	base := BaseURL(r)
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	out := json.NewEncoder(w)
	out.SetEscapeHTML(false)
	seen := map[string]bool{}
	write := func(d SearchDocument) {
		if !seen[d.ID] {
			seen[d.ID] = true
			out.Encode(d)
		}
	}

	for _, c := range sd.Classes {
		u := base + "/schema-viewer/" + game + "/" + c.Project + "/" + enc(c.Name)
		write(SearchDocument{ID: docID("class", c.Project, c.Name), Type: "class", Name: c.Name, Project: c.Project, URL: u})
		for _, f := range c.Fields {
			write(SearchDocument{ID: docID("field", c.Project, c.Name, f.Name), Type: "field", Name: f.Name, Owner: c.Name, Project: c.Project, URL: u + "#field-" + enc(f.Name)})
		}
	}
	for _, e := range sd.Enums {
		write(SearchDocument{ID: docID("enum", e.Project, e.Name), Type: "enum", Name: e.Name, Project: e.Project, URL: base + "/schema-viewer/" + game + "/" + e.Project + "/" + enc(e.Name)})
	}
	for _, c := range cd.Convars {
		write(SearchDocument{ID: docID("convar", c.Module, c.Name), Type: "convar", Name: c.Name, Project: c.Module, Description: c.Description, URL: base + "/convars-viewer/" + game + "/" + c.Module + "/" + enc(c.Name)})
	}
	for _, c := range cd.Commands {
		write(SearchDocument{ID: docID("concommand", c.Module, c.Name), Type: "concommand", Name: c.Name, Project: c.Module, Description: c.Description, URL: base + "/convars-viewer/" + game + "/" + c.Module + "/" + enc(c.Name)})
	}
	designer := map[string]string{}
	for _, ec := range ed.EntityClasses {
		designer[ec.ClassName] = ec.DesignerName
	}
	for _, dm := range ed.Datamaps {
		u := base + "/entity-viewer/" + game + "/" + enc(dm.ClassName)
		write(SearchDocument{ID: docID("entity_class", dm.ClassName), Type: "entity_class", Name: dm.ClassName, Description: designer[dm.ClassName], URL: u})
		for _, m := range dm.Members {
			write(SearchDocument{ID: docID("entity_member", dm.ClassName, m.SchemaName), Type: "entity_member", Name: m.Name, Owner: dm.ClassName, Description: m.SchemaName, URL: u + "#member-" + enc(m.SchemaName)})
		}
		for _, in := range dm.Inputs {
			write(SearchDocument{ID: docID("entity_input", dm.ClassName, in.RawName), Type: "entity_input", Name: in.Name, Owner: dm.ClassName, URL: u + "#input-" + enc(in.RawName)})
		}
		for _, o := range dm.Outputs {
			write(SearchDocument{ID: docID("entity_output", dm.ClassName, o.SchemaName), Type: "entity_output", Name: o.Name, Owner: dm.ClassName, URL: u + "#output-" + enc(o.SchemaName)})
		}
	}
}

func Register(api *server.API) {
	type GlobalInput struct {
		Game string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Q    string `query:"q" maxLength:"256" proto:"2"`
	}
	type GlobalOutput struct {
		Body struct {
			Groups []GlobalSearchGroup `json:"groups" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/search/global", func(ctx context.Context, in *GlobalInput) (*GlobalOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		out := &GlobalOutput{}
		out.Body.Groups = Global(ctx, in.Game, in.Q)
		return out, nil
	}, func(o *server.Operation) { o.Tags = []string{"search"} })

	server.Handle(api, "GET /api/search/export", http.HandlerFunc(export))
}
