package gameevents

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

type Dump struct {
	Events []*Event
}

func GetDump(ctx context.Context, gameID, ref string) (*Dump, error) {
	g, ok := dumps.GetGame(gameID)
	if !ok {
		return nil, errors.New("unknown game: " + gameID)
	}
	return dumps.Cached(ctx, "gameevents:"+gameID+":"+ref, g.Commit(ref, ""), func(ctx context.Context) (*Dump, error) {
		byName := map[string]*Event{}
		var events []*Event
		for _, src := range g.GameEventsPaths {
			content, _ := dumps.Fetch(ctx, dumps.FileURL(g, src.Path, ref))
			for _, ev := range parseFile(string(content)) {
				entry := byName[ev.Name]
				if entry == nil {
					ev.Files = []string{src.File}
					byName[ev.Name] = ev
					events = append(events, ev)
					continue
				}
				if !slices.Contains(entry.Files, src.File) {
					entry.Files = append(entry.Files, src.File)
				}
				if entry.Comment == "" && ev.Comment != "" {
					entry.Comment = ev.Comment
				}
				for _, f := range ev.Fields {
					addField(entry, f)
				}
			}
		}
		sort.SliceStable(events, func(i, j int) bool { return dumps.LocaleCompare(events[i].Name, events[j].Name) < 0 })
		return &Dump{events}, nil
	})
}

func (d *Dump) Find(name string) *Event {
	for _, e := range d.Events {
		if e.Name == name {
			return e
		}
	}
	return nil
}

type GameEventFileItem struct {
	Name       string `json:"name" proto:"1"`
	FieldCount int32  `json:"fieldCount" proto:"2"`
}

type GameEventFileGroup struct {
	File  string              `json:"file" proto:"1"`
	Items []GameEventFileItem `json:"items" proto:"2"`
}

func (d *Dump) Files() []GameEventFileGroup {
	byFile := map[string]*GameEventFileGroup{}
	var out []*GameEventFileGroup
	for _, ev := range d.Events {
		for _, f := range ev.Files {
			g := byFile[f]
			if g == nil {
				g = &GameEventFileGroup{File: f}
				byFile[f] = g
				out = append(out, g)
			}
			g.Items = append(g.Items, GameEventFileItem{ev.Name, int32(len(ev.Fields))})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return dumps.LocaleCompare(out[i].File, out[j].File) < 0 })
	res := make([]GameEventFileGroup, len(out))
	for i, g := range out {
		sort.SliceStable(g.Items, func(a, b int) bool { return dumps.LocaleCompare(g.Items[a].Name, g.Items[b].Name) < 0 })
		res[i] = *g
	}
	return res
}

type GameEventEntry struct {
	Name             string              `json:"name" proto:"1"`
	InterfaceName    string              `json:"interfaceName" proto:"2"`
	Comment          string              `json:"comment" proto:"3"`
	Hash             string              `json:"hash" proto:"4"`
	Files            []string            `json:"files" proto:"5"`
	Fields           []GameEventField    `json:"fields" proto:"6"`
	CSharpProperties []GameEventProperty `json:"csharpProperties" proto:"7"`
}

func Entry(ev *Event) GameEventEntry {
	fields := ev.Fields
	if fields == nil {
		fields = []GameEventField{}
	}
	return GameEventEntry{ev.Name, InterfaceName(ev.Name), ev.Comment, HashHex(ev.Name), ev.Files, fields, Properties(ev)}
}

type GameEventSearchResult struct {
	Name         string   `json:"name" proto:"1"`
	Files        []string `json:"files" proto:"2"`
	MatchedField *string  `json:"matchedField,omitempty" proto:"3"`
	Hash         *string  `json:"hash,omitempty" proto:"4"`
}

type SearchInput struct {
	Game  string `query:"game" required:"true" maxLength:"32" proto:"1"`
	Q     string `query:"q" maxLength:"256" doc:"Event name, C# name, hash or field" proto:"2"`
	Field string `query:"field" maxLength:"256" doc:"Field name" proto:"3"`
	File  string `query:"file" maxLength:"256" doc:"Defining file" proto:"4"`
}

func (d *Dump) Search(in SearchInput) []GameEventSearchResult {
	q := strings.ToLower(strings.TrimSpace(in.Q))
	field := strings.ToLower(strings.TrimSpace(in.Field))
	file := strings.ToLower(strings.TrimSpace(in.File))
	out := []GameEventSearchResult{}
	if q == "" && field == "" && file == "" {
		return out
	}
	hashQuery := strings.TrimPrefix(q, "0x")
	for _, ev := range d.Events {
		if len(out) >= 100 {
			break
		}
		if file != "" && !slices.ContainsFunc(ev.Files, func(f string) bool { return strings.Contains(strings.ToLower(f), file) }) {
			continue
		}
		csName := strings.ToLower(InterfaceName(ev.Name))
		nameMatches := func(needle string) bool {
			return strings.Contains(strings.ToLower(ev.Name), needle) || strings.Contains(csName, needle)
		}
		findField := func(needle string) *string {
			for _, f := range ev.Fields {
				if strings.Contains(strings.ToLower(f.Name), needle) || strings.Contains(strings.ToLower(PascalCase(f.Name)), needle) {
					return &f.Name
				}
			}
			return nil
		}
		if field != "" {
			if m := findField(field); m != nil && (q == "" || nameMatches(q)) {
				out = append(out, GameEventSearchResult{ev.Name, ev.Files, m, nil})
			}
			continue
		}
		if q == "" || nameMatches(q) {
			out = append(out, GameEventSearchResult{Name: ev.Name, Files: ev.Files})
			continue
		}
		if hash := HashHex(ev.Name); strings.Contains(strings.ToLower(hash[2:]), hashQuery) {
			out = append(out, GameEventSearchResult{Name: ev.Name, Files: ev.Files, Hash: &hash})
			continue
		}
		if m := findField(q); m != nil {
			out = append(out, GameEventSearchResult{ev.Name, ev.Files, m, nil})
		}
	}
	return out
}

type GameEventFieldDiffEntry struct {
	FieldName string          `json:"fieldName" proto:"1"`
	Change    string          `json:"change" proto:"2"`
	Before    *GameEventField `json:"before,omitempty" proto:"3"`
	After     *GameEventField `json:"after,omitempty" proto:"4"`
}

type GameEventDiff struct {
	Key            string                    `json:"key" proto:"1"`
	Name           string                    `json:"name" proto:"2"`
	Change         string                    `json:"change" proto:"3"`
	CommentChanged bool                      `json:"commentChanged" proto:"4"`
	BeforeComment  *string                   `json:"beforeComment,omitempty" proto:"5"`
	AfterComment   *string                   `json:"afterComment,omitempty" proto:"6"`
	FieldDiffs     []GameEventFieldDiffEntry `json:"fieldDiffs" proto:"7"`
}

type GameEventsDiff struct {
	Events []GameEventDiff `json:"events" proto:"1"`
}

func diffFields(before, after []GameEventField) []GameEventFieldDiffEntry {
	out := []GameEventFieldDiffEntry{}
	for _, e := range dumps.DiffList(before, after, func(f GameEventField) string { return f.Name },
		func(a, b GameEventField) bool { return a.Type == b.Type && a.Comment == b.Comment }) {
		out = append(out, GameEventFieldDiffEntry{e.Key, e.Change, e.Before, e.After})
	}
	return out
}

func ComputeDiff(before, after *Dump) GameEventsDiff {
	out := GameEventsDiff{Events: []GameEventDiff{}}
	name := func(e *Event) string { return e.Name }
	bk, bm := dumps.Index(before.Events, name)
	ak, am := dumps.Index(after.Events, name)
	for _, k := range dumps.UnionKeys(bk, ak) {
		b, a := bm[k], am[k]
		switch {
		case a == nil:
			out.Events = append(out.Events, GameEventDiff{Key: k, Name: k, Change: "removed", FieldDiffs: diffFields(b.Fields, nil)})
		case b == nil:
			out.Events = append(out.Events, GameEventDiff{Key: k, Name: k, Change: "added", FieldDiffs: diffFields(nil, a.Fields)})
		default:
			fds := diffFields(b.Fields, a.Fields)
			if changed := b.Comment != a.Comment; len(fds) > 0 || changed {
				out.Events = append(out.Events, GameEventDiff{k, k, "changed", changed, &b.Comment, &a.Comment, fds})
			}
		}
	}
	sort.SliceStable(out.Events, func(i, j int) bool {
		x, y := out.Events[i], out.Events[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	return out
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"gameevents"} }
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

	type ModulesOutput struct {
		Body struct {
			Files []GameEventFileGroup `json:"files" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/gameevents/modules", func(ctx context.Context, in *dumps.GameInput) (*ModulesOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		out := &ModulesOutput{}
		out.Body.Files = d.Files()
		return out, nil
	}, tag)

	type EntryInput struct {
		Game string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Name string `query:"name" required:"true" minLength:"1" maxLength:"256" proto:"2"`
	}
	type EntryOutput struct {
		Body GameEventEntry `proto:"1"`
	}
	server.Get(api, "/api/gameevents/entry", func(ctx context.Context, in *EntryInput) (*EntryOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		ev := d.Find(in.Name)
		if ev == nil {
			return nil, dumps.NotFound()
		}
		return &EntryOutput{Entry(ev)}, nil
	}, tag)

	type SearchOutput struct {
		Body struct {
			Results []GameEventSearchResult `json:"results" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/gameevents/search", func(ctx context.Context, in *SearchInput) (*SearchOutput, error) {
		out := &SearchOutput{}
		out.Body.Results = []GameEventSearchResult{}
		if strings.TrimSpace(in.Q+in.Field+in.File) == "" {
			_, err := dumps.MustGame(in.Game)
			return out, err
		}
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		out.Body.Results = d.Search(*in)
		return out, nil
	}, tag)

	type DiffOutput struct {
		Body GameEventsDiff `proto:"1"`
	}
	server.Get(api, "/api/gameevents/diff", func(ctx context.Context, in *dumps.DiffInput) (*DiffOutput, error) {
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

	server.Get(api, "/api/gameevents/versions", func(ctx context.Context, in *dumps.GameInput) (*dumps.VersionsOutput, error) {
		g, err := dumps.MustGame(in.Game)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		merged := []dumps.Version{}
		for _, src := range g.GameEventsPaths {
			vs, err := dumps.Versions(ctx, g, src.Path, "")
			if err != nil {
				return nil, dumps.Unavailable()
			}
			for _, v := range vs {
				if !seen[v.SHA] {
					seen[v.SHA] = true
					merged = append(merged, v)
				}
			}
		}
		at := func(v dumps.Version) time.Time { t, _ := time.Parse(time.RFC3339, v.CommitDate); return t }
		sort.SliceStable(merged, func(i, j int) bool { return at(merged[i]).After(at(merged[j])) })
		out := &dumps.VersionsOutput{}
		out.Body.Versions = merged
		return out, nil
	}, tag)
}
