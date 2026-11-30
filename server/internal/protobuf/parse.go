package protobuf

import (
	"regexp"
	"strconv"
	"strings"
)

type ProtoField struct {
	Name         string  `json:"name" proto:"1"`
	Number       int32   `json:"number" proto:"2"`
	Label        string  `json:"label" proto:"3"`
	Type         string  `json:"type" proto:"4"`
	DefaultValue *string `json:"defaultValue,omitempty" proto:"5"`
}

type ProtoMessage struct {
	Name   string       `json:"name"`
	Fields []ProtoField `json:"fields"`
}

type ProtoEnumValue struct {
	Name  string `json:"name" proto:"1"`
	Value int32  `json:"value" proto:"2"`
}

type ProtoEnum struct {
	Name   string           `json:"name"`
	Values []ProtoEnumValue `json:"values"`
}

type ParsedFile struct {
	Imports  []string
	Messages []*ProtoMessage
	Enums    []*ProtoEnum
}

var (
	blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	lineComment  = regexp.MustCompile(`(?m)//.*$`)
	fieldRe      = regexp.MustCompile(`^(optional|required|repeated)\s+([\w.]+)\s+(\w+)\s*=\s*(-?\d+)\s*(?:\[([^\]]*)\])?\s*$`)
	oneofFieldRe = regexp.MustCompile(`^([\w.]+)\s+(\w+)\s*=\s*(-?\d+)\s*(?:\[([^\]]*)\])?\s*$`)
	enumValueRe  = regexp.MustCompile(`^(\w+)\s*=\s*(-?\d+)\s*$`)
	importRe     = regexp.MustCompile(`^import\s+(?:public\s+|weak\s+)?"([^"]+)"\s*$`)
	defaultRe    = regexp.MustCompile(`default\s*=\s*([^,\]]+)`)
	messageOpen  = regexp.MustCompile(`^message\s+(\w+)`)
	enumOpen     = regexp.MustCompile(`^enum\s+(\w+)`)
	oneofOpen    = regexp.MustCompile(`^oneof\s+\w+`)
)

func defaultOf(options string) *string {
	if m := defaultRe.FindStringSubmatch(options); m != nil {
		v := strings.TrimSpace(m[1])
		return &v
	}
	return nil
}

func atoi32(s string) int32 {
	n, _ := strconv.ParseInt(s, 10, 32)
	return int32(n)
}

type container struct {
	kind    string
	message *ProtoMessage
	enum    *ProtoEnum
}

func ParseFile(source string) ParsedFile {
	clean := lineComment.ReplaceAllString(blockComment.ReplaceAllString(source, ""), "")
	var out ParsedFile
	stack := []container{{kind: "root"}}
	prefixes := []string{""}
	var buf strings.Builder

	currentMessage := func() *ProtoMessage {
		for i := len(stack) - 1; i >= 0; i-- {
			switch stack[i].kind {
			case "message", "oneof":
				return stack[i].message
			case "skip":
				return nil
			}
		}
		return nil
	}

	statement := func(raw string) {
		stmt := strings.TrimSpace(raw)
		if stmt == "" {
			return
		}
		top := stack[len(stack)-1]
		switch top.kind {
		case "skip":
			return
		case "root":
			if m := importRe.FindStringSubmatch(stmt); m != nil {
				out.Imports = append(out.Imports, m[1])
			}
			return
		case "enum":
			if m := enumValueRe.FindStringSubmatch(stmt); m != nil {
				top.enum.Values = append(top.enum.Values, ProtoEnumValue{m[1], atoi32(m[2])})
			}
			return
		}
		msg := currentMessage()
		if msg == nil {
			return
		}
		if top.kind == "oneof" {
			if m := oneofFieldRe.FindStringSubmatch(stmt); m != nil {
				msg.Fields = append(msg.Fields, ProtoField{m[2], atoi32(m[3]), "optional", m[1], defaultOf(m[4])})
			}
			return
		}
		if m := fieldRe.FindStringSubmatch(stmt); m != nil {
			msg.Fields = append(msg.Fields, ProtoField{m[3], atoi32(m[4]), m[1], m[2], defaultOf(m[5])})
		}
	}

	open := func() {
		opener := strings.TrimSpace(buf.String())
		buf.Reset()
		prefix := prefixes[len(prefixes)-1]
		qualify := func(name string) string {
			if prefix == "" {
				return name
			}
			return prefix + "." + name
		}
		if m := messageOpen.FindStringSubmatch(opener); m != nil {
			msg := &ProtoMessage{Name: qualify(m[1])}
			out.Messages = append(out.Messages, msg)
			stack = append(stack, container{kind: "message", message: msg})
			prefixes = append(prefixes, msg.Name)
			return
		}
		if m := enumOpen.FindStringSubmatch(opener); m != nil {
			en := &ProtoEnum{Name: qualify(m[1])}
			out.Enums = append(out.Enums, en)
			stack = append(stack, container{kind: "enum", enum: en})
			prefixes = append(prefixes, en.Name)
			return
		}
		if oneofOpen.MatchString(opener) {
			if msg := currentMessage(); msg != nil {
				stack = append(stack, container{kind: "oneof", message: msg})
			} else {
				stack = append(stack, container{kind: "skip"})
			}
			prefixes = append(prefixes, prefix)
			return
		}
		stack = append(stack, container{kind: "skip"})
		prefixes = append(prefixes, prefix)
	}

	for _, ch := range clean {
		switch ch {
		case '{':
			open()
		case '}':
			statement(buf.String())
			buf.Reset()
			if len(stack) > 1 {
				stack, prefixes = stack[:len(stack)-1], prefixes[:len(prefixes)-1]
			}
		case ';':
			statement(buf.String())
			buf.Reset()
		default:
			buf.WriteRune(ch)
		}
	}
	return out
}
