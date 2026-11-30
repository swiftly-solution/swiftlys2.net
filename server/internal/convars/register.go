package convars

import (
	"context"
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

type Attributes struct {
	HasCallback           bool `json:"has_callback" proto:"1"`
	HasCompletionCallback bool `json:"has_completion_callback" proto:"2"`
	HasDefault            bool `json:"has_default" proto:"3"`
	HasMax                bool `json:"has_max" proto:"4"`
	HasMin                bool `json:"has_min" proto:"5"`
}

func (a Attributes) keys() []string {
	out := []string{}
	for _, kv := range []struct {
		k  string
		on bool
	}{{"has_callback", a.HasCallback}, {"has_completion_callback", a.HasCompletionCallback}, {"has_default", a.HasDefault}, {"has_max", a.HasMax}, {"has_min", a.HasMin}} {
		if kv.on {
			out = append(out, kv.k)
		}
	}
	return out
}

type ConVar struct {
	Name        string     `json:"name" proto:"1"`
	Module      string     `json:"module" proto:"2"`
	Description string     `json:"description" proto:"3"`
	Default     *string    `json:"default,omitempty" proto:"4"`
	Min         *string    `json:"min,omitempty" proto:"5"`
	Max         *string    `json:"max,omitempty" proto:"6"`
	Flags       []string   `json:"flags" proto:"7"`
	Attributes  Attributes `json:"attributes" proto:"8"`
	Datatype    *string    `json:"datatype,omitempty" proto:"9"`
	DatatypeRaw *int32     `json:"datatype_raw,omitempty" proto:"10"`
}

type ConCommand struct {
	Name        string     `json:"name" proto:"1"`
	Module      string     `json:"module" proto:"2"`
	Description string     `json:"description" proto:"3"`
	Flags       []string   `json:"flags" proto:"4"`
	Attributes  Attributes `json:"attributes" proto:"5"`
}

type Dump struct {
	Convars  []ConVar
	Commands []ConCommand
}

func GetDump(ctx context.Context, gameID, ref string) (*Dump, error) {
	g, ok := dumps.GetGame(gameID)
	if !ok {
		return nil, errors.New("unknown game: " + gameID)
	}
	return dumps.Cached(ctx, "convars:"+gameID+":"+ref, g.Commit(ref, ""), func(ctx context.Context) (*Dump, error) {
		cv, err := dumps.FetchJSON[[]ConVar](ctx, dumps.FileURL(g, g.ConvarsPath, ref))
		if err != nil {
			return nil, err
		}
		cc, err := dumps.FetchJSON[[]ConCommand](ctx, dumps.FileURL(g, g.CommandsPath, ref))
		if err != nil {
			return nil, err
		}
		if cv == nil || cc == nil {
			return nil, errors.New("convars dump response has unexpected shape")
		}
		for i := range cv {
			cv[i].Flags = nonNil(cv[i].Flags)
		}
		for i := range cc {
			cc[i].Flags = nonNil(cc[i].Flags)
		}
		return &Dump{cv, cc}, nil
	})
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

type ConvarModuleItem struct {
	Name  string   `json:"name" proto:"1"`
	Kind  string   `json:"kind" proto:"2"`
	Flags []string `json:"flags" proto:"3"`
	Attrs []string `json:"attrs" proto:"4"`
}

type ConvarModule struct {
	Module string             `json:"module" proto:"1"`
	Items  []ConvarModuleItem `json:"items" proto:"2"`
}

func (d *Dump) Modules() []ConvarModule {
	byModule := map[string]*ConvarModule{}
	var order []string
	add := func(module string, it ConvarModuleItem) {
		m := byModule[module]
		if m == nil {
			m = &ConvarModule{Module: module}
			byModule[module] = m
			order = append(order, module)
		}
		m.Items = append(m.Items, it)
	}
	for _, c := range d.Convars {
		add(c.Module, ConvarModuleItem{c.Name, "convar", c.Flags, c.Attributes.keys()})
	}
	for _, c := range d.Commands {
		add(c.Module, ConvarModuleItem{c.Name, "concommand", c.Flags, c.Attributes.keys()})
	}
	out := make([]ConvarModule, 0, len(order))
	for _, k := range order {
		m := byModule[k]
		sort.SliceStable(m.Items, func(i, j int) bool { return dumps.LocaleCompare(m.Items[i].Name, m.Items[j].Name) < 0 })
		out = append(out, *m)
	}
	sort.SliceStable(out, func(i, j int) bool { return dumps.LocaleCompare(out[i].Module, out[j].Module) < 0 })
	return out
}

type ConvarEntry struct {
	Kind        string     `json:"kind" proto:"1"`
	Name        string     `json:"name" proto:"2"`
	Module      string     `json:"module" proto:"3"`
	Description string     `json:"description" proto:"4"`
	Default     *string    `json:"default,omitempty" proto:"5"`
	Min         *string    `json:"min,omitempty" proto:"6"`
	Max         *string    `json:"max,omitempty" proto:"7"`
	Flags       []string   `json:"flags" proto:"8"`
	Attributes  Attributes `json:"attributes" proto:"9"`
	Datatype    *string    `json:"datatype,omitempty" proto:"10"`
	DatatypeRaw *int32     `json:"datatype_raw,omitempty" proto:"11"`
}

func (d *Dump) Find(module, name string) *ConvarEntry {
	for _, c := range d.Convars {
		if c.Module == module && c.Name == name {
			return &ConvarEntry{"convar", c.Name, c.Module, c.Description, c.Default, c.Min, c.Max, c.Flags, c.Attributes, c.Datatype, c.DatatypeRaw}
		}
	}
	for _, c := range d.Commands {
		if c.Module == module && c.Name == name {
			return &ConvarEntry{"concommand", c.Name, c.Module, c.Description, nil, nil, nil, c.Flags, c.Attributes, nil, nil}
		}
	}
	return nil
}

type ConvarSearchResult struct {
	Name   string `json:"name" proto:"1"`
	Module string `json:"module" proto:"2"`
	Kind   string `json:"kind" proto:"3"`
}

func (d *Dump) Search(q string) []ConvarSearchResult {
	q = strings.ToLower(strings.TrimSpace(q))
	out := []ConvarSearchResult{}
	if q == "" {
		return out
	}
	for _, c := range d.Convars {
		if len(out) >= 50 {
			return out
		}
		if strings.Contains(strings.ToLower(c.Name), q) {
			out = append(out, ConvarSearchResult{c.Name, c.Module, "convar"})
		}
	}
	for _, c := range d.Commands {
		if len(out) >= 50 {
			return out
		}
		if strings.Contains(strings.ToLower(c.Name), q) {
			out = append(out, ConvarSearchResult{c.Name, c.Module, "concommand"})
		}
	}
	return out
}

type ConVarDiff struct {
	Key    string  `json:"key" proto:"1"`
	Module string  `json:"module" proto:"2"`
	Name   string  `json:"name" proto:"3"`
	Change string  `json:"change" proto:"4"`
	Before *ConVar `json:"before,omitempty" proto:"5"`
	After  *ConVar `json:"after,omitempty" proto:"6"`
}

type ConCommandDiff struct {
	Key    string      `json:"key" proto:"1"`
	Module string      `json:"module" proto:"2"`
	Name   string      `json:"name" proto:"3"`
	Change string      `json:"change" proto:"4"`
	Before *ConCommand `json:"before,omitempty" proto:"5"`
	After  *ConCommand `json:"after,omitempty" proto:"6"`
}

type ConvarsDiff struct {
	Convars  []ConVarDiff     `json:"convars" proto:"1"`
	Commands []ConCommandDiff `json:"commands" proto:"2"`
}

func sameFlags(a, b []string) bool {
	x, y := slices.Clone(a), slices.Clone(b)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(x, y)
}

func eqPtr(a, b *string) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

func ComputeDiff(before, after *Dump) ConvarsDiff {
	out := ConvarsDiff{Convars: []ConVarDiff{}, Commands: []ConCommandDiff{}}
	for _, e := range dumps.DiffList(before.Convars, after.Convars, func(c ConVar) string { return c.Module + "::" + c.Name },
		func(a, b ConVar) bool {
			return a.Description == b.Description && eqPtr(a.Default, b.Default) && eqPtr(a.Min, b.Min) && eqPtr(a.Max, b.Max) &&
				sameFlags(a.Flags, b.Flags) && a.Attributes == b.Attributes
		}) {
		c := e.After
		if c == nil {
			c = e.Before
		}
		out.Convars = append(out.Convars, ConVarDiff{e.Key, c.Module, c.Name, e.Change, e.Before, e.After})
	}
	for _, e := range dumps.DiffList(before.Commands, after.Commands, func(c ConCommand) string { return c.Module + "::" + c.Name },
		func(a, b ConCommand) bool {
			return a.Description == b.Description && sameFlags(a.Flags, b.Flags) && a.Attributes == b.Attributes
		}) {
		c := e.After
		if c == nil {
			c = e.Before
		}
		out.Commands = append(out.Commands, ConCommandDiff{e.Key, c.Module, c.Name, e.Change, e.Before, e.After})
	}
	sort.SliceStable(out.Convars, func(i, j int) bool {
		x, y := out.Convars[i], out.Convars[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	sort.SliceStable(out.Commands, func(i, j int) bool {
		x, y := out.Commands[i], out.Commands[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	return out
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"convars"} }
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
			Modules []ConvarModule `json:"modules" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/convars/modules", func(ctx context.Context, in *dumps.GameInput) (*ModulesOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		out := &ModulesOutput{}
		out.Body.Modules = d.Modules()
		return out, nil
	}, tag)

	type FacetsOutput struct {
		Body struct {
			Modules []string `json:"modules" proto:"1"`
			Flags   []string `json:"flags" proto:"2"`
		} `proto:"1"`
	}
	server.Get(api, "/api/convars/facets", func(ctx context.Context, in *dumps.GameInput) (*FacetsOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		modules, flags := map[string]bool{}, map[string]bool{}
		add := func(module string, fs []string) {
			modules[module] = true
			for _, f := range fs {
				flags[f] = true
			}
		}
		for _, c := range d.Convars {
			add(c.Module, c.Flags)
		}
		for _, c := range d.Commands {
			add(c.Module, c.Flags)
		}
		out := &FacetsOutput{}
		out.Body.Modules, out.Body.Flags = sortedKeys(modules), sortedKeys(flags)
		return out, nil
	}, tag)

	type EntryInput struct {
		Game   string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Module string `query:"module" required:"true" minLength:"1" maxLength:"128" proto:"2"`
		Name   string `query:"name" required:"true" minLength:"1" maxLength:"256" proto:"3"`
	}
	type EntryOutput struct {
		Body ConvarEntry `proto:"1"`
	}
	server.Get(api, "/api/convars/entry", func(ctx context.Context, in *EntryInput) (*EntryOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		e := d.Find(in.Module, in.Name)
		if e == nil {
			return nil, dumps.NotFound()
		}
		return &EntryOutput{*e}, nil
	}, tag)

	type SearchInput struct {
		Game string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Q    string `query:"q" maxLength:"256" proto:"2"`
	}
	type SearchOutput struct {
		Body struct {
			Results []ConvarSearchResult `json:"results" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/convars/search", func(ctx context.Context, in *SearchInput) (*SearchOutput, error) {
		out := &SearchOutput{}
		out.Body.Results = []ConvarSearchResult{}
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
		Body ConvarsDiff `proto:"1"`
	}
	server.Get(api, "/api/convars/diff", func(ctx context.Context, in *dumps.DiffInput) (*DiffOutput, error) {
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

	server.Get(api, "/api/convars/versions", dumps.VersionsHandler(
		func(g dumps.Game) string { return g.ConvarsPath },
		func(g dumps.Game) string { return g.ConvarsVersionsSince }), tag)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
