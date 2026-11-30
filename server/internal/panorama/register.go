package panorama

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

type PanoramaProperty struct {
	Name        string `json:"name" proto:"1"`
	Description string `json:"description" proto:"2"`
}

type Dump struct {
	Properties []PanoramaProperty
}

func GetDump(ctx context.Context, gameID, ref string) (*Dump, error) {
	g, ok := dumps.GetGame(gameID)
	if !ok {
		return nil, errors.New("unknown game: " + gameID)
	}
	return dumps.Cached(ctx, "panorama:"+gameID+":"+ref, g.Commit(ref, ""), func(ctx context.Context) (*Dump, error) {
		raw, err := dumps.FetchJSON[struct {
			Properties map[string]string `json:"properties"`
		}](ctx, dumps.FileURL(g, g.PanoramaPath, ref))
		if err != nil {
			return nil, err
		}
		props := make([]PanoramaProperty, 0, len(raw.Properties))
		for name, desc := range raw.Properties {
			props = append(props, PanoramaProperty{name, desc})
		}
		sort.Slice(props, func(i, j int) bool { return dumps.LocaleCompare(props[i].Name, props[j].Name) < 0 })
		return &Dump{props}, nil
	})
}

func (d *Dump) Find(name string) *PanoramaProperty {
	for i := range d.Properties {
		if d.Properties[i].Name == name {
			return &d.Properties[i]
		}
	}
	return nil
}

type PanoramaSearchResult struct {
	Name    string  `json:"name" proto:"1"`
	Snippet *string `json:"snippet,omitempty" proto:"2"`
}

var (
	tags     = regexp.MustCompile(`<[^>]+>`)
	entities = regexp.MustCompile(`&lt;|&gt;|&quot;|&#39;|&nbsp;|&amp;`)
	spaces   = regexp.MustCompile(`\s+`)
)

func Snippet(desc string) *string {
	plain := strings.TrimSpace(spaces.ReplaceAllString(entities.ReplaceAllString(tags.ReplaceAllString(desc, " "), " "), " "))
	if plain == "" {
		return nil
	}
	if r := []rune(plain); len(r) > 80 {
		plain = string(r[:80]) + "..."
	}
	return &plain
}

func (d *Dump) Search(q string) []PanoramaSearchResult {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []PanoramaSearchResult{}
	if q == "" {
		return out
	}
	for _, p := range d.Properties {
		if len(out) >= 100 {
			break
		}
		if strings.Contains(strings.ToLower(p.Name), q) {
			out = append(out, PanoramaSearchResult{p.Name, Snippet(p.Description)})
		}
	}
	return out
}

type PanoramaPropertyDiff struct {
	Key    string  `json:"key" proto:"1"`
	Name   string  `json:"name" proto:"2"`
	Change string  `json:"change" proto:"3"`
	Before *string `json:"before,omitempty" proto:"4"`
	After  *string `json:"after,omitempty" proto:"5"`
}

type PanoramaDiff struct {
	Properties []PanoramaPropertyDiff `json:"properties" proto:"1"`
}

func ComputeDiff(before, after *Dump) PanoramaDiff {
	out := PanoramaDiff{Properties: []PanoramaPropertyDiff{}}
	for _, e := range dumps.DiffList(before.Properties, after.Properties, func(p PanoramaProperty) string { return p.Name },
		func(a, b PanoramaProperty) bool { return a.Description == b.Description }) {
		d := PanoramaPropertyDiff{Key: e.Key, Name: e.Key, Change: e.Change}
		if e.Before != nil {
			d.Before = &e.Before.Description
		}
		if e.After != nil {
			d.After = &e.After.Description
		}
		out.Properties = append(out.Properties, d)
	}
	sort.SliceStable(out.Properties, func(i, j int) bool {
		x, y := out.Properties[i], out.Properties[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	return out
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"panorama"} }
	load := func(ctx context.Context, game string) (*Dump, error) {
		if _, err := dumps.MustGame(game); err != nil {
			return nil, err
		}
		d, err := GetDump(ctx, game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		return d, nil
	}

	type ListOutput struct {
		Body struct {
			Names []string `json:"names" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/panorama/list", func(ctx context.Context, in *dumps.GameInput) (*ListOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		out := &ListOutput{}
		out.Body.Names = make([]string, len(d.Properties))
		for i, p := range d.Properties {
			out.Body.Names[i] = p.Name
		}
		return out, nil
	}, tag)

	type EntryInput struct {
		Game string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Name string `query:"name" required:"true" minLength:"1" maxLength:"256" proto:"2"`
	}
	type EntryOutput struct {
		Body PanoramaProperty `proto:"1"`
	}
	server.Get(api, "/api/panorama/entry", func(ctx context.Context, in *EntryInput) (*EntryOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		p := d.Find(in.Name)
		if p == nil {
			return nil, dumps.NotFound()
		}
		return &EntryOutput{*p}, nil
	}, tag)

	type SearchInput struct {
		Game string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Q    string `query:"q" maxLength:"256" proto:"2"`
	}
	type SearchOutput struct {
		Body struct {
			Results []PanoramaSearchResult `json:"results" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/panorama/search", func(ctx context.Context, in *SearchInput) (*SearchOutput, error) {
		out := &SearchOutput{}
		out.Body.Results = []PanoramaSearchResult{}
		if strings.TrimSpace(in.Q) == "" {
			_, err := dumps.MustGame(in.Game)
			return out, err
		}
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		out.Body.Results = d.Search(in.Q)
		return out, nil
	}, tag)

	type DiffOutput struct {
		Body PanoramaDiff `proto:"1"`
	}
	server.Get(api, "/api/panorama/diff", func(ctx context.Context, in *dumps.DiffInput) (*DiffOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		b, err := GetDump(ctx, in.Game, in.From)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		a, err := GetDump(ctx, in.Game, in.To)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		return &DiffOutput{ComputeDiff(b, a)}, nil
	}, tag)

	server.Get(api, "/api/panorama/versions", dumps.VersionsHandler(func(g dumps.Game) string { return g.PanoramaPath }, dumps.NoSince), tag)
}
