package docs

import (
	"strings"
	"testing"
)

func TestExtractCode(t *testing.T) {
	src := "Intro\n\n```csharp\nvar x = 1;\n```\n\n- item\n\n    ~~~json\n    {\n    }\n    ~~~\n\nend\n"
	content, blocks := extractCode(src)

	if !strings.Contains(content, "<CodeBlock index={0} />\n") || !strings.Contains(content, "<CodeBlock index={1} />\n") {
		t.Fatalf("placeholders missing:\n%s", content)
	}
	if strings.Contains(content, "var x") || strings.Contains(content, "{\n") {
		t.Errorf("code left in the page:\n%s", content)
	}
	if !strings.Contains(content, "    <CodeBlock index={1} />") {
		t.Errorf("indentation of the indented fence lost:\n%q", content)
	}
	if len(blocks) != 2 {
		t.Fatalf("got %d blocks, want 2", len(blocks))
	}
	if !strings.Contains(blocks[0], "<span") || !strings.Contains(blocks[0], "var") {
		t.Errorf("csharp block not highlighted: %q", blocks[0])
	}
	if strings.Contains(blocks[1], "    {") {
		t.Errorf("indent not removed from the block: %q", blocks[1])
	}
}

func TestExtractCodeUnclosed(t *testing.T) {
	src := "text\n```csharp\nnever closed\n"
	content, blocks := extractCode(src)
	if content != src || len(blocks) != 0 {
		t.Errorf("unclosed fence should be left as written, got %q and %d blocks", content, len(blocks))
	}
}

func TestExtractCodeInlineBackticksAreNotFences(t *testing.T) {
	src := "Use ```x``` inline.\n"
	if content, blocks := extractCode(src); content != src || len(blocks) != 0 {
		t.Errorf("inline code treated as a fence: %q", content)
	}
}
