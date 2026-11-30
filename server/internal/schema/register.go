package schema

import (
	"context"
	"strings"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

const maxResults = 100

type SchemaField struct {
	Name         string  `json:"name" proto:"1"`
	CSharpName   string  `json:"csharpName" proto:"2"`
	Type         string  `json:"type" proto:"3"`
	CSharpType   string  `json:"csharpType" proto:"4"`
	TypeLink     *Link   `json:"typeLink,omitempty" proto:"5"`
	Offset       int32   `json:"offset" proto:"6"`
	Size         int32   `json:"size" proto:"7"`
	Networked    bool    `json:"networked" proto:"8"`
	Kind         string  `json:"kind" proto:"9"`
	ElementCount *int32  `json:"element_count,omitempty" proto:"10"`
	Templated    *string `json:"templated,omitempty" proto:"11"`
}

type SchemaEntry struct {
	Kind          string        `json:"kind" enum:"class,enum" proto:"1"`
	Name          string        `json:"name" proto:"2"`
	CSharpName    string        `json:"csharpName" proto:"3"`
	Project       string        `json:"project" proto:"4"`
	Size          int32         `json:"size" proto:"5"`
	Alignment     int32         `json:"alignment" proto:"6"`
	IsStruct      bool          `json:"is_struct" proto:"7"`
	BaseClasses   []LinkedClass `json:"baseClasses" proto:"8"`
	Fields        []SchemaField `json:"fields" proto:"9"`
	References    []Reference   `json:"references" proto:"10"`
	HasEntityData bool          `json:"hasEntityData" proto:"11"`
	Members       []EnumMember  `json:"members" proto:"12"`
}

type FieldSearchResult struct {
	Project   string `json:"project" proto:"1"`
	ClassName string `json:"className" proto:"2"`
	FieldName string `json:"fieldName" proto:"3"`
	FieldType string `json:"fieldType" proto:"4"`
	Networked bool   `json:"networked" proto:"5"`
}

type EnumValueSearchResult struct {
	Project    string  `json:"project" proto:"1"`
	EnumName   string  `json:"enumName" proto:"2"`
	MemberName string  `json:"memberName" proto:"3"`
	Value      float64 `json:"value" proto:"4"`
}

type ClassSearchResult struct {
	Project string `json:"project" proto:"1"`
	Name    string `json:"name" proto:"2"`
	Kind    string `json:"kind" proto:"3"`
}

type SchemaSearchResponse struct {
	Classes    []ClassSearchResult     `json:"classes" proto:"1"`
	Fields     []FieldSearchResult     `json:"fields" proto:"2"`
	EnumValues []EnumValueSearchResult `json:"enumValues" proto:"3"`
}

type EntityFieldSearchResult struct {
	ClassName  string  `json:"className" proto:"1"`
	Kind       string  `json:"kind" enum:"member,output,input" proto:"2"`
	Name       string  `json:"name" proto:"3"`
	SchemaName *string `json:"schemaName,omitempty" proto:"4"`
	RawName    *string `json:"rawName,omitempty" proto:"5"`
}

type EntitySearchResponse struct {
	Classes []string                  `json:"classes" proto:"1"`
	Fields  []EntityFieldSearchResult `json:"fields" proto:"2"`
}

func Entry(ctx context.Context, gameID string, d *Dump, project, name string) *SchemaEntry {
	if c := d.FindClass(project, name); c != nil {
		displays := d.FieldDisplays(c)
		e := &SchemaEntry{
			Kind: "class", Name: c.Name, CSharpName: InterfaceName(c.Name), Project: c.Project,
			Size: c.Size, Alignment: c.Alignment, IsStruct: c.IsStruct,
			BaseClasses: linkedClasses(d.Ancestors(c)), Fields: []SchemaField{},
			References: d.References(name), Members: []EnumMember{},
		}
		for i, f := range c.Fields {
			e.Fields = append(e.Fields, SchemaField{f.Name, displays[i].Name, f.Type, displays[i].Type,
				d.Resolve(f.Type, c.Project), f.Offset, f.Size, f.Networked, f.Kind, f.ElementCount, f.Templated})
		}
		if ed, err := GetEntitiesDump(ctx, gameID, dumps.LatestRef); err == nil {
			e.HasEntityData = ed.Datamap(c.Name) != nil
		}
		return e
	}
	if en := d.FindEnum(project, name); en != nil {
		return &SchemaEntry{
			Kind: "enum", Name: en.Name, CSharpName: InterfaceName(en.Name), Project: en.Project,
			Size: en.Size, Alignment: en.Alignment, BaseClasses: []LinkedClass{}, Fields: []SchemaField{},
			References: d.References(name), Members: nonNil(en.Fields),
		}
	}
	return nil
}

type SchemaSearchInput struct {
	Game      string `query:"game" required:"true" maxLength:"32" proto:"1"`
	Q         string `query:"q" maxLength:"256" doc:"Class, enum or field name" proto:"2"`
	Field     string `query:"field" maxLength:"256" doc:"Field name" proto:"3"`
	Type      string `query:"type" maxLength:"256" doc:"Field type" proto:"4"`
	Offset    string `query:"offset" maxLength:"32" doc:"Field offset, decimal or 0x hex" proto:"5"`
	EnumValue string `query:"enumvalue" maxLength:"32" doc:"Enum member value, decimal or 0x hex" proto:"6"`
	Networked string `query:"networked" maxLength:"8" doc:"true or false" proto:"7"`
}

func Search(d *Dump, in SchemaSearchInput) SchemaSearchResponse {
	q := strings.ToLower(strings.TrimSpace(in.Q))
	field := strings.ToLower(strings.TrimSpace(in.Field))
	typ := strings.ToLower(strings.TrimSpace(in.Type))
	offset, hasOffset := dumps.ParseIntFlexible(strings.TrimSpace(in.Offset))
	enumValue, hasEnumValue := dumps.ParseIntFlexible(strings.TrimSpace(in.EnumValue))
	networked := strings.ToLower(strings.TrimSpace(in.Networked))
	hasNetworked := networked == "true" || networked == "false"
	hasKeyFilter := field != "" || typ != "" || hasOffset || hasNetworked

	out := SchemaSearchResponse{Classes: []ClassSearchResult{}, Fields: []FieldSearchResult{}, EnumValues: []EnumValueSearchResult{}}
	if hasKeyFilter {
	fields:
		for _, c := range d.Classes {
			for _, f := range c.Fields {
				if len(out.Fields) >= maxResults {
					break fields
				}
				name := strings.ToLower(f.Name)
				csName := strings.ToLower(FieldName(f.Name))
				if field != "" && !strings.Contains(name, field) && !strings.Contains(csName, field) ||
					typ != "" && !strings.Contains(strings.ToLower(f.Type), typ) ||
					hasOffset && int64(f.Offset) != offset ||
					hasNetworked && f.Networked != (networked == "true") ||
					q != "" && !strings.Contains(name, q) && !strings.Contains(csName, q) {
					continue
				}
				out.Fields = append(out.Fields, FieldSearchResult{c.Project, c.Name, f.Name, f.Type, f.Networked})
			}
		}
	}
	if q != "" && !hasKeyFilter {
		match := func(n string) bool {
			return strings.Contains(strings.ToLower(n), q) || strings.Contains(strings.ToLower(InterfaceName(n)), q)
		}
		for _, c := range d.Classes {
			if len(out.Classes) >= maxResults {
				break
			}
			if match(c.Name) {
				out.Classes = append(out.Classes, ClassSearchResult{c.Project, c.Name, "class"})
			}
		}
		for _, e := range d.Enums {
			if len(out.Classes) >= maxResults {
				break
			}
			if match(e.Name) {
				out.Classes = append(out.Classes, ClassSearchResult{e.Project, e.Name, "enum"})
			}
		}
	}
	if hasEnumValue {
	enums:
		for _, e := range d.Enums {
			for _, m := range e.Fields {
				if len(out.EnumValues) >= maxResults {
					break enums
				}
				if m.Value == float64(enumValue) {
					out.EnumValues = append(out.EnumValues, EnumValueSearchResult{e.Project, e.Name, m.Name, m.Value})
				}
			}
		}
	}
	return out
}

type EntitySearchInput struct {
	Game  string `query:"game" required:"true" maxLength:"32" proto:"1"`
	Q     string `query:"q" maxLength:"256" proto:"2"`
	Kind  string `query:"kind" maxLength:"16" doc:"member, output or input" proto:"3"`
	Field string `query:"field" maxLength:"256" doc:"Schema field name of members and outputs" proto:"4"`
}

func SearchEntities(d *EntitiesDump, in EntitySearchInput) EntitySearchResponse {
	q := strings.ToLower(strings.TrimSpace(in.Q))
	field := strings.ToLower(strings.TrimSpace(in.Field))
	kind := in.Kind
	if kind != "member" && kind != "output" && kind != "input" {
		kind = ""
	}
	out := EntitySearchResponse{Classes: []string{}, Fields: []EntityFieldSearchResult{}}
	if q == "" && kind == "" && field == "" {
		return out
	}
	if q != "" {
		for _, dm := range d.Datamaps {
			if len(out.Classes) >= 20 {
				break
			}
			if strings.Contains(strings.ToLower(dm.ClassName), q) || strings.Contains(strings.ToLower(InterfaceName(dm.ClassName)), q) {
				out.Classes = append(out.Classes, dm.ClassName)
			}
		}
	}
	schemaFieldMatches := func(name, schemaName string) bool {
		cs := strings.ToLower(FieldName(schemaName))
		schemaMatches := func(needle string) bool {
			return strings.Contains(strings.ToLower(schemaName), needle) || strings.Contains(cs, needle)
		}
		if field != "" && !schemaMatches(field) {
			return false
		}
		return q == "" || strings.Contains(strings.ToLower(name), q) || schemaMatches(q)
	}
	full := func() bool { return len(out.Fields) >= maxResults }
	for _, dm := range d.Datamaps {
		if kind == "" || kind == "member" {
			for _, f := range dm.Members {
				if full() {
					return out
				}
				if schemaFieldMatches(f.Name, f.SchemaName) {
					out.Fields = append(out.Fields, EntityFieldSearchResult{dm.ClassName, "member", f.Name, &f.SchemaName, nil})
				}
			}
		}
		if kind == "" || kind == "output" {
			for _, f := range dm.Outputs {
				if full() {
					return out
				}
				if schemaFieldMatches(f.Name, f.SchemaName) {
					out.Fields = append(out.Fields, EntityFieldSearchResult{dm.ClassName, "output", f.Name, &f.SchemaName, nil})
				}
			}
		}
		if (kind == "" || kind == "input") && field == "" {
			for _, f := range dm.Inputs {
				if full() {
					return out
				}
				if q == "" || strings.Contains(strings.ToLower(f.Name), q) || strings.Contains(strings.ToLower(f.RawName), q) || strings.Contains(strings.ToLower(f.Description), q) {
					out.Fields = append(out.Fields, EntityFieldSearchResult{dm.ClassName, "input", f.Name, nil, &f.RawName})
				}
			}
		}
	}
	return out
}

func Register(api *server.API) {
	schemaTag := func(o *server.Operation) { o.Tags = []string{"schema"} }
	entityTag := func(o *server.Operation) { o.Tags = []string{"entities"} }

	type ModulesOutput struct {
		Body struct {
			Modules []SchemaModule `json:"modules" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/schema/modules", func(ctx context.Context, in *dumps.GameInput) (*ModulesOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		d, err := GetDump(ctx, in.Game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		out := &ModulesOutput{}
		out.Body.Modules = d.Modules()
		return out, nil
	}, schemaTag)

	type EntryInput struct {
		Game    string `query:"game" required:"true" maxLength:"32" proto:"1"`
		Project string `query:"project" required:"true" minLength:"1" maxLength:"128" proto:"2"`
		Name    string `query:"name" required:"true" minLength:"1" maxLength:"256" proto:"3"`
	}
	type EntryOutput struct {
		Body SchemaEntry `proto:"1"`
	}
	server.Get(api, "/api/schema/entry", func(ctx context.Context, in *EntryInput) (*EntryOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		d, err := GetDump(ctx, in.Game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		e := Entry(ctx, in.Game, d, in.Project, in.Name)
		if e == nil {
			return nil, dumps.NotFound()
		}
		return &EntryOutput{*e}, nil
	}, schemaTag)

	type SearchOutput struct {
		Body SchemaSearchResponse `proto:"1"`
	}
	server.Get(api, "/api/schema/search", func(ctx context.Context, in *SchemaSearchInput) (*SearchOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.Q+in.Field+in.Type+in.Offset+in.EnumValue+in.Networked) == "" {
			return &SearchOutput{Search(&Dump{}, *in)}, nil
		}
		d, err := GetDump(ctx, in.Game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		return &SearchOutput{Search(d, *in)}, nil
	}, schemaTag)

	type DiffOutput struct {
		Body SchemaDiff `proto:"1"`
	}
	server.Get(api, "/api/schema/diff", func(ctx context.Context, in *dumps.DiffInput) (*DiffOutput, error) {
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
	}, schemaTag)

	server.Get(api, "/api/schema/versions", dumps.VersionsHandler(func(g dumps.Game) string { return g.DumpPath }, dumps.NoSince), schemaTag)

	type ListOutput struct {
		Body struct {
			Names []string `json:"names" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/entities/list", func(ctx context.Context, in *dumps.GameInput) (*ListOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		d, err := GetEntitiesDump(ctx, in.Game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		out := &ListOutput{}
		out.Body.Names = d.Names()
		return out, nil
	}, entityTag)

	type EntityEntryInput struct {
		Game      string `query:"game" required:"true" maxLength:"32" proto:"1"`
		ClassName string `query:"className" required:"true" minLength:"1" maxLength:"256" proto:"2"`
	}
	type EntityEntryOutput struct {
		Body EntityEntry `proto:"1"`
	}
	server.Get(api, "/api/entities/entry", func(ctx context.Context, in *EntityEntryInput) (*EntityEntryOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		ed, err := GetEntitiesDump(ctx, in.Game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		dm := ed.Datamap(in.ClassName)
		if dm == nil {
			return nil, dumps.NotFound()
		}
		sd, _ := GetDump(ctx, in.Game, dumps.LatestRef)
		return &EntityEntryOutput{BuildEntityEntry(dm, ed.EntityClass(in.ClassName), sd)}, nil
	}, entityTag)

	type EntitySearchOutput struct {
		Body EntitySearchResponse `proto:"1"`
	}
	server.Get(api, "/api/entities/search", func(ctx context.Context, in *EntitySearchInput) (*EntitySearchOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		if strings.TrimSpace(in.Q+in.Field) == "" && in.Kind == "" {
			return &EntitySearchOutput{SearchEntities(&EntitiesDump{}, *in)}, nil
		}
		d, err := GetEntitiesDump(ctx, in.Game, dumps.LatestRef)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		return &EntitySearchOutput{SearchEntities(d, *in)}, nil
	}, entityTag)

	type EntitiesDiffOutput struct {
		Body EntitiesDiff `proto:"1"`
	}
	server.Get(api, "/api/entities/diff", func(ctx context.Context, in *dumps.DiffInput) (*EntitiesDiffOutput, error) {
		if _, err := dumps.MustGame(in.Game); err != nil {
			return nil, err
		}
		b, err := GetEntitiesDump(ctx, in.Game, in.From)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		a, err := GetEntitiesDump(ctx, in.Game, in.To)
		if err != nil {
			return nil, dumps.Unavailable()
		}
		return &EntitiesDiffOutput{ComputeEntitiesDiff(b, a)}, nil
	}, entityTag)

	server.Get(api, "/api/entities/versions", dumps.VersionsHandler(func(g dumps.Game) string { return g.DatamapsPath }, dumps.NoSince), entityTag)
}
