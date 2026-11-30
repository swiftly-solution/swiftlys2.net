package mcp

import (
	"context"
	"slices"
	"strings"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/apidocs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/convars"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/docs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/gameevents"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/panorama"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/protobuf"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/schema"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/search"
)

var enc = dumps.EncodeURIComponent

func unknownGame(game string) error { return errText("Unknown game: " + game) }

var branchParam = param{name: "branch", typ: "string", def: "stable", enum: apidocs.Branches, desc: "API docs branch."}

var attrKeys = []string{"has_callback", "has_default", "has_min", "has_max", "has_completion_callback"}

var groups = []group{
	{"Site", []tool{{
		name:  "site_search",
		title: "Search the whole website",
		description: "Search across everything at once - schema, entities, protobuf, game events, convars, docs, and API docs - exactly like the site's top search bar. " +
			"Use this when you don't know which specific tool to reach for, then follow up with the matching *_lookup tool for full detail.",
		params: []param{str("q", "Substring to match across every source."), gameParam},
		run: func(ctx context.Context, a args, base string) (any, error) {
			if _, ok := dumps.GetGame(a.str("game")); !ok {
				return nil, unknownGame(a.str("game"))
			}
			type item struct {
				Label    string `json:"label"`
				Sublabel string `json:"sublabel,omitempty"`
				URL      string `json:"url"`
			}
			type grp struct {
				Source string `json:"source"`
				Total  int32  `json:"total"`
				Items  []item `json:"items"`
			}
			out := []grp{}
			for _, g := range search.Global(ctx, a.str("game"), a.str("q")) {
				items := []item{}
				for _, it := range g.Items {
					items = append(items, item{it.Label, it.Sublabel, base + it.Href})
				}
				out = append(out, grp{g.Source, g.Total, items})
			}
			return map[string]any{"groups": out}, nil
		},
	}}},

	{"Schema", []tool{
		{
			name:  "schema_lookup",
			title: "Look up a schema class or enum",
			description: "Resolve a Source 2 schema class or enum by name and return its fields/members plus a link to the schema viewer. " +
				"Accepts either the raw name or its C# interface name. Project is auto-resolved if omitted.",
			params: []param{str("name", "Class or enum name, raw or C#, e.g. CBaseEntity"),
				optStr("project", "Schema project bucket, e.g. server. Auto-resolved if omitted."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game, name, project := a.str("game"), a.str("name"), a.str("project")
				d, err := schemaDump(ctx, game)
				if err != nil {
					return nil, err
				}
				resolved := name
				if _, ok := d.NameIndex()[name]; !ok {
					lower := strings.ToLower(name)
					match := func(n, p string) bool {
						return (project == "" || p == project) && strings.ToLower(schema.InterfaceName(n)) == lower
					}
					if i := slices.IndexFunc(d.Classes, func(c schema.Class) bool { return match(c.Name, c.Project) }); i >= 0 {
						resolved = d.Classes[i].Name
					} else if i := slices.IndexFunc(d.Enums, func(e schema.Enum) bool { return match(e.Name, e.Project) }); i >= 0 {
						resolved = d.Enums[i].Name
					}
				}
				if project == "" {
					l := d.Resolve(resolved, "server")
					if l == nil {
						return nil, errText(`No schema class or enum named "` + name + `" found.`)
					}
					project = l.Project
				}
				url := base + "/schema-viewer/" + game + "/" + enc(project) + "/" + enc(resolved)
				if c := d.FindClass(project, resolved); c != nil {
					return map[string]any{"url": url, "project": project, "kind": "class", "entry": c}, nil
				}
				if e := d.FindEnum(project, resolved); e != nil {
					return map[string]any{"url": url, "project": project, "kind": "enum", "entry": e}, nil
				}
				return nil, errText(`No schema class or enum named "` + name + `" found in project "` + project + `".`)
			},
		},
		{
			name:  "schema_list",
			title: "List schema projects, classes, and enums",
			description: "Browse the schema dump. Without a project, returns every project with its class/enum counts. " +
				"With a project, returns the class and enum names in it (capped; use schema_search to narrow further).",
			params: []param{optStr("project", "Project to list classes/enums for, e.g. server."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := schemaDump(ctx, a.str("game"))
				if err != nil {
					return nil, err
				}
				modules := d.Modules()
				if p := a.str("project"); p != "" {
					i := slices.IndexFunc(modules, func(m schema.SchemaModule) bool { return m.Project == p })
					if i < 0 {
						return nil, errText(`Unknown project "` + p + `". Call schema_list without "project" to see available projects.`)
					}
					out := capList(modules[i].Items)
					out["project"] = p
					return out, nil
				}
				type count struct {
					Project    string `json:"project"`
					ClassCount int    `json:"classCount"`
					EnumCount  int    `json:"enumCount"`
				}
				var projects []count
				for _, m := range modules {
					c := count{Project: m.Project}
					for _, it := range m.Items {
						if it.Kind == "class" {
							c.ClassCount++
						} else {
							c.EnumCount++
						}
					}
					projects = append(projects, c)
				}
				return map[string]any{"projects": projects}, nil
			},
		},
		{
			name:  "schema_search",
			title: "Search schema fields and enum values",
			description: "Search across all schema fields and enum values by substring, exactly like the schema viewer's search bar. " +
				"Supports the same filters: field name, type, byte offset, enum value, and networked flag.",
			params: []param{
				optStr("q", "Substring to match in field/type names."),
				optStr("field", "Filter: field name contains this."),
				optStr("type", "Filter: field type contains this."),
				optStr("offset", "Filter: exact byte offset (decimal or 0x-hex)."),
				optStr("enumvalue", "Filter: exact enum member value (decimal or 0x-hex)."),
				{name: "networked", typ: "boolean", desc: "Filter: whether the field is networked."},
				gameParam,
			},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game := a.str("game")
				d, err := schemaDump(ctx, game)
				if err != nil {
					return nil, err
				}
				in := schema.SchemaSearchInput{Game: game, Q: a.str("q"), Field: a.str("field"), Type: a.str("type"), Offset: a.str("offset"), EnumValue: a.str("enumvalue")}
				if n, ok := a["networked"].(bool); ok {
					in.Networked = map[bool]string{true: "true", false: "false"}[n]
				}
				res := schema.Search(d, in)
				page := func(project, name string) string {
					return base + "/schema-viewer/" + game + "/" + enc(project) + "/" + enc(name)
				}
				type class struct {
					schema.ClassSearchResult
					URL string `json:"url"`
				}
				type field struct {
					schema.FieldSearchResult
					URL string `json:"url"`
				}
				type value struct {
					schema.EnumValueSearchResult
					URL string `json:"url"`
				}
				classes, fields, values := []class{}, []field{}, []value{}
				for _, c := range res.Classes {
					classes = append(classes, class{c, page(c.Project, c.Name)})
				}
				for _, f := range res.Fields {
					fields = append(fields, field{f, page(f.Project, f.ClassName) + "#field-" + enc(f.FieldName)})
				}
				for _, v := range res.EnumValues {
					values = append(values, value{v, page(v.Project, v.EnumName)})
				}
				return map[string]any{"classes": classes, "fields": fields, "enumValues": values}, nil
			},
		},
	}},

	{"Entities", []tool{
		{
			name:  "entity_lookup",
			title: "Look up an entity class",
			description: "Resolve a Source 2 entity class by name and return its datamap (inputs/outputs/members) plus a link to the entity viewer. " +
				"Accepts either the raw class name or its C# interface name.",
			params: []param{str("className", "Entity class name, raw (CCSPlayerPawn) or C# interface name"), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game, name := a.str("game"), a.str("className")
				d, err := entitiesDump(ctx, game)
				if err != nil {
					return nil, err
				}
				dm := d.Datamap(name)
				if dm == nil {
					lower := strings.ToLower(name)
					if i := slices.IndexFunc(d.Datamaps, func(m schema.Datamap) bool { return strings.ToLower(schema.InterfaceName(m.ClassName)) == lower }); i >= 0 {
						dm = &d.Datamaps[i]
					}
				}
				if dm == nil {
					return nil, errText(`No entity class named "` + name + `" found.`)
				}
				return map[string]any{"url": base + "/entity-viewer/" + game + "/" + enc(dm.ClassName), "datamap": dm, "entityClass": d.EntityClass(dm.ClassName)}, nil
			},
		},
		{
			name:  "entity_list",
			title: "List entity classes",
			description: "List entity class names. Pass a prefix to narrow it down (entity classes aren't grouped into modules); " +
				"without one, only the first page is returned - use entity_search for substring matches anywhere in the name.",
			params: []param{optStr("prefix", "Case-insensitive prefix to filter class names by."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := entitiesDump(ctx, a.str("game"))
				if err != nil {
					return nil, err
				}
				names := d.Names()
				if p := strings.ToLower(a.str("prefix")); p != "" {
					names = slices.DeleteFunc(names, func(n string) bool { return !strings.HasPrefix(strings.ToLower(n), p) })
				}
				return capList(names), nil
			},
		},
		{
			name:        "entity_search",
			title:       "Search entity classes and datamap fields",
			description: "Search entity classes and their input/output/member datamap fields by substring, exactly like the entity viewer's search bar.",
			params: []param{
				optStr("q", "Substring to match in class or field names."),
				{name: "kind", typ: "string", enum: []string{"input", "output", "member"}, desc: "Filter datamap field matches to this kind."},
				optStr("field", "Filter: field name contains this."),
				gameParam,
			},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game := a.str("game")
				d, err := entitiesDump(ctx, game)
				if err != nil {
					return nil, err
				}
				res := schema.SearchEntities(d, schema.EntitySearchInput{Game: game, Q: a.str("q"), Kind: a.str("kind"), Field: a.str("field")})
				type class struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				}
				type field struct {
					schema.EntityFieldSearchResult
					URL string `json:"url"`
				}
				classes, fields := []class{}, []field{}
				for _, c := range res.Classes {
					classes = append(classes, class{c, base + "/entity-viewer/" + game + "/" + enc(c)})
				}
				for _, f := range res.Fields {
					target := f.SchemaName
					if f.Kind == "input" {
						target = f.RawName
					}
					fields = append(fields, field{f, base + "/entity-viewer/" + game + "/" + enc(f.ClassName) + "#" + f.Kind + "-" + enc(deref(target))})
				}
				return map[string]any{"classes": classes, "fields": fields}, nil
			},
		},
	}},

	{"Protobuf", []tool{
		{
			name:  "protobuf_lookup",
			title: "Look up a protobuf message or enum",
			description: "Resolve a protobuf message or enum by name and return its fields/values plus a link to the protobuf viewer. " +
				"Accepts either the raw proto name or its C# name (dots replaced with underscores). File is auto-resolved if omitted and the name is unambiguous.",
			params: []param{str("name", "Message or enum name, raw or C#, e.g. CMsgSayText2"),
				optStr("file", "Proto file name. Auto-resolved if omitted and unambiguous."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game, name, file := a.str("game"), a.str("name"), a.str("file")
				d, err := protobufDump(ctx, game)
				if err != nil {
					return nil, err
				}
				byCSharpName := func(scope string) (string, string, bool) {
					lower := strings.ToLower(name)
					for _, f := range d.Files {
						if scope != "" && f.FileName != scope {
							continue
						}
						for _, m := range f.Messages {
							if strings.ToLower(protobuf.CSharpName(m.Name)) == lower {
								return f.FileName, m.Name, true
							}
						}
						for _, e := range f.Enums {
							if strings.ToLower(protobuf.CSharpName(e.Name)) == lower {
								return f.FileName, e.Name, true
							}
						}
					}
					return "", "", false
				}
				resolved := name
				if file != "" {
					if d.Entry(file, name) == nil {
						if f, n, ok := byCSharpName(file); ok {
							file, resolved = f, n
						}
					}
				} else {
					if l := d.Resolve(name); l != nil {
						file = l.File
					} else if f, n, ok := byCSharpName(""); ok {
						file, resolved = f, n
					}
					if file == "" {
						return nil, errText(`No unambiguous protobuf message or enum named "` + name + `" found. Pass "file" to disambiguate.`)
					}
				}
				f := d.File(file)
				if f != nil {
					url := base + "/protobuf-viewer/" + game + "/" + enc(file) + "/" + enc(resolved)
					for _, m := range f.Messages {
						if m.Name == resolved {
							return map[string]any{"url": url, "file": file, "kind": "message", "entry": m}, nil
						}
					}
					for _, e := range f.Enums {
						if e.Name == resolved {
							return map[string]any{"url": url, "file": file, "kind": "enum", "entry": e}, nil
						}
					}
				}
				return nil, errText(`No protobuf message or enum named "` + name + `" found in file "` + file + `".`)
			},
		},
		{
			name:  "protobuf_list",
			title: "List protobuf modules, files, messages, and enums",
			description: "Browse the protobuf dump. Without filters, returns every module with its message/enum count. " +
				"With a module, lists the messages/enums in it. With a file, lists the messages/enums declared in that exact file.",
			params: []param{optStr("module", "Module to list contents for."), optStr("file", "Proto file to list contents for."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := protobufDump(ctx, a.str("game"))
				if err != nil {
					return nil, err
				}
				if file := a.str("file"); file != "" {
					f := d.File(file)
					if f == nil {
						return nil, errText(`Unknown protobuf file "` + file + `".`)
					}
					type item struct {
						Name string `json:"name"`
						Kind string `json:"kind"`
					}
					var items []item
					for _, m := range f.Messages {
						items = append(items, item{m.Name, "message"})
					}
					for _, e := range f.Enums {
						items = append(items, item{e.Name, "enum"})
					}
					out := capList(items)
					out["file"], out["modules"] = file, f.Modules
					return out, nil
				}
				modules := d.Modules()
				if mod := a.str("module"); mod != "" {
					i := slices.IndexFunc(modules, func(m protobuf.ProtobufModule) bool { return m.Module == mod })
					if i < 0 {
						return nil, errText(`Unknown module "` + mod + `". Call protobuf_list without filters to see available modules.`)
					}
					out := capList(modules[i].Items)
					out["module"] = mod
					return out, nil
				}
				return map[string]any{"modules": counts(modules, func(m protobuf.ProtobufModule) (string, int) { return m.Module, len(m.Items) })}, nil
			},
		},
		{
			name:  "protobuf_search",
			title: "Search protobuf messages and enums",
			description: "Search protobuf messages and enums by substring (or numeric net message id), exactly like the protobuf viewer's search bar. " +
				"Supports the same filters: kind, file, and module.",
			params: []param{
				optStr("q", "Substring or numeric net message id to match."),
				{name: "kind", typ: "string", enum: []string{"message", "enum"}, desc: "Filter by kind."},
				optStr("file", "Filter: file name contains this."),
				optStr("module", "Filter: exact module name."),
				gameParam,
			},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game := a.str("game")
				d, err := protobufDump(ctx, game)
				if err != nil {
					return nil, err
				}
				type result struct {
					protobuf.ProtobufSearchResult
					URL string `json:"url"`
				}
				out := []result{}
				for _, r := range d.Search(protobuf.SearchInput{Game: game, Q: a.str("q"), Kind: a.str("kind"), File: a.str("file"), Module: a.str("module")}) {
					url := base + "/protobuf-viewer/" + game + "/" + enc(r.File) + "/" + enc(r.Name)
					if r.MatchedField != nil {
						url += "#field-" + enc(*r.MatchedField)
					}
					out = append(out, result{r, url})
				}
				return out, nil
			},
		},
	}},

	{"Game events", []tool{
		{
			name:  "gameevent_lookup",
			title: "Look up a game event",
			description: "Resolve a game event by name and return its fields plus a link to the game events viewer. " +
				"Accepts either the raw name (player_death) or its C# interface name (EventPlayerDeath).",
			params: []param{str("name", "Game event name, raw (player_death) or C# (EventPlayerDeath)"), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game, name := a.str("game"), a.str("name")
				d, err := gameEventsDump(ctx, game)
				if err != nil {
					return nil, err
				}
				ev := d.Find(name)
				if ev == nil {
					if i := slices.IndexFunc(d.Events, func(e *gameevents.Event) bool {
						return strings.EqualFold(gameevents.InterfaceName(e.Name), name)
					}); i >= 0 {
						ev = d.Events[i]
					}
				}
				if ev == nil {
					return nil, errText(`No game event named "` + name + `" found.`)
				}
				return map[string]any{"url": base + "/gameevents-viewer/" + game + "/" + enc(ev.Name), "entry": ev}, nil
			},
		},
		{
			name:  "gameevent_list",
			title: "List game event files and events",
			description: "Browse the game events dump. Without a file, returns every gameevents file with its event count. " +
				"With a file, lists the events declared in it.",
			params: []param{optStr("file", "Gameevents file to list events for."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := gameEventsDump(ctx, a.str("game"))
				if err != nil {
					return nil, err
				}
				files := d.Files()
				if file := a.str("file"); file != "" {
					i := slices.IndexFunc(files, func(f gameevents.GameEventFileGroup) bool { return f.File == file })
					if i < 0 {
						return nil, errText(`Unknown gameevents file "` + file + `". Call gameevent_list without "file" to see available files.`)
					}
					out := capList(files[i].Items)
					out["file"] = file
					return out, nil
				}
				type count struct {
					File  string `json:"file"`
					Count int    `json:"count"`
				}
				var out []count
				for _, f := range files {
					out = append(out, count{f.File, len(f.Items)})
				}
				return map[string]any{"files": out}, nil
			},
		},
		{
			name:        "gameevent_search",
			title:       "Search game events",
			description: "Search game events by name, field name, or hex hash, exactly like the game events viewer's search bar.",
			params: []param{optStr("q", "Substring or hex hash to match."), optStr("field", "Filter: event has a field matching this."),
				optStr("file", "Filter: event is declared in this file."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game := a.str("game")
				d, err := gameEventsDump(ctx, game)
				if err != nil {
					return nil, err
				}
				type result struct {
					gameevents.GameEventSearchResult
					URL string `json:"url"`
				}
				out := []result{}
				for _, r := range d.Search(gameevents.SearchInput{Game: game, Q: a.str("q"), Field: a.str("field"), File: a.str("file")}) {
					out = append(out, result{r, base + "/gameevents-viewer/" + game + "/" + enc(r.Name)})
				}
				return out, nil
			},
		},
	}},

	{"ConVars", []tool{
		{
			name:  "convar_lookup",
			title: "Look up a convar or concommand",
			description: "Resolve a console variable or console command by exact name (e.g. sv_cheats) and return its flags/description plus a link to the convars viewer. " +
				"Module is auto-resolved if omitted.",
			params: []param{str("name", "ConVar or ConCommand name, e.g. sv_cheats"), optStr("module", "Module the entry belongs to. Auto-resolved if omitted."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game, name, module := a.str("game"), a.str("name"), a.str("module")
				d, err := convarsDump(ctx, game)
				if err != nil {
					return nil, err
				}
				if module == "" {
					if i := slices.IndexFunc(d.Convars, func(c convars.ConVar) bool { return c.Name == name }); i >= 0 {
						module = d.Convars[i].Module
					} else if i := slices.IndexFunc(d.Commands, func(c convars.ConCommand) bool { return c.Name == name }); i >= 0 {
						module = d.Commands[i].Module
					} else {
						return nil, errText(`No convar or concommand named "` + name + `" found.`)
					}
				}
				url := base + "/convars-viewer/" + game + "/" + enc(module) + "/" + enc(name)
				if i := slices.IndexFunc(d.Convars, func(c convars.ConVar) bool { return c.Module == module && c.Name == name }); i >= 0 {
					return map[string]any{"url": url, "module": module, "kind": "convar", "entry": d.Convars[i]}, nil
				}
				if i := slices.IndexFunc(d.Commands, func(c convars.ConCommand) bool { return c.Module == module && c.Name == name }); i >= 0 {
					return map[string]any{"url": url, "module": module, "kind": "concommand", "entry": d.Commands[i]}, nil
				}
				return nil, errText(`No convar or concommand named "` + name + `" found in module "` + module + `".`)
			},
		},
		{
			name:  "convar_list",
			title: "List convar/concommand modules",
			description: "Browse the convars dump. Without a module, returns every module with its entry count. " +
				"With a module, lists the convars/concommands in it.",
			params: []param{optStr("module", "Module to list entries for."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := convarsDump(ctx, a.str("game"))
				if err != nil {
					return nil, err
				}
				modules := d.Modules()
				if mod := a.str("module"); mod != "" {
					i := slices.IndexFunc(modules, func(m convars.ConvarModule) bool { return m.Module == mod })
					if i < 0 {
						return nil, errText(`Unknown module "` + mod + `". Call convar_list without "module" to see available modules.`)
					}
					out := capList(modules[i].Items)
					out["module"] = mod
					return out, nil
				}
				return map[string]any{"modules": counts(modules, func(m convars.ConvarModule) (string, int) { return m.Module, len(m.Items) })}, nil
			},
		},
		{
			name:  "convar_search",
			title: "Search convars/concommands with tag filters",
			description: "Search convars and concommands exactly like the convars viewer's filter panel: substring on name, kind, and include/exclude tag filters on module, " +
				"engine flag (lowercase, e.g. cheat, replicated, notify), and attribute (has_default, has_min, has_max, has_callback, has_completion_callback).",
			params: []param{
				optStr("q", "Substring to match in the name."),
				{name: "kind", typ: "string", def: "all", enum: []string{"all", "convar", "concommand"}},
				{name: "modulesInclude", typ: "array", desc: "Only these modules."},
				{name: "modulesExclude", typ: "array", desc: "Exclude these modules."},
				{name: "flagsInclude", typ: "array", desc: "Only entries with all of these engine flags, e.g. cheat."},
				{name: "flagsExclude", typ: "array", desc: "Exclude entries with any of these engine flags."},
				{name: "attrsInclude", typ: "array", enum: attrKeys, desc: "Only entries with all of these attributes."},
				{name: "attrsExclude", typ: "array", enum: attrKeys, desc: "Exclude entries with any of these attributes."},
				gameParam,
			},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game := a.str("game")
				d, err := convarsDump(ctx, game)
				if err != nil {
					return nil, err
				}
				q, kind := strings.ToLower(a.str("q")), a.str("kind")
				type result struct {
					Module string   `json:"module"`
					Name   string   `json:"name"`
					Kind   string   `json:"kind"`
					Flags  []string `json:"flags"`
					Attrs  []string `json:"attrs"`
					URL    string   `json:"url"`
				}
				var out []result
				for _, m := range d.Modules() {
					for _, it := range m.Items {
						if q != "" && !strings.Contains(strings.ToLower(it.Name), q) ||
							kind != "all" && it.Kind != kind ||
							!facet([]string{m.Module}, a.strs("modulesInclude"), a.strs("modulesExclude"), true) ||
							!facet(it.Flags, a.strs("flagsInclude"), a.strs("flagsExclude"), false) ||
							!facet(it.Attrs, a.strs("attrsInclude"), a.strs("attrsExclude"), false) {
							continue
						}
						out = append(out, result{m.Module, it.Name, it.Kind, it.Flags, it.Attrs, base + "/convars-viewer/" + game + "/" + enc(m.Module) + "/" + enc(it.Name)})
					}
				}
				return capList(out), nil
			},
		},
	}},

	{"Panorama", []tool{
		{
			name:        "panorama_lookup",
			title:       "Look up a Panorama CSS property",
			description: "Resolve a Panorama (Source 2 UI) CSS property by name and return its description plus a link to the Panorama viewer.",
			params:      []param{str("name", "Panorama property name, e.g. box-shadow"), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game, name := a.str("game"), a.str("name")
				d, err := panoramaDump(ctx, game)
				if err != nil {
					return nil, err
				}
				p := d.Find(name)
				if p == nil {
					return nil, errText(`No Panorama property named "` + name + `" found.`)
				}
				return map[string]any{"url": base + "/panorama-viewer/" + game + "/" + enc(p.Name), "entry": p}, nil
			},
		},
		{
			name:        "panorama_list",
			title:       "List Panorama CSS properties",
			description: "List every Panorama CSS property name known for a game.",
			params:      []param{gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := panoramaDump(ctx, a.str("game"))
				if err != nil {
					return nil, err
				}
				var names []string
				for _, p := range d.Properties {
					names = append(names, p.Name)
				}
				return capList(names), nil
			},
		},
		{
			name:        "panorama_search",
			title:       "Search Panorama CSS properties",
			description: "Search Panorama CSS property names, exactly like the Panorama viewer's search bar.",
			params:      []param{str("q", "Substring to match against property names."), gameParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				game := a.str("game")
				d, err := panoramaDump(ctx, game)
				if err != nil {
					return nil, err
				}
				type result struct {
					panorama.PanoramaSearchResult
					URL string `json:"url"`
				}
				out := []result{}
				for _, r := range d.Search(a.str("q")) {
					out = append(out, result{r, base + "/panorama-viewer/" + game + "/" + enc(r.Name)})
				}
				return out, nil
			},
		},
	}},

	{"API docs", []tool{
		{
			name:  "apidocs_lookup",
			title: "Look up a SwiftlyS2 API type",
			description: "Resolve a SwiftlyS2 C# API type by exact name (e.g. IPlayerManagerService) and return its declaration/members plus a link to the API docs. " +
				"Optionally narrow to a single member (method/property/field).",
			params: []param{str("name", "Type name, e.g. IPlayerManagerService"), optStr("member", "Member name to narrow the result to, e.g. SendCenterHTML"), branchParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				branch, name, member := a.str("branch"), a.str("name"), a.str("member")
				d, err := apidocs.GetDump(ctx, branch)
				if err != nil {
					return nil, err
				}
				for _, c := range d.Nav() {
					i := slices.IndexFunc(c.Types, func(t apidocs.ApiNavType) bool { return t.Name == name })
					if i < 0 {
						continue
					}
					link := apidocs.TypeLink{CategorySlug: c.Slug, TypeSlug: c.Types[i].Slug}
					_, t := d.Find(link.CategorySlug, link.TypeSlug)
					if t == nil {
						break
					}
					url := base + apidocs.Href(branch, link)
					if member == "" {
						return bareTokens(map[string]any{"url": url, "type": t}), nil
					}
					for _, list := range t.MemberLists() {
						for _, m := range list {
							if strings.EqualFold(m.Name, member) {
								return bareTokens(map[string]any{"url": url + "#" + apidocs.Slugify(m.UID), "type": name, "member": m}), nil
							}
						}
					}
					return nil, errText(`Type "` + name + `" was found, but has no member named "` + member + `".`)
				}
				return nil, errText(`No API type named "` + name + `" found on branch "` + branch + `".`)
			},
		},
		{
			name:  "apidocs_list",
			title: "List SwiftlyS2 API categories and types",
			description: "Browse the SwiftlyS2 C# API docs. Without a category, returns every category with its types. " +
				"With a category, returns just the types in it.",
			params: []param{optStr("category", "Category slug to list types for."), branchParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				d, err := apidocs.GetDump(ctx, a.str("branch"))
				if err != nil {
					return nil, err
				}
				cats := d.Nav()
				if cat := a.str("category"); cat != "" {
					i := slices.IndexFunc(cats, func(c apidocs.ApiNavCategory) bool { return c.Slug == cat })
					if i < 0 {
						return nil, errText(`Unknown category "` + cat + `". Call apidocs_list without "category" to see available categories.`)
					}
					return map[string]any{"category": cats[i].Slug, "types": cats[i].Types}, nil
				}
				type count struct {
					Slug      string `json:"slug"`
					Name      string `json:"name"`
					TypeCount int    `json:"typeCount"`
				}
				var out []count
				for _, c := range cats {
					out = append(out, count{c.Slug, c.Name, len(c.Types)})
				}
				return map[string]any{"categories": out}, nil
			},
		},
		{
			name:        "apidocs_search",
			title:       "Search SwiftlyS2 API docs",
			description: "Search API type names, member names, and summaries by substring, exactly like the API docs search bar.",
			params:      []param{str("q", "Substring to match in type/member names or summaries."), branchParam},
			run: func(ctx context.Context, a args, base string) (any, error) {
				branch := a.str("branch")
				d, err := apidocs.GetDump(ctx, branch)
				if err != nil {
					return nil, err
				}
				type result struct {
					apidocs.ApiDocsSearchResult
					URL string `json:"url"`
				}
				out := []result{}
				for _, r := range d.Search(a.str("q")) {
					url := base + apidocs.Href(branch, apidocs.TypeLink{CategorySlug: r.CategorySlug, TypeSlug: r.TypeSlug})
					if r.Anchor != nil {
						url += "#" + *r.Anchor
					}
					out = append(out, result{r, url})
				}
				return out, nil
			},
		},
	}},

	{"Docs", []tool{
		{
			name:        "docs_list",
			title:       "List every docs page",
			description: "List every SwiftlyS2 docs page with its title and URL.",
			run: func(ctx context.Context, a args, base string) (any, error) {
				pages, err := docs.Pages(ctx)
				if err != nil {
					return nil, errText("Docs are temporarily unavailable.")
				}
				type page struct {
					Title string `json:"title"`
					Slug  string `json:"slug"`
					URL   string `json:"url"`
				}
				out := []page{}
				for _, p := range pages {
					out = append(out, page{p.Title, p.Slug, base + docs.Href(p.Slug)})
				}
				return map[string]any{"pages": out}, nil
			},
		},
		{
			name:        "docs_search",
			title:       "Search docs pages",
			description: "Search docs page bodies and headings by substring, exactly like the docs sidebar search bar. Returns matching pages with the heading/snippet and a deep link.",
			params:      []param{str("q", "Substring to match.")},
			run: func(ctx context.Context, a args, base string) (any, error) {
				res, err := docs.Search(ctx, a.str("q"))
				if err != nil {
					return nil, err
				}
				type result struct {
					docs.DocsSearchResult
					URL string `json:"url"`
				}
				out := []result{}
				for _, r := range res {
					url := base + docs.Href(r.Slug)
					if r.Anchor != nil {
						url += "#" + *r.Anchor
					}
					out = append(out, result{r, url})
				}
				return out, nil
			},
		},
	}},
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func facet(have, include, exclude []string, single bool) bool {
	if single && len(include) > 0 && !slices.Contains(include, have[0]) {
		return false
	}
	for _, x := range include {
		if !single && !slices.Contains(have, x) {
			return false
		}
	}
	for _, x := range exclude {
		if slices.Contains(have, x) {
			return false
		}
	}
	return true
}

func counts[T any](items []T, f func(T) (string, int)) []map[string]any {
	out := []map[string]any{}
	for _, it := range items {
		name, n := f(it)
		out = append(out, map[string]any{"module": name, "count": n})
	}
	return out
}

func schemaDump(ctx context.Context, game string) (*schema.Dump, error) {
	if _, ok := dumps.GetGame(game); !ok {
		return nil, unknownGame(game)
	}
	return schema.GetDump(ctx, game, dumps.LatestRef)
}

func entitiesDump(ctx context.Context, game string) (*schema.EntitiesDump, error) {
	if _, ok := dumps.GetGame(game); !ok {
		return nil, unknownGame(game)
	}
	return schema.GetEntitiesDump(ctx, game, dumps.LatestRef)
}

func protobufDump(ctx context.Context, game string) (*protobuf.Dump, error) {
	if _, ok := dumps.GetGame(game); !ok {
		return nil, unknownGame(game)
	}
	return protobuf.GetDump(ctx, game, dumps.LatestRef)
}

func gameEventsDump(ctx context.Context, game string) (*gameevents.Dump, error) {
	if _, ok := dumps.GetGame(game); !ok {
		return nil, unknownGame(game)
	}
	return gameevents.GetDump(ctx, game, dumps.LatestRef)
}

func convarsDump(ctx context.Context, game string) (*convars.Dump, error) {
	if _, ok := dumps.GetGame(game); !ok {
		return nil, unknownGame(game)
	}
	return convars.GetDump(ctx, game, dumps.LatestRef)
}

func panoramaDump(ctx context.Context, game string) (*panorama.Dump, error) {
	if _, ok := dumps.GetGame(game); !ok {
		return nil, unknownGame(game)
	}
	return panorama.GetDump(ctx, game, dumps.LatestRef)
}
