package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/search"
)

const maxListItems = 200

type param struct {
	name, typ, desc string
	required        bool
	def             any
	enum            []string
}

func str(name, desc string) param {
	return param{name: name, typ: "string", desc: desc, required: true}
}
func optStr(name, desc string) param { return param{name: name, typ: "string", desc: desc} }

var gameParam = param{name: "game", typ: "string", def: dumps.DefaultGameID, enum: gameIDs(),
	desc: "Game id. One of: " + strings.Join(gameIDs(), ", ") + "."}

func gameIDs() []string {
	var ids []string
	for _, g := range dumps.Games {
		ids = append(ids, g.ID)
	}
	return ids
}

type args map[string]any

func (a args) str(k string) string {
	s, _ := a[k].(string)
	return s
}

func (a args) strs(k string) []string {
	var out []string
	list, _ := a[k].([]any)
	for _, v := range list {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

type errText string

func (e errText) Error() string { return string(e) }

type tool struct {
	name, title, description string
	params                   []param
	run                      func(ctx context.Context, a args, base string) (any, error)
}

type group struct {
	domain string
	tools  []tool
}

func (t tool) schema() *jsonschema.Schema {
	s := &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{}}
	for _, p := range t.params {
		ps := &jsonschema.Schema{Type: p.typ, Description: p.desc}
		if p.typ == "array" {
			ps.Items = &jsonschema.Schema{Type: "string"}
			if p.enum != nil {
				ps.Items.Enum = toAny(p.enum)
			}
		} else if p.enum != nil {
			ps.Enum = toAny(p.enum)
		}
		if p.def != nil {
			ps.Default, _ = json.Marshal(p.def)
		}
		s.Properties[p.name] = ps
		if p.required {
			s.Required = append(s.Required, p.name)
		}
	}
	return s
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

func (t tool) check(a args) error {
	for _, p := range t.params {
		v, ok := a[p.name]
		if !ok || v == nil {
			if p.required {
				return errText(fmt.Sprintf("Invalid arguments: %q is required.", p.name))
			}
			if p.def != nil {
				a[p.name] = p.def
			}
			continue
		}
		switch p.typ {
		case "string":
			s, ok := v.(string)
			if !ok || p.enum != nil && !slices.Contains(p.enum, s) {
				return errText(fmt.Sprintf("Invalid arguments: %q must be %s.", p.name, describe(p)))
			}
		case "boolean":
			if _, ok := v.(bool); !ok {
				return errText(fmt.Sprintf("Invalid arguments: %q must be a boolean.", p.name))
			}
		case "array":
			list, ok := v.([]any)
			if !ok {
				return errText(fmt.Sprintf("Invalid arguments: %q must be an array of strings.", p.name))
			}
			for _, x := range list {
				if s, ok := x.(string); !ok || p.enum != nil && !slices.Contains(p.enum, s) {
					return errText(fmt.Sprintf("Invalid arguments: %q items must be %s.", p.name, describe(p)))
				}
			}
		}
	}
	return nil
}

func describe(p param) string {
	if p.enum != nil {
		return fmt.Sprintf("one of %v", p.enum)
	}
	return "a string"
}

func textResult(v any) *sdk.CallToolResult {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	enc.Encode(v)
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(bytes.TrimRight(b.Bytes(), "\n"))}}}
}

func errorResult(msg string) *sdk.CallToolResult {
	r := &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: msg}}}
	r.IsError = true
	return r
}

func newServer(base string) *sdk.Server {
	s := sdk.NewServer(&sdk.Implementation{Name: "swiftlys2", Version: "1.0.0"}, nil)
	for _, g := range groups {
		for _, t := range g.tools {
			s.AddTool(&sdk.Tool{Name: t.name, Title: t.title, Description: t.description, InputSchema: t.schema()},
				func(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
					a := args{}
					if len(req.Params.Arguments) > 0 {
						if err := json.Unmarshal(req.Params.Arguments, &a); err != nil {
							return errorResult("Invalid arguments: " + err.Error()), nil
						}
					}
					if err := t.check(a); err != nil {
						return errorResult(err.Error()), nil
					}
					out, err := t.run(ctx, a, base)
					if err != nil {
						msg := err.Error()
						if _, ok := err.(errText); !ok {
							msg = "Tool failed: " + msg
						}
						return errorResult(msg), nil
					}
					return textResult(out), nil
				})
		}
	}
	return s
}

func bareTokens(v any) any {
	var tree any
	b, _ := json.Marshal(v)
	json.Unmarshal(b, &tree)
	var walk func(any) any
	walk = func(x any) any {
		switch t := x.(type) {
		case map[string]any:
			if s, ok := t["text"].(string); ok && len(t) == 1 {
				return s
			}
			for k, v := range t {
				t[k] = walk(v)
			}
		case []any:
			for i, v := range t {
				t[i] = walk(v)
			}
		}
		return x
	}
	return walk(tree)
}

func capList[T any](items []T) map[string]any {
	if items == nil {
		items = []T{}
	}
	return map[string]any{"items": items[:min(len(items), maxListItems)], "total": len(items), "truncated": len(items) > maxListItems}
}

type ToolParamInfo struct {
	Name        string   `json:"name" proto:"1"`
	Type        string   `json:"type" proto:"2"`
	Required    bool     `json:"required" proto:"3"`
	Description string   `json:"description,omitempty" proto:"4"`
	Default     string   `json:"default,omitempty" proto:"5"`
	EnumValues  []string `json:"enumValues,omitempty" proto:"6"`
}

type ToolInfo struct {
	Name        string          `json:"name" proto:"1"`
	Title       string          `json:"title" proto:"2"`
	Description string          `json:"description" proto:"3"`
	Params      []ToolParamInfo `json:"params" proto:"4"`
}

type ToolGroupInfo struct {
	Domain string     `json:"domain" proto:"1"`
	Tools  []ToolInfo `json:"tools" proto:"2"`
}

func Tools() []ToolGroupInfo {
	out := make([]ToolGroupInfo, len(groups))
	for i, g := range groups {
		out[i] = ToolGroupInfo{Domain: g.domain}
		for _, t := range g.tools {
			info := ToolInfo{Name: t.name, Title: t.title, Description: t.description, Params: []ToolParamInfo{}}
			for _, p := range t.params {
				pi := ToolParamInfo{Name: p.name, Type: p.typ, Required: p.required, Description: p.desc, EnumValues: p.enum}
				if p.enum != nil && p.typ != "array" {
					pi.Type = "enum"
				}
				if p.def != nil {
					b, _ := json.Marshal(p.def)
					pi.Default = string(b)
				}
				info.Params = append(info.Params, pi)
			}
			out[i].Tools = append(out[i].Tools, info)
		}
	}
	return out
}

func ToolNames() []string {
	var out []string
	for _, g := range groups {
		for _, t := range g.tools {
			out = append(out, t.name)
		}
	}
	return out
}

func Register(api *server.API) {
	h := sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server {
		return newServer(search.BaseURL(r))
	}, &sdk.StreamableHTTPOptions{
		Stateless:                  true,
		JSONResponse:               true,
		DisableLocalhostProtection: true,
	})
	server.Handle(api, "/api/mcp", h)

	type ToolsOutput struct {
		Body struct {
			Groups []ToolGroupInfo `json:"groups" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/mcp/tools", func(context.Context, *struct{}) (*ToolsOutput, error) {
		out := &ToolsOutput{}
		out.Body.Groups = Tools()
		return out, nil
	}, func(o *server.Operation) {
		o.Tags = []string{"mcp"}
		o.Summary = "The MCP server's tools, for the /ai page"
	})
}
