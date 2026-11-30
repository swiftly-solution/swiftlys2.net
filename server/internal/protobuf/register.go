package protobuf

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

const allFolder = "all"

type File struct {
	FileName string
	Modules  []string
	ParsedFile
}

type Dump struct {
	Files []*File

	once        sync.Once
	byQualified map[string]*ProtobufLink
	byLast      map[string][]*ProtobufLink
}

type ProtobufLink struct {
	File string `json:"file" proto:"1"`
	Kind string `json:"kind" proto:"2"`
	Name string `json:"name" proto:"3"`
}

func GetDump(ctx context.Context, gameID, ref string) (*Dump, error) {
	g, ok := dumps.GetGame(gameID)
	if !ok {
		return nil, errors.New("unknown game: " + gameID)
	}
	return dumps.Cached(ctx, "protobuf:"+gameID+":"+ref, g.Commit(ref, ""), func(ctx context.Context) (*Dump, error) {
		tree, err := dumps.FetchJSON[struct {
			Tree []struct {
				Path string `json:"path"`
				Type string `json:"type"`
			} `json:"tree"`
		}](ctx, fmt.Sprintf("https://api.github.com/repos/%s/%s/git/trees/%s?recursive=1", g.RepoOwner, g.RepoName, ref))
		if err != nil {
			return nil, fmt.Errorf("protobuf tree: %w", err)
		}
		prefix := g.ProtobufsPath + "/"
		modules := map[string][]string{}
		var names []string
		for _, e := range tree.Tree {
			if e.Type != "blob" || !strings.HasPrefix(e.Path, prefix) || !strings.HasSuffix(e.Path, ".proto") {
				continue
			}
			folder, name, ok := strings.Cut(strings.TrimPrefix(e.Path, prefix), "/")
			if !ok {
				continue
			}
			if folder == allFolder {
				names = append(names, name)
			} else if !slices.Contains(modules[name], folder) {
				modules[name] = append(modules[name], folder)
			}
		}

		files := make([]*File, len(names))
		var wg sync.WaitGroup
		sem := make(chan struct{}, 16)
		for i, name := range names {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				src, _ := dumps.Fetch(ctx, dumps.FileURL(g, prefix+allFolder+"/"+name, ref))
				mods := slices.Clone(modules[name])
				slices.Sort(mods)
				if mods == nil {
					mods = []string{}
				}
				files[i] = &File{name, mods, ParseFile(string(src))}
			}()
		}
		wg.Wait()
		sort.SliceStable(files, func(i, j int) bool { return dumps.LocaleCompare(files[i].FileName, files[j].FileName) < 0 })
		return &Dump{Files: files}, nil
	})
}

func (d *Dump) index() {
	d.once.Do(func() {
		d.byQualified, d.byLast = map[string]*ProtobufLink{}, map[string][]*ProtobufLink{}
		add := func(name string, l *ProtobufLink) {
			d.byQualified[name] = l
			last := name[strings.LastIndex(name, ".")+1:]
			d.byLast[last] = append(d.byLast[last], l)
		}
		for _, f := range d.Files {
			for _, m := range f.Messages {
				add(m.Name, &ProtobufLink{f.FileName, "message", m.Name})
			}
			for _, e := range f.Enums {
				add(e.Name, &ProtobufLink{f.FileName, "enum", e.Name})
			}
		}
	})
}

func (d *Dump) Resolve(raw string) *ProtobufLink {
	if scalarTypes[raw] {
		return nil
	}
	d.index()
	stripped := strings.TrimLeft(raw, ".")
	if l := d.byQualified[stripped]; l != nil {
		return l
	}
	if c := d.byLast[stripped[strings.LastIndex(stripped, ".")+1:]]; len(c) == 1 {
		return c[0]
	}
	return nil
}

func (d *Dump) File(name string) *File {
	for _, f := range d.Files {
		if f.FileName == name {
			return f
		}
	}
	return nil
}

type ProtobufModuleItem struct {
	File string `json:"file" proto:"1"`
	Name string `json:"name" proto:"2"`
	Kind string `json:"kind" proto:"3"`
}

type ProtobufModule struct {
	Module string               `json:"module" proto:"1"`
	Items  []ProtobufModuleItem `json:"items" proto:"2"`
}

func (d *Dump) Modules() []ProtobufModule {
	byModule := map[string][]ProtobufModuleItem{}
	for _, f := range d.Files {
		var items []ProtobufModuleItem
		for _, m := range f.Messages {
			items = append(items, ProtobufModuleItem{f.FileName, m.Name, "message"})
		}
		for _, e := range f.Enums {
			items = append(items, ProtobufModuleItem{f.FileName, e.Name, "enum"})
		}
		mods := f.Modules
		if len(mods) == 0 {
			mods = []string{"(unassigned)"}
		}
		for _, m := range mods {
			byModule[m] = append(byModule[m], items...)
		}
	}
	out := make([]ProtobufModule, 0, len(byModule))
	for m, items := range byModule {
		sort.SliceStable(items, func(i, j int) bool {
			if c := dumps.LocaleCompare(items[i].Name, items[j].Name); c != 0 {
				return c < 0
			}
			return dumps.LocaleCompare(items[i].File, items[j].File) < 0
		})
		out = append(out, ProtobufModule{m, items})
	}
	sort.Slice(out, func(i, j int) bool { return dumps.LocaleCompare(out[i].Module, out[j].Module) < 0 })
	return out
}

type ProtobufFieldPayload struct {
	Name         string        `json:"name" proto:"1"`
	Number       int32         `json:"number" proto:"2"`
	Label        string        `json:"label" proto:"3"`
	Type         string        `json:"type" proto:"4"`
	TypeLink     *ProtobufLink `json:"typeLink,omitempty" proto:"5"`
	DefaultValue *string       `json:"defaultValue,omitempty" proto:"6"`
	CSName       string        `json:"csName" proto:"7"`
	CSType       CSharpType    `json:"csType" proto:"8"`
}

type ProtobufEntry struct {
	Kind       string                 `json:"kind" enum:"message,enum" proto:"1"`
	Name       string                 `json:"name" proto:"2"`
	CSharpName string                 `json:"csharpName" proto:"3"`
	File       string                 `json:"file" proto:"4"`
	Modules    []string               `json:"modules" proto:"5"`
	Fields     []ProtobufFieldPayload `json:"fields" proto:"6"`
	MessageID  *int32                 `json:"messageId,omitempty" proto:"7"`
	Values     []ProtoEnumValue       `json:"values" proto:"8"`
}

func (d *Dump) Entry(fileName, name string) *ProtobufEntry {
	f := d.File(fileName)
	if f == nil {
		return nil
	}
	for _, m := range f.Messages {
		if m.Name != name {
			continue
		}
		e := &ProtobufEntry{Kind: "message", Name: m.Name, CSharpName: CSharpName(m.Name), File: f.FileName,
			Modules: f.Modules, Fields: []ProtobufFieldPayload{}, Values: []ProtoEnumValue{}}
		if !strings.Contains(m.Name, ".") {
			if id, ok := NetMessageIDs(f)[m.Name]; ok {
				e.MessageID = &id
			}
		}
		for _, fl := range m.Fields {
			e.Fields = append(e.Fields, ProtobufFieldPayload{fl.Name, fl.Number, fl.Label, fl.Type, d.Resolve(fl.Type),
				fl.DefaultValue, CSharpFieldName(fl.Name), d.csharpType(fl)})
		}
		return e
	}
	for _, en := range f.Enums {
		if en.Name == name {
			values := en.Values
			if values == nil {
				values = []ProtoEnumValue{}
			}
			return &ProtobufEntry{Kind: "enum", Name: en.Name, CSharpName: CSharpName(en.Name), File: f.FileName,
				Modules: f.Modules, Fields: []ProtobufFieldPayload{}, Values: values}
		}
	}
	return nil
}

type ProtobufSearchResult struct {
	File         string   `json:"file" proto:"1"`
	Modules      []string `json:"modules" proto:"2"`
	Name         string   `json:"name" proto:"3"`
	Kind         string   `json:"kind" proto:"4"`
	MatchedField *string  `json:"matchedField,omitempty" proto:"5"`
	MessageID    *int32   `json:"messageId,omitempty" proto:"6"`
}

type SearchInput struct {
	Game   string `query:"game" required:"true" maxLength:"32" proto:"1"`
	Q      string `query:"q" maxLength:"256" doc:"Name, C# name, message id or field" proto:"2"`
	Kind   string `query:"kind" maxLength:"16" doc:"message or enum" proto:"3"`
	File   string `query:"file" maxLength:"256" proto:"4"`
	Module string `query:"module" maxLength:"128" proto:"5"`
}

var digits = regexp.MustCompile(`^\d+$`)

func (d *Dump) Search(in SearchInput) []ProtobufSearchResult {
	q := strings.ToLower(strings.TrimSpace(in.Q))
	kind := in.Kind
	if kind != "message" && kind != "enum" {
		kind = ""
	}
	file := strings.ToLower(strings.TrimSpace(in.File))
	module := strings.ToLower(strings.TrimSpace(in.Module))
	out := []ProtobufSearchResult{}
	if q == "" && kind == "" && file == "" && module == "" {
		return out
	}
	numeric := digits.MatchString(q)
	for _, f := range d.Files {
		if file != "" && !strings.Contains(strings.ToLower(f.FileName), file) {
			continue
		}
		if module != "" && !slices.ContainsFunc(f.Modules, func(m string) bool { return strings.ToLower(m) == module }) {
			continue
		}
		var ids map[string]int32
		if numeric {
			ids = NetMessageIDs(f)
		}
		idOf := func(name string) *int32 {
			if id, ok := ids[name]; ok {
				return &id
			}
			return nil
		}
		result := func(name, kind string) ProtobufSearchResult {
			return ProtobufSearchResult{File: f.FileName, Modules: f.Modules, Name: name, Kind: kind}
		}
		if kind == "" || kind == "message" {
			for _, m := range f.Messages {
				if len(out) >= 100 {
					return out
				}
				r := result(m.Name, "message")
				switch {
				case q == "":
				case strings.Contains(strings.ToLower(m.Name), q) || strings.Contains(strings.ToLower(CSharpName(m.Name)), q):
					r.MessageID = idOf(m.Name)
				case idOf(m.Name) != nil && strings.Contains(strconv.Itoa(int(*idOf(m.Name))), q):
					r.MessageID = idOf(m.Name)
				default:
					i := slices.IndexFunc(m.Fields, func(fl ProtoField) bool {
						return strings.Contains(strings.ToLower(fl.Name), q) || strings.Contains(strings.ToLower(CSharpFieldName(fl.Name)), q)
					})
					if i < 0 {
						continue
					}
					r.MatchedField = &m.Fields[i].Name
				}
				out = append(out, r)
			}
		}
		if kind == "" || kind == "enum" {
			for _, e := range f.Enums {
				if len(out) >= 100 {
					return out
				}
				if q == "" || strings.Contains(strings.ToLower(e.Name), q) || strings.Contains(strings.ToLower(CSharpName(e.Name)), q) {
					out = append(out, result(e.Name, "enum"))
				}
			}
		}
	}
	return out
}

type ProtoFieldDiffEntry struct {
	FieldName string      `json:"fieldName" proto:"1"`
	Change    string      `json:"change" proto:"2"`
	Before    *ProtoField `json:"before,omitempty" proto:"3"`
	After     *ProtoField `json:"after,omitempty" proto:"4"`
}

type ProtobufMessageDiff struct {
	Key        string                `json:"key" proto:"1"`
	File       string                `json:"file" proto:"2"`
	Name       string                `json:"name" proto:"3"`
	Change     string                `json:"change" proto:"4"`
	FieldDiffs []ProtoFieldDiffEntry `json:"fieldDiffs" proto:"5"`
}

type EnumValueDiffEntry struct {
	ValueName string          `json:"valueName" proto:"1"`
	Change    string          `json:"change" proto:"2"`
	Before    *ProtoEnumValue `json:"before,omitempty" proto:"3"`
	After     *ProtoEnumValue `json:"after,omitempty" proto:"4"`
}

type ProtobufEnumDiff struct {
	Key        string               `json:"key" proto:"1"`
	File       string               `json:"file" proto:"2"`
	Name       string               `json:"name" proto:"3"`
	Change     string               `json:"change" proto:"4"`
	ValueDiffs []EnumValueDiffEntry `json:"valueDiffs" proto:"5"`
}

type ProtobufDiff struct {
	Messages []ProtobufMessageDiff `json:"messages" proto:"1"`
	Enums    []ProtobufEnumDiff    `json:"enums" proto:"2"`
}

type keyed[T any] struct {
	key, file string
	items     []T
}

func ComputeDiff(before, after *Dump) ProtobufDiff {
	collect := func(d *Dump) ([]keyed[ProtoField], []keyed[ProtoEnumValue]) {
		var ms []keyed[ProtoField]
		var es []keyed[ProtoEnumValue]
		for _, f := range d.Files {
			for _, m := range f.Messages {
				ms = append(ms, keyed[ProtoField]{f.FileName + "::" + m.Name, f.FileName, m.Fields})
			}
			for _, e := range f.Enums {
				es = append(es, keyed[ProtoEnumValue]{f.FileName + "::" + e.Name, f.FileName, e.Values})
			}
		}
		return ms, es
	}
	bm, be := collect(before)
	am, ae := collect(after)
	nameOf := func(key string) string { _, n, _ := strings.Cut(key, "::"); return n }
	out := ProtobufDiff{Messages: []ProtobufMessageDiff{}, Enums: []ProtobufEnumDiff{}}

	diffFields := func(b, a []ProtoField) []ProtoFieldDiffEntry {
		res := []ProtoFieldDiffEntry{}
		for _, e := range dumps.DiffList(b, a, func(f ProtoField) string { return f.Name }, func(x, y ProtoField) bool {
			return x.Number == y.Number && x.Label == y.Label && x.Type == y.Type &&
				((x.DefaultValue == nil && y.DefaultValue == nil) || (x.DefaultValue != nil && y.DefaultValue != nil && *x.DefaultValue == *y.DefaultValue))
		}) {
			res = append(res, ProtoFieldDiffEntry{e.Key, e.Change, e.Before, e.After})
		}
		return res
	}
	diffValues := func(b, a []ProtoEnumValue) []EnumValueDiffEntry {
		res := []EnumValueDiffEntry{}
		for _, e := range dumps.DiffList(b, a, func(v ProtoEnumValue) string { return v.Name }, func(x, y ProtoEnumValue) bool { return x.Value == y.Value }) {
			res = append(res, EnumValueDiffEntry{e.Key, e.Change, e.Before, e.After})
		}
		return res
	}

	key := func(k keyed[ProtoField]) string { return k.key }
	bk, bmap := dumps.Index(bm, key)
	ak, amap := dumps.Index(am, key)
	for _, k := range dumps.UnionKeys(bk, ak) {
		b, inB := bmap[k]
		a, inA := amap[k]
		switch {
		case !inA:
			out.Messages = append(out.Messages, ProtobufMessageDiff{k, b.file, nameOf(k), "removed", diffFields(b.items, nil)})
		case !inB:
			out.Messages = append(out.Messages, ProtobufMessageDiff{k, a.file, nameOf(k), "added", diffFields(nil, a.items)})
		default:
			if fds := diffFields(b.items, a.items); len(fds) > 0 {
				out.Messages = append(out.Messages, ProtobufMessageDiff{k, a.file, nameOf(k), "changed", fds})
			}
		}
	}
	ekey := func(k keyed[ProtoEnumValue]) string { return k.key }
	bk, bemap := dumps.Index(be, ekey)
	ak, aemap := dumps.Index(ae, ekey)
	for _, k := range dumps.UnionKeys(bk, ak) {
		b, inB := bemap[k]
		a, inA := aemap[k]
		switch {
		case !inA:
			out.Enums = append(out.Enums, ProtobufEnumDiff{k, b.file, nameOf(k), "removed", diffValues(b.items, nil)})
		case !inB:
			out.Enums = append(out.Enums, ProtobufEnumDiff{k, a.file, nameOf(k), "added", diffValues(nil, a.items)})
		default:
			if vds := diffValues(b.items, a.items); len(vds) > 0 {
				out.Enums = append(out.Enums, ProtobufEnumDiff{k, a.file, nameOf(k), "changed", vds})
			}
		}
	}
	sort.SliceStable(out.Messages, func(i, j int) bool {
		x, y := out.Messages[i], out.Messages[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	sort.SliceStable(out.Enums, func(i, j int) bool {
		x, y := out.Enums[i], out.Enums[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	return out
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"protobuf"} }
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
			Modules []ProtobufModule `json:"modules" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/protobuf/modules", func(ctx context.Context, in *dumps.GameInput) (*ModulesOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		out := &ModulesOutput{}
		out.Body.Modules = d.Modules()
		return out, nil
	}, tag)

	type EntryInput struct {
		Game string `query:"game" required:"true" maxLength:"32" proto:"1"`
		File string `query:"file" required:"true" minLength:"1" maxLength:"256" proto:"2"`
		Name string `query:"name" required:"true" minLength:"1" maxLength:"256" proto:"3"`
	}
	type EntryOutput struct {
		Body ProtobufEntry `proto:"1"`
	}
	server.Get(api, "/api/protobuf/entry", func(ctx context.Context, in *EntryInput) (*EntryOutput, error) {
		d, err := load(ctx, in.Game)
		if err != nil {
			return nil, err
		}
		e := d.Entry(in.File, in.Name)
		if e == nil {
			return nil, dumps.NotFound()
		}
		return &EntryOutput{*e}, nil
	}, tag)

	type SearchOutput struct {
		Body struct {
			Results []ProtobufSearchResult `json:"results" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/protobuf/search", func(ctx context.Context, in *SearchInput) (*SearchOutput, error) {
		out := &SearchOutput{}
		out.Body.Results = []ProtobufSearchResult{}
		if strings.TrimSpace(in.Q+in.File+in.Module) == "" && in.Kind != "message" && in.Kind != "enum" {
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
		Body ProtobufDiff `proto:"1"`
	}
	server.Get(api, "/api/protobuf/diff", func(ctx context.Context, in *dumps.DiffInput) (*DiffOutput, error) {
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

	server.Get(api, "/api/protobuf/versions", dumps.VersionsHandler(func(g dumps.Game) string { return g.ProtobufsPath }, dumps.NoSince), tag)
}
