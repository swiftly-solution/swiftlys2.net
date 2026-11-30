package docs

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/github"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/highlight"
)

type Rendered struct {
	Slug       string
	Title      string
	Content    string
	CodeBlocks []string
	Refs       map[string]DocRef
	Downloads  map[string]github.DownloadLink
}

var refTag = regexp.MustCompile(`<(SchemaRef|EntityRef|ProtobufRef|GameEventRef|ConvarRef|ApiRef)((?:\s+\w+="[^"]*")*)\s*/?>`)
var downloadTag = regexp.MustCompile(`<Download((?:\s+\w+="[^"]*")*)\s*/?>`)
var refAttr = regexp.MustCompile(`(\w+)="([^"]*)"`)

var refKinds = map[string]string{
	"SchemaRef": "schema", "EntityRef": "entity", "ProtobufRef": "protobuf",
	"GameEventRef": "gameevent", "ConvarRef": "convar", "ApiRef": "api",
}

func RefKey(kind, name, member, game string) string {
	return kind + "|" + name + "|" + member + "|" + game
}

func DownloadKey(version, os string) string { return version + "|" + os }

func Render(ctx context.Context, slug string) (r Rendered, ok bool, err error) {
	m, err := GetMeta(ctx)
	if err != nil {
		return r, false, err
	}
	ref, ok := FindPage(m, strings.Split(slug, "/"))
	if !ok {
		return r, false, nil
	}
	src, err := PageSource(ctx, ref.Page)
	if err != nil {
		return r, false, err
	}
	content, blocks := extractCode(StripFrontmatter(src))
	r = Rendered{Slug: ref.Slug, Title: FrontmatterTitle(src), Content: content, CodeBlocks: blocks, Refs: resolveRefs(ctx, content), Downloads: resolveDownloads(ctx, content)}
	return r, true, nil
}

func Warm(ctx context.Context) error {
	pages, err := Pages(ctx)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, p := range pages {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			Render(ctx, p.Slug)
		}()
	}
	wg.Wait()
	return nil
}

func resolveDownloads(ctx context.Context, content string) map[string]github.DownloadLink {
	out := map[string]github.DownloadLink{}
	for _, m := range downloadTag.FindAllStringSubmatch(content, -1) {
		attrs := map[string]string{}
		for _, a := range refAttr.FindAllStringSubmatch(m[1], -1) {
			attrs[a[1]] = a[2]
		}
		key := DownloadKey(attrs["version"], attrs["os"])
		if _, done := out[key]; done {
			continue
		}
		if d := github.FindDownload(ctx, attrs["version"], attrs["os"]); d != nil {
			out[key] = *d
		}
	}
	return out
}

func resolveRefs(ctx context.Context, content string) map[string]DocRef {
	type job struct{ kind, name, member, game string }
	jobs := map[string]job{}
	for _, m := range refTag.FindAllStringSubmatch(content, -1) {
		attrs := map[string]string{}
		for _, a := range refAttr.FindAllStringSubmatch(m[2], -1) {
			attrs[a[1]] = a[2]
		}
		if attrs["name"] == "" {
			continue
		}
		j := job{refKinds[m[1]], attrs["name"], attrs["member"], attrs["game"]}
		jobs[RefKey(j.kind, j.name, j.member, j.game)] = j
	}

	var mu sync.Mutex
	out := make(map[string]DocRef, len(jobs))
	var wg sync.WaitGroup
	for key, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			game := j.game
			if game == "" {
				game = dumps.DefaultGameID
			}
			if ref := ResolveRef(ctx, j.kind, j.name, j.member, game); ref != nil {
				mu.Lock()
				out[key] = *ref
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return out
}

func extractCode(src string) (string, []string) {
	lines := strings.SplitAfter(src, "\n")
	var out strings.Builder
	var blocks []string
	for i := 0; i < len(lines); i++ {
		marker, n, info, indent, ok := openFence(lines[i])
		if !ok {
			out.WriteString(lines[i])
			continue
		}
		end := -1
		for j := i + 1; j < len(lines); j++ {
			if closesFence(lines[j], marker, n) {
				end = j
				break
			}
		}
		if end < 0 {
			out.WriteString(lines[i])
			continue
		}
		var code strings.Builder
		for _, l := range lines[i+1 : end] {
			code.WriteString(dedent(l, indent))
		}
		out.WriteString(strings.Repeat(" ", indent))
		fmt.Fprintf(&out, "<CodeBlock index={%d} />\n", len(blocks))
		blocks = append(blocks, highlight.Code(firstWord(info), strings.TrimSuffix(code.String(), "\n")))
		i = end
	}
	return out.String(), blocks
}

func openFence(line string) (marker byte, n int, info string, indent int, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	indent = len(line) - len(trimmed)
	if len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0, "", 0, false
	}
	marker = trimmed[0]
	for n < len(trimmed) && trimmed[n] == marker {
		n++
	}
	if n < 3 {
		return 0, 0, "", 0, false
	}
	info = strings.TrimSpace(strings.TrimRight(trimmed[n:], "\r\n"))
	if marker == '`' && strings.Contains(info, "`") {
		return 0, 0, "", 0, false
	}
	return marker, n, info, indent, true
}

func closesFence(line string, marker byte, n int) bool {
	t := strings.TrimSpace(line)
	if len(t) < n {
		return false
	}
	for i := 0; i < len(t); i++ {
		if t[i] != marker {
			return false
		}
	}
	return true
}

func dedent(line string, indent int) string {
	for i := 0; i < indent && strings.HasPrefix(line, " "); i++ {
		line = line[1:]
	}
	return line
}

func firstWord(info string) string {
	if f := strings.Fields(info); len(f) > 0 {
		return f[0]
	}
	return ""
}
