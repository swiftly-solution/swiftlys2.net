package docs

import (
	"context"
	"regexp"
	"strings"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/apidocs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/convars"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/gameevents"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/github"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/protobuf"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/schema"
)

type DocsNavItem struct {
	Slug     string        `json:"slug" proto:"1"`
	Title    string        `json:"title" proto:"2"`
	Children []DocsNavItem `json:"children,omitempty" proto:"3"`
}

func navTree(m Meta, prefix string, titles map[string]string) []DocsNavItem {
	out := make([]DocsNavItem, len(m))
	for i, e := range m {
		slug := e.Key
		if prefix != "" {
			slug = prefix + "/" + e.Key
		}
		title := e.Title
		if title == "" {
			title = e.Key
		}
		if t := titles[e.Page]; e.Page != "" && t != "" {
			title = t
		}
		out[i] = DocsNavItem{Slug: slug, Title: title}
		if e.Children != nil {
			out[i].Children = navTree(e.Children, slug, titles)
		}
	}
	return out
}

type DocsSearchResult struct {
	Slug    string  `json:"slug" proto:"1"`
	Title   string  `json:"title" proto:"2"`
	Heading *string `json:"heading,omitempty" proto:"3"`
	Anchor  *string `json:"anchor,omitempty" proto:"4"`
	Snippet string  `json:"snippet" proto:"5"`
}

var (
	h2Re      = regexp.MustCompile(`^##\s+(.+)$`)
	h1Re      = regexp.MustCompile(`^#\s+(.+)$`)
	htmlTagRe = regexp.MustCompile(`<[^>]+>`)
	ticksRe   = regexp.MustCompile("`+")
	markRe    = regexp.MustCompile(`[*_#>]`)
	mdLinkRe  = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	wsRe      = regexp.MustCompile(`\s+`)
)

func cleanText(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = ticksRe.ReplaceAllString(s, "")
	s = markRe.ReplaceAllString(s, " ")
	s = mdLinkRe.ReplaceAllString(s, "$1")
	return strings.TrimSpace(wsRe.ReplaceAllString(s, " "))
}

func Search(ctx context.Context, q string) ([]DocsSearchResult, error) {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []DocsSearchResult{}
	if q == "" {
		return out, nil
	}
	m, err := GetMeta(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range Flatten(m, "") {
		if len(out) >= 20 {
			break
		}
		src, err := PageSource(ctx, p.Page)
		if err != nil {
			continue
		}
		title := FrontmatterTitle(src)
		if title == "" {
			title = p.Slug
		}
		slugger := Slugger{}
		var heading, anchor *string
		inCode, inFront := false, false
		for _, raw := range strings.Split(src, "\n") {
			line := strings.TrimSpace(raw)
			if line == "---" {
				inFront = !inFront
				continue
			}
			if inFront {
				continue
			}
			if strings.HasPrefix(line, "```") {
				inCode = !inCode
				continue
			}
			if inCode || line == "" {
				continue
			}
			hm := h2Re.FindStringSubmatch(line)
			if hm == nil {
				hm = h1Re.FindStringSubmatch(line)
			}
			if hm != nil {
				text := strings.TrimSpace(hm[1])
				id := slugger.Slug(text)
				heading, anchor = &text, &id
				if strings.Contains(strings.ToLower(text), q) {
					out = append(out, DocsSearchResult{p.Slug, title, heading, anchor, text})
					if len(out) >= 20 {
						break
					}
				}
				continue
			}
			cleaned := cleanText(line)
			if cleaned == "" || !strings.Contains(strings.ToLower(cleaned), q) {
				continue
			}
			if r := []rune(cleaned); len(r) > 160 {
				cleaned = string(r[:160]) + "…"
			}
			out = append(out, DocsSearchResult{p.Slug, title, heading, anchor, cleaned})
			if len(out) >= 20 {
				break
			}
		}
	}
	return out, nil
}

type DocRef struct {
	Href  string `json:"href" proto:"1"`
	Label string `json:"label" proto:"2"`
}

func viewerHref(viewer, game string, parts ...string) string {
	for i, p := range parts {
		parts[i] = dumps.EncodeURIComponent(p)
	}
	return "/" + viewer + "/" + game + "/" + strings.Join(parts, "/")
}

func ResolveRef(ctx context.Context, kind, name, member, game string) *DocRef {
	switch kind {
	case "schema":
		d, err := schema.GetDump(ctx, game, dumps.LatestRef)
		if err != nil {
			return nil
		}
		if l := d.Resolve(name, "server"); l != nil {
			return &DocRef{viewerHref("schema-viewer", game, l.Project, name), name}
		}
	case "entity":
		d, err := schema.GetEntitiesDump(ctx, game, dumps.LatestRef)
		if err == nil && d.Datamap(name) != nil {
			return &DocRef{viewerHref("entity-viewer", game, name), name}
		}
	case "protobuf":
		d, err := protobuf.GetDump(ctx, game, dumps.LatestRef)
		if err != nil {
			return nil
		}
		if l := d.Resolve(name); l != nil {
			return &DocRef{viewerHref("protobuf-viewer", game, l.File, l.Name), name}
		}
	case "gameevent":
		d, err := gameevents.GetDump(ctx, game, dumps.LatestRef)
		if err == nil && d.Find(name) != nil {
			return &DocRef{viewerHref("gameevents-viewer", game, name), name}
		}
	case "convar":
		d, err := convars.GetDump(ctx, game, dumps.LatestRef)
		if err != nil {
			return nil
		}
		for _, c := range d.Convars {
			if c.Name == name {
				return &DocRef{viewerHref("convars-viewer", game, c.Module, name), name}
			}
		}
		for _, c := range d.Commands {
			if c.Name == name {
				return &DocRef{viewerHref("convars-viewer", game, c.Module, name), name}
			}
		}
	case "api":
		for _, branch := range apidocs.Branches {
			d, err := apidocs.GetDump(ctx, branch)
			if err != nil {
				continue
			}
			link, t, ok := d.ByName(name)
			if !ok {
				continue
			}
			anchor, label := "", name
			if member != "" {
				label = name + "." + member
			members:
				for _, list := range t.MemberLists() {
					for _, m := range list {
						if strings.EqualFold(m.Name, member) {
							anchor = "#" + apidocs.Slugify(m.UID)
							break members
						}
					}
				}
			}
			return &DocRef{apidocs.Href(branch, link) + anchor, label}
		}
	}
	return nil
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"docs"} }

	type NavOutput struct {
		Body struct {
			Items []DocsNavItem `json:"items" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/docs/nav", func(ctx context.Context, _ *struct{}) (*NavOutput, error) {
		m, err := GetMeta(ctx)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		out := &NavOutput{}
		out.Body.Items = navTree(m, "", Titles(ctx, Flatten(m, "")))
		return out, nil
	}, tag)

	type PageInput struct {
		Slug string `query:"slug" required:"true" minLength:"1" maxLength:"512" doc:"Page slug, _index for the docs home" proto:"1"`
	}
	type PageOutput struct {
		Body struct {
			Slug       string                         `json:"slug" proto:"1"`
			Title      string                         `json:"title" proto:"2"`
			Content    string                         `json:"content" proto:"3"`
			CodeBlocks []string                       `json:"codeBlocks" proto:"4"`
			Refs       map[string]DocRef              `json:"refs" proto:"5"`
			Downloads  map[string]github.DownloadLink `json:"downloads" proto:"6"`
		} `proto:"1"`
	}
	server.Get(api, "/api/docs/page", func(ctx context.Context, in *PageInput) (*PageOutput, error) {
		r, ok, err := Render(ctx, in.Slug)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		if !ok {
			return nil, dumps.NotFound()
		}
		out := &PageOutput{}
		out.Body.Slug, out.Body.Title, out.Body.Content = r.Slug, r.Title, r.Content
		out.Body.CodeBlocks, out.Body.Refs, out.Body.Downloads = r.CodeBlocks, r.Refs, r.Downloads
		if out.Body.CodeBlocks == nil {
			out.Body.CodeBlocks = []string{}
		}
		if out.Body.Downloads == nil {
			out.Body.Downloads = map[string]github.DownloadLink{}
		}
		if out.Body.Refs == nil {
			out.Body.Refs = map[string]DocRef{}
		}
		return out, nil
	}, tag)

	type SearchInput struct {
		Q string `query:"q" maxLength:"256" proto:"1"`
	}
	type SearchOutput struct {
		Body struct {
			Results []DocsSearchResult `json:"results" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/docs/search", func(ctx context.Context, in *SearchInput) (*SearchOutput, error) {
		res, err := Search(ctx, in.Q)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		out := &SearchOutput{}
		out.Body.Results = res
		return out, nil
	}, tag)
}
