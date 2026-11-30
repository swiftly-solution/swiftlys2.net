package schema

import (
	"context"
	"errors"
	"slices"
	"sort"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

type EntityClass struct {
	ClassName    string   `json:"class_name" proto:"1"`
	DesignerName string   `json:"designer_name" proto:"2"`
	Flags        []string `json:"flags" proto:"3"`
}

type DatamapMember struct {
	Name       string `json:"name" proto:"1"`
	SchemaName string `json:"schema_name" proto:"2"`
	Type       string `json:"type" proto:"3"`
}

type DatamapOutput struct {
	Name       string `json:"name" proto:"1"`
	SchemaName string `json:"schema_name" proto:"2"`
}

type DatamapInput struct {
	Name           string   `json:"name" proto:"1"`
	RawName        string   `json:"raw_name" proto:"2"`
	Description    string   `json:"description" proto:"3"`
	ReturnType     string   `json:"return_type" proto:"4"`
	ParameterCount int32    `json:"parameter_count" proto:"5"`
	ParameterNames string   `json:"parameter_names" proto:"6"`
	ParameterTypes []string `json:"parameter_types" proto:"7"`
	VariantCount   int32    `json:"variant_count" proto:"8"`
}

type Datamap struct {
	ClassName      string          `json:"class_name"`
	Members        []DatamapMember `json:"members"`
	Outputs        []DatamapOutput `json:"outputs"`
	Inputs         []DatamapInput  `json:"inputs"`
	ThinkFunctions []string        `json:"think_functions"`
}

type EntitiesDump struct {
	EntityClasses []EntityClass
	Datamaps      []Datamap
}

func GetEntitiesDump(ctx context.Context, gameID, ref string) (*EntitiesDump, error) {
	g, ok := dumps.GetGame(gameID)
	if !ok {
		return nil, errors.New("unknown game: " + gameID)
	}
	return dumps.Cached(ctx, "entities:"+gameID+":"+ref, g.Commit(ref, ""), func(ctx context.Context) (*EntitiesDump, error) {
		ents, err := dumps.FetchJSON[struct {
			EntityClasses []EntityClass `json:"entity_classes"`
		}](ctx, dumps.FileURL(g, g.EntitiesPath, ref))
		if err != nil {
			return nil, err
		}
		maps, err := dumps.FetchJSON[[]Datamap](ctx, dumps.FileURL(g, g.DatamapsPath, ref))
		if err != nil {
			return nil, err
		}
		return &EntitiesDump{ents.EntityClasses, maps}, nil
	})
}

func (d *EntitiesDump) Datamap(className string) *Datamap {
	for i := range d.Datamaps {
		if d.Datamaps[i].ClassName == className {
			return &d.Datamaps[i]
		}
	}
	return nil
}

func (d *EntitiesDump) EntityClass(className string) *EntityClass {
	for i := range d.EntityClasses {
		if d.EntityClasses[i].ClassName == className {
			return &d.EntityClasses[i]
		}
	}
	return nil
}

func (d *EntitiesDump) Names() []string {
	out := make([]string, len(d.Datamaps))
	for i, m := range d.Datamaps {
		out[i] = m.ClassName
	}
	sort.SliceStable(out, func(i, j int) bool { return dumps.LocaleCompare(out[i], out[j]) < 0 })
	return out
}

type EntityInput struct {
	Name           string   `json:"name" proto:"1"`
	RawName        string   `json:"rawName" proto:"2"`
	Description    string   `json:"description" proto:"3"`
	ReturnType     string   `json:"returnType" proto:"4"`
	ParameterNames string   `json:"parameterNames" proto:"5"`
	ParameterTypes []string `json:"parameterTypes" proto:"6"`
}

type EntityOutput struct {
	Name       string `json:"name" proto:"1"`
	SchemaName string `json:"schemaName" proto:"2"`
}

type EntityMember struct {
	Name            string  `json:"name" proto:"1"`
	SchemaName      string  `json:"schemaName" proto:"2"`
	Type            string  `json:"type" proto:"3"`
	CSharpFieldName string  `json:"csharpFieldName" proto:"4"`
	SchemaClassName *string `json:"schemaClassName,omitempty" proto:"5"`
	SchemaProject   *string `json:"schemaProject,omitempty" proto:"6"`
}

type LinkedClass struct {
	Name       string `json:"name" proto:"1"`
	CSharpName string `json:"csharpName" proto:"2"`
	Link       *Link  `json:"link,omitempty" proto:"3"`
}

type EntityEntry struct {
	ClassName      string         `json:"className" proto:"1"`
	DesignerName   *string        `json:"designerName,omitempty" proto:"2"`
	Flags          []string       `json:"flags" proto:"3"`
	SchemaLink     *Link          `json:"schemaLink,omitempty" proto:"4"`
	ParentClasses  []LinkedClass  `json:"parentClasses" proto:"5"`
	Inputs         []EntityInput  `json:"inputs" proto:"6"`
	Outputs        []EntityOutput `json:"outputs" proto:"7"`
	Members        []EntityMember `json:"members" proto:"8"`
	ThinkFunctions []string       `json:"thinkFunctions" proto:"9"`
}

func linkedClasses(ancestors []Ancestor) []LinkedClass {
	out := make([]LinkedClass, len(ancestors))
	for i, a := range ancestors {
		out[i] = LinkedClass{a.Name, InterfaceName(a.Name), a.Link}
	}
	return out
}

func BuildEntityEntry(dm *Datamap, ec *EntityClass, sd *Dump) EntityEntry {
	e := EntityEntry{
		ClassName:      dm.ClassName,
		Flags:          []string{},
		ParentClasses:  []LinkedClass{},
		Inputs:         []EntityInput{},
		Outputs:        []EntityOutput{},
		Members:        []EntityMember{},
		ThinkFunctions: nonNil(dm.ThinkFunctions),
	}
	if ec != nil {
		e.DesignerName, e.Flags = &ec.DesignerName, nonNil(ec.Flags)
	}

	type owner struct {
		link Link
		cls  *Class
	}
	var chain []owner
	if sd != nil {
		e.SchemaLink = sd.Resolve(dm.ClassName, "server")
		if e.SchemaLink != nil {
			if cls := sd.FindClass(e.SchemaLink.Project, dm.ClassName); cls != nil {
				chain = append(chain, owner{*e.SchemaLink, cls})
				ancestors := sd.Ancestors(cls)
				e.ParentClasses = linkedClasses(ancestors)
				for _, a := range ancestors {
					if a.Link == nil {
						continue
					}
					if c := sd.FindClass(a.Link.Project, a.Name); c != nil {
						chain = append(chain, owner{*a.Link, c})
					}
				}
			}
		}
	}

	displays := map[int][]FieldDisplay{}
	for _, f := range dm.Inputs {
		e.Inputs = append(e.Inputs, EntityInput{f.Name, f.RawName, f.Description, f.ReturnType, f.ParameterNames, nonNil(f.ParameterTypes)})
	}
	for _, f := range dm.Outputs {
		e.Outputs = append(e.Outputs, EntityOutput{f.Name, f.SchemaName})
	}
	for _, f := range dm.Members {
		m := EntityMember{Name: f.Name, SchemaName: f.SchemaName, Type: f.Type, CSharpFieldName: f.SchemaName}
		for i, o := range chain {
			idx := slices.IndexFunc(o.cls.Fields, func(x Field) bool { return x.Name == f.SchemaName })
			if idx == -1 {
				continue
			}
			if displays[i] == nil {
				displays[i] = sd.FieldDisplays(o.cls)
			}
			m.CSharpFieldName = displays[i][idx].Name
			m.SchemaClassName, m.SchemaProject = &o.cls.Name, &o.link.Project
			break
		}
		e.Members = append(e.Members, m)
	}
	return e
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

type EntityClassDiff struct {
	Key       string       `json:"key" proto:"1"`
	ClassName string       `json:"className" proto:"2"`
	Change    string       `json:"change" proto:"3"`
	Before    *EntityClass `json:"before,omitempty" proto:"4"`
	After     *EntityClass `json:"after,omitempty" proto:"5"`
}

type MemberDiffEntry struct {
	Key    string         `json:"key" proto:"1"`
	Change string         `json:"change" proto:"2"`
	Before *DatamapMember `json:"before,omitempty" proto:"3"`
	After  *DatamapMember `json:"after,omitempty" proto:"4"`
}

type OutputDiffEntry struct {
	Key    string         `json:"key" proto:"1"`
	Change string         `json:"change" proto:"2"`
	Before *DatamapOutput `json:"before,omitempty" proto:"3"`
	After  *DatamapOutput `json:"after,omitempty" proto:"4"`
}

type InputDiffEntry struct {
	Key    string        `json:"key" proto:"1"`
	Change string        `json:"change" proto:"2"`
	Before *DatamapInput `json:"before,omitempty" proto:"3"`
	After  *DatamapInput `json:"after,omitempty" proto:"4"`
}

type NameDiffEntry struct {
	Name   string `json:"name" proto:"1"`
	Change string `json:"change" proto:"2"`
}

type DatamapDiff struct {
	Key                string            `json:"key" proto:"1"`
	ClassName          string            `json:"className" proto:"2"`
	Change             string            `json:"change" proto:"3"`
	MemberDiffs        []MemberDiffEntry `json:"memberDiffs" proto:"4"`
	InputDiffs         []InputDiffEntry  `json:"inputDiffs" proto:"5"`
	OutputDiffs        []OutputDiffEntry `json:"outputDiffs" proto:"6"`
	ThinkFunctionDiffs []NameDiffEntry   `json:"thinkFunctionDiffs" proto:"7"`
}

type EntitiesDiff struct {
	EntityClasses []EntityClassDiff `json:"entityClasses" proto:"1"`
	Datamaps      []DatamapDiff     `json:"datamaps" proto:"2"`
}

func sortedCopy(s []string) []string {
	c := slices.Clone(s)
	slices.Sort(c)
	return c
}

func diffDatamap(key, className, change string, b, a *Datamap) DatamapDiff {
	if b == nil {
		b = &Datamap{}
	}
	if a == nil {
		a = &Datamap{}
	}
	d := DatamapDiff{key, className, change, []MemberDiffEntry{}, []InputDiffEntry{}, []OutputDiffEntry{}, []NameDiffEntry{}}
	for _, e := range dumps.DiffList(b.Members, a.Members, func(m DatamapMember) string { return m.SchemaName },
		func(x, y DatamapMember) bool { return x.Name == y.Name && x.Type == y.Type }) {
		d.MemberDiffs = append(d.MemberDiffs, MemberDiffEntry{e.Key, e.Change, e.Before, e.After})
	}
	for _, e := range dumps.DiffList(b.Inputs, a.Inputs, func(i DatamapInput) string { return i.RawName },
		func(x, y DatamapInput) bool {
			return x.Name == y.Name && x.Description == y.Description && x.ReturnType == y.ReturnType && slices.Equal(x.ParameterTypes, y.ParameterTypes)
		}) {
		d.InputDiffs = append(d.InputDiffs, InputDiffEntry{e.Key, e.Change, e.Before, e.After})
	}
	for _, e := range dumps.DiffList(b.Outputs, a.Outputs, func(o DatamapOutput) string { return o.SchemaName },
		func(x, y DatamapOutput) bool { return x.Name == y.Name }) {
		d.OutputDiffs = append(d.OutputDiffs, OutputDiffEntry{e.Key, e.Change, e.Before, e.After})
	}
	ident := func(s string) string { return s }
	for _, e := range dumps.DiffList(b.ThinkFunctions, a.ThinkFunctions, ident, func(string, string) bool { return true }) {
		d.ThinkFunctionDiffs = append(d.ThinkFunctionDiffs, NameDiffEntry{e.Key, e.Change})
	}
	return d
}

func ComputeEntitiesDiff(before, after *EntitiesDump) EntitiesDiff {
	out := EntitiesDiff{EntityClasses: []EntityClassDiff{}, Datamaps: []DatamapDiff{}}
	for _, e := range dumps.DiffList(before.EntityClasses, after.EntityClasses, func(c EntityClass) string { return c.ClassName },
		func(x, y EntityClass) bool {
			return x.DesignerName == y.DesignerName && slices.Equal(sortedCopy(x.Flags), sortedCopy(y.Flags))
		}) {
		name := ""
		if e.After != nil {
			name = e.After.ClassName
		} else {
			name = e.Before.ClassName
		}
		out.EntityClasses = append(out.EntityClasses, EntityClassDiff{e.Key, name, e.Change, e.Before, e.After})
	}

	dmKey := func(m *Datamap) string { return m.ClassName }
	bk, bm := dumps.Index(ptrs(before.Datamaps), dmKey)
	ak, am := dumps.Index(ptrs(after.Datamaps), dmKey)
	for _, key := range dumps.UnionKeys(bk, ak) {
		b, a := bm[key], am[key]
		switch {
		case a == nil:
			out.Datamaps = append(out.Datamaps, diffDatamap(key, b.ClassName, "removed", b, nil))
		case b == nil:
			out.Datamaps = append(out.Datamaps, diffDatamap(key, a.ClassName, "added", nil, a))
		default:
			d := diffDatamap(key, a.ClassName, "changed", b, a)
			if len(d.MemberDiffs)+len(d.InputDiffs)+len(d.OutputDiffs)+len(d.ThinkFunctionDiffs) > 0 {
				out.Datamaps = append(out.Datamaps, d)
			}
		}
	}
	sort.SliceStable(out.EntityClasses, func(i, j int) bool {
		x, y := out.EntityClasses[i], out.EntityClasses[j]
		return dumps.ByChangeThenName(x.Change, x.ClassName, y.Change, y.ClassName) < 0
	})
	sort.SliceStable(out.Datamaps, func(i, j int) bool {
		x, y := out.Datamaps[i], out.Datamaps[j]
		return dumps.ByChangeThenName(x.Change, x.ClassName, y.Change, y.ClassName) < 0
	})
	return out
}
