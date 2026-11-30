package llms

import (
	"context"
	"net/http"
	"strings"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/docs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/github"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/mcp"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/search"
)

const discordURL = "https://swiftlys2.net/discord"

func Index(ctx context.Context, base string) (string, []docs.DocPageInfo) {
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	line("# SwiftlyS2")
	line("")
	line("> SwiftlyS2 is a C# plugin framework for Counter-Strike 2 (Source 2). This file points AI agents and LLMs at the site's docs, API reference, data viewers, and its MCP server for live lookups.")
	line("")
	line("## Docs")
	pages, err := docs.Pages(ctx)
	if err != nil {
		line("- [Docs](" + base + "/docs)")
	}
	for _, p := range pages {
		line("- [" + p.Title + "](" + base + docs.Href(p.Slug) + ")")
	}
	line("")
	line("## API reference")
	line("- [C# API docs](" + base + "/api-docs/stable)")
	line("")
	line("## Data viewers")
	line("- [Schema viewer](" + base + "/schema-viewer)")
	line("- [Entity viewer](" + base + "/entity-viewer)")
	line("- [Protobuf viewer](" + base + "/protobuf-viewer)")
	line("- [Game events viewer](" + base + "/gameevents-viewer)")
	line("- [ConVars & ConCommands viewer](" + base + "/convars-viewer)")
	line("- [Panorama property viewer](" + base + "/panorama-viewer)")
	line("")
	line("## AI tools")
	line("- [AI tools overview](" + base + "/ai) - how to connect an MCP client")
	line("- MCP server endpoint: `" + base + "/api/mcp` (Streamable HTTP) - tools: " + strings.Join(mcp.ToolNames(), ", "))
	line("- [Full docs dump](" + base + "/llms-full.txt)")
	line("")
	line("## Project")
	line("- [GitHub](" + github.RepoURL + ")")
	line("- [Discord](" + discordURL + ")")
	return b.String(), pages
}

func text(build func(r *http.Request) string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(build(r)))
	})
}

func Register(api *server.API) {
	server.Handle(api, "GET /llms.txt", text(func(r *http.Request) string {
		s, _ := Index(r.Context(), search.BaseURL(r))
		return s
	}))
	server.Handle(api, "GET /llms-full.txt", text(func(r *http.Request) string {
		base := search.BaseURL(r)
		header, pages := Index(r.Context(), base)
		sections := []string{header, "\n---\n"}
		for _, p := range pages {
			if src, err := docs.PageSource(r.Context(), p.Page); err == nil {
				sections = append(sections, "\n## "+base+docs.Href(p.Slug)+"\n\n"+src+"\n")
			}
		}
		return strings.Join(sections, "\n")
	}))
}
