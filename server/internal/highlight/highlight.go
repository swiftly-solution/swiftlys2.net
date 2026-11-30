package highlight

import (
	"bytes"
	"html"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

var (
	style     = styles.Get("github-dark")
	formatter = chromahtml.New(chromahtml.WithClasses(false), chromahtml.PreventSurroundingPre(true))
)

var aliases = map[string]string{"jsonc": "json", "text": "plaintext", "": "plaintext", "cs": "csharp", "c#": "csharp", "sh": "bash"}

func Code(lang, code string) string {
	name := strings.ToLower(strings.TrimSpace(lang))
	if a, ok := aliases[name]; ok {
		name = a
	}
	lexer := lexers.Get(name)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, code)
	if err != nil {
		return html.EscapeString(code)
	}
	var b bytes.Buffer
	if err := formatter.Format(&b, style, it); err != nil {
		return html.EscapeString(code)
	}
	return b.String()
}
