package schema

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

type Field struct {
	Name         string  `json:"name"`
	Kind         string  `json:"kind"`
	Type         string  `json:"type"`
	Offset       int32   `json:"offset"`
	Size         int32   `json:"size"`
	Networked    bool    `json:"networked"`
	ElementCount *int32  `json:"element_count,omitempty"`
	Templated    *string `json:"templated,omitempty"`

	Alignment        *int32          `json:"alignment,omitempty"`
	Count            *int32          `json:"count,omitempty"`
	ElementAlignment *int32          `json:"element_alignment,omitempty"`
	ElementSize      *int32          `json:"element_size,omitempty"`
	NameHash         *uint64         `json:"name_hash,omitempty"`
	Network          json.RawMessage `json:"network,omitempty"`
	Template         json.RawMessage `json:"template,omitempty"`
}

type Class struct {
	Name        string   `json:"name"`
	Project     string   `json:"project"`
	Size        int32    `json:"size"`
	Alignment   int32    `json:"alignment"`
	IsStruct    bool     `json:"is_struct"`
	BaseClasses []string `json:"base_classes,omitempty"`
	Fields      []Field  `json:"fields,omitempty"`
	FieldsCount int32    `json:"fields_count"`

	BaseClassesCount *int32  `json:"base_classes_count,omitempty"`
	HasChainer       bool    `json:"has_chainer"`
	NameHash         *uint64 `json:"name_hash,omitempty"`
}

type EnumMember struct {
	Name  string  `json:"name" proto:"1"`
	Value float64 `json:"value" proto:"2"`
}

type Enum struct {
	Name        string       `json:"name"`
	Project     string       `json:"project"`
	Size        int32        `json:"size"`
	Alignment   int32        `json:"alignment"`
	FieldsCount int32        `json:"fields_count"`
	Fields      []EnumMember `json:"fields"`
}

type Dump struct {
	Classes []Class `json:"classes"`
	Enums   []Enum  `json:"enums"`

	once      sync.Once
	nameIndex map[string][]Link
	classes   map[string]bool
	enums     map[string]bool
}

func GetDump(ctx context.Context, gameID, ref string) (*Dump, error) {
	g, ok := dumps.GetGame(gameID)
	if !ok {
		return nil, errors.New("unknown game: " + gameID)
	}
	return dumps.Cached(ctx, "schema:"+gameID+":"+ref, g.Commit(ref, ""), func(ctx context.Context) (*Dump, error) {
		d, err := dumps.FetchJSON[*Dump](ctx, dumps.FileURL(g, g.DumpPath, ref))
		if err != nil {
			return nil, err
		}
		if d == nil || d.Classes == nil || d.Enums == nil {
			return nil, errors.New("schema dump response has unexpected shape")
		}
		return d, nil
	})
}

func (d *Dump) index() {
	d.once.Do(func() {
		d.nameIndex = map[string][]Link{}
		seen := map[string]bool{}
		add := func(name string, l Link) {
			k := name + "|" + l.Project + "|" + l.Kind
			if !seen[k] {
				seen[k] = true
				d.nameIndex[name] = append(d.nameIndex[name], l)
			}
		}
		d.classes, d.enums = map[string]bool{}, map[string]bool{}
		for _, c := range d.Classes {
			add(c.Name, Link{c.Project, "class"})
			d.classes[strings.ReplaceAll(c.Name, ":", "_")] = true
		}
		for _, e := range d.Enums {
			add(e.Name, Link{e.Project, "enum"})
			d.enums[strings.ReplaceAll(e.Name, ":", "_")] = true
		}
	})
}

type Link struct {
	Project string `json:"project" proto:"1"`
	Kind    string `json:"kind" proto:"2"`
}

func (d *Dump) NameIndex() map[string][]Link {
	d.index()
	return d.nameIndex
}

func (d *Dump) Resolve(name, currentProject string) *Link {
	matches := d.NameIndex()[name]
	if len(matches) == 0 {
		return nil
	}
	for _, m := range matches {
		if m.Project == currentProject {
			return &m
		}
	}
	return &matches[0]
}

func (d *Dump) FindClass(project, name string) *Class {
	for i := range d.Classes {
		if d.Classes[i].Project == project && d.Classes[i].Name == name {
			return &d.Classes[i]
		}
	}
	return nil
}

func (d *Dump) FindEnum(project, name string) *Enum {
	for i := range d.Enums {
		if d.Enums[i].Project == project && d.Enums[i].Name == name {
			return &d.Enums[i]
		}
	}
	return nil
}

func (d *Dump) FieldDisplays(c *Class) []FieldDisplay {
	d.index()
	return ClassFieldDisplays(c, d.classes, d.enums)
}

type SchemaModuleItem struct {
	Name string `json:"name" proto:"1"`
	Kind string `json:"kind" proto:"2"`
}

type SchemaModule struct {
	Project string             `json:"project" proto:"1"`
	Items   []SchemaModuleItem `json:"items" proto:"2"`
}

func (d *Dump) Modules() []SchemaModule {
	byProject := map[string]*SchemaModule{}
	seen := map[string]bool{}
	var order []string
	add := func(project, name, kind string) {
		m := byProject[project]
		if m == nil {
			m = &SchemaModule{Project: project}
			byProject[project] = m
			order = append(order, project)
		}
		k := project + "|" + kind + ":" + name
		if !seen[k] {
			seen[k] = true
			m.Items = append(m.Items, SchemaModuleItem{name, kind})
		}
	}
	for _, c := range d.Classes {
		add(c.Project, c.Name, "class")
	}
	for _, e := range d.Enums {
		add(e.Project, e.Name, "enum")
	}
	out := make([]SchemaModule, 0, len(order))
	for _, p := range order {
		m := byProject[p]
		sort.SliceStable(m.Items, func(i, j int) bool { return dumps.LocaleCompare(m.Items[i].Name, m.Items[j].Name) < 0 })
		out = append(out, *m)
	}
	sort.SliceStable(out, func(i, j int) bool { return dumps.LocaleCompare(out[i].Project, out[j].Project) < 0 })
	return out
}

type Reference struct {
	Project   string `json:"project" proto:"1"`
	ClassName string `json:"className" proto:"2"`
	Label     string `json:"label" proto:"3"`
}

func (d *Dump) References(name string) []Reference {
	refs := []Reference{}
	for _, c := range d.Classes {
		for _, b := range c.BaseClasses {
			if b == name {
				refs = append(refs, Reference{c.Project, c.Name, "base class"})
				break
			}
		}
		for _, f := range c.Fields {
			if f.Type == name {
				refs = append(refs, Reference{c.Project, c.Name, f.Name})
			}
		}
	}
	return refs
}

type Ancestor struct {
	Name string
	Link *Link
}

func (d *Dump) Ancestors(c *Class) []Ancestor {
	var chain []Ancestor
	seen := map[string]bool{}
	for depth := 0; depth < 32 && c != nil && len(c.BaseClasses) > 0 && c.BaseClasses[0] != ""; depth++ {
		base := c.BaseClasses[0]
		if seen[base] {
			break
		}
		seen[base] = true
		link := d.Resolve(base, c.Project)
		chain = append(chain, Ancestor{base, link})
		if link == nil {
			break
		}
		c = d.FindClass(link.Project, base)
	}
	return chain
}
