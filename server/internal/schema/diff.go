package schema

import (
	"slices"
	"sort"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

type DiffField struct {
	Name         string  `json:"name" proto:"1"`
	Kind         string  `json:"kind" proto:"2"`
	Type         string  `json:"type" proto:"3"`
	Offset       int32   `json:"offset" proto:"4"`
	Size         int32   `json:"size" proto:"5"`
	Networked    bool    `json:"networked" proto:"6"`
	ElementCount *int32  `json:"element_count,omitempty" proto:"7"`
	Templated    *string `json:"templated,omitempty" proto:"8"`
	CSharpName   string  `json:"csharpName" proto:"9"`
	CSharpType   string  `json:"csharpType" proto:"10"`
}

type FieldDiff struct {
	Name   string     `json:"name" proto:"1"`
	Change string     `json:"change" proto:"2"`
	Before *DiffField `json:"before,omitempty" proto:"3"`
	After  *DiffField `json:"after,omitempty" proto:"4"`
}

type ClassSide struct {
	Size        int32    `json:"size" proto:"1"`
	BaseClasses []string `json:"base_classes,omitempty" proto:"2"`
}

type ClassDiff struct {
	Key                string      `json:"key" proto:"1"`
	Project            string      `json:"project" proto:"2"`
	Name               string      `json:"name" proto:"3"`
	CSharpName         string      `json:"csharpName" proto:"4"`
	Change             string      `json:"change" proto:"5"`
	FieldDiffs         []FieldDiff `json:"fieldDiffs" proto:"6"`
	BaseClassesChanged bool        `json:"baseClassesChanged" proto:"7"`
	SizeChanged        bool        `json:"sizeChanged" proto:"8"`
	Before             *ClassSide  `json:"before,omitempty" proto:"9"`
	After              *ClassSide  `json:"after,omitempty" proto:"10"`
}

type EnumMemberDiff struct {
	Name   string   `json:"name" proto:"1"`
	Change string   `json:"change" proto:"2"`
	Before *float64 `json:"before,omitempty" proto:"3"`
	After  *float64 `json:"after,omitempty" proto:"4"`
}

type EnumDiff struct {
	Key         string           `json:"key" proto:"1"`
	Project     string           `json:"project" proto:"2"`
	Name        string           `json:"name" proto:"3"`
	CSharpName  string           `json:"csharpName" proto:"4"`
	Change      string           `json:"change" proto:"5"`
	MemberDiffs []EnumMemberDiff `json:"memberDiffs" proto:"6"`
}

type SchemaDiff struct {
	Classes []ClassDiff `json:"classes" proto:"1"`
	Enums   []EnumDiff  `json:"enums" proto:"2"`
}

func keyOf(project, name string) string { return project + "::" + name }

func eqPtr[T comparable](a, b *T) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func fieldsEqual(a, b DiffField) bool {
	return a.Type == b.Type && a.Offset == b.Offset && a.Size == b.Size && a.Kind == b.Kind &&
		a.Networked == b.Networked && eqPtr(a.ElementCount, b.ElementCount) && eqPtr(a.Templated, b.Templated)
}

func diffFields(d *Dump, c *Class) []DiffField {
	displays := d.FieldDisplays(c)
	out := make([]DiffField, len(c.Fields))
	for i, f := range c.Fields {
		out[i] = DiffField{f.Name, f.Kind, f.Type, f.Offset, f.Size, f.Networked, f.ElementCount, f.Templated, displays[i].Name, displays[i].Type}
	}
	return out
}

func side(c *Class) *ClassSide { return &ClassSide{c.Size, c.BaseClasses} }

func ComputeDiff(before, after *Dump) SchemaDiff {
	out := SchemaDiff{Classes: []ClassDiff{}, Enums: []EnumDiff{}}
	classKey := func(c *Class) string { return keyOf(c.Project, c.Name) }
	bk, bm := dumps.Index(ptrs(before.Classes), classKey)
	ak, am := dumps.Index(ptrs(after.Classes), classKey)
	for _, key := range dumps.UnionKeys(bk, ak) {
		b, a := bm[key], am[key]
		switch {
		case a == nil:
			out.Classes = append(out.Classes, ClassDiff{Key: key, Project: b.Project, Name: b.Name, CSharpName: InterfaceName(b.Name), Change: "removed", FieldDiffs: []FieldDiff{}, Before: side(b)})
		case b == nil:
			out.Classes = append(out.Classes, ClassDiff{Key: key, Project: a.Project, Name: a.Name, CSharpName: InterfaceName(a.Name), Change: "added", FieldDiffs: []FieldDiff{}, After: side(a)})
		default:
			fds := []FieldDiff{}
			for _, e := range dumps.DiffList(diffFields(before, b), diffFields(after, a), func(f DiffField) string { return f.Name }, fieldsEqual) {
				fds = append(fds, FieldDiff{e.Key, e.Change, e.Before, e.After})
			}
			baseChanged := !slices.Equal(b.BaseClasses, a.BaseClasses)
			sizeChanged := b.Size != a.Size
			if len(fds) > 0 || baseChanged || sizeChanged {
				out.Classes = append(out.Classes, ClassDiff{key, a.Project, a.Name, InterfaceName(a.Name), "changed", fds, baseChanged, sizeChanged, side(b), side(a)})
			}
		}
	}

	enumKey := func(e *Enum) string { return keyOf(e.Project, e.Name) }
	bk, be := dumps.Index(ptrs(before.Enums), enumKey)
	ak, ae := dumps.Index(ptrs(after.Enums), enumKey)
	for _, key := range dumps.UnionKeys(bk, ak) {
		b, a := be[key], ae[key]
		switch {
		case a == nil:
			out.Enums = append(out.Enums, EnumDiff{key, b.Project, b.Name, InterfaceName(b.Name), "removed", []EnumMemberDiff{}})
		case b == nil:
			out.Enums = append(out.Enums, EnumDiff{key, a.Project, a.Name, InterfaceName(a.Name), "added", []EnumMemberDiff{}})
		default:
			mds := []EnumMemberDiff{}
			memberName := func(m EnumMember) string { return m.Name }
			for _, e := range dumps.DiffList(b.Fields, a.Fields, memberName, func(x, y EnumMember) bool { return x.Value == y.Value }) {
				md := EnumMemberDiff{Name: e.Key, Change: e.Change}
				if e.Before != nil {
					md.Before = &e.Before.Value
				}
				if e.After != nil {
					md.After = &e.After.Value
				}
				mds = append(mds, md)
			}
			if len(mds) > 0 {
				out.Enums = append(out.Enums, EnumDiff{key, a.Project, a.Name, InterfaceName(a.Name), "changed", mds})
			}
		}
	}

	sort.SliceStable(out.Classes, func(i, j int) bool {
		x, y := out.Classes[i], out.Classes[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	sort.SliceStable(out.Enums, func(i, j int) bool {
		x, y := out.Enums[i], out.Enums[j]
		return dumps.ByChangeThenName(x.Change, x.Name, y.Change, y.Name) < 0
	})
	return out
}

func ptrs[T any](items []T) []*T {
	out := make([]*T, len(items))
	for i := range items {
		out[i] = &items[i]
	}
	return out
}
