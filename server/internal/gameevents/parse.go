package gameevents

import (
	"regexp"
	"strings"
)

type GameEventField struct {
	Name    string `json:"name" proto:"1"`
	Type    string `json:"type" proto:"2"`
	Comment string `json:"comment" proto:"3"`
}

type Event struct {
	Name    string           `json:"name"`
	Comment string           `json:"comment"`
	Fields  []GameEventField `json:"fields"`
	Files   []string         `json:"files"`
}

var knownFieldTypes = map[string]bool{
	"string": true, "bool": true, "byte": true, "short": true, "long": true, "int": true, "float": true,
	"uint64": true, "player_controller": true, "player_controller_and_pawn": true, "player_pawn": true, "ehandle": true,
}

var (
	eventNameRe = regexp.MustCompile(`^"([^"]+)"`)
	fieldRe     = regexp.MustCompile(`^"([^"]+)"\s+"([^"]+)"(?:\s*//\s*(.*))?$`)
)

func inlineComment(line string) string {
	if i := strings.Index(line, "//"); i >= 0 {
		return strings.TrimSpace(line[i+2:])
	}
	return ""
}

func mergeField(existing *GameEventField, incoming GameEventField) {
	if existing.Comment == "" && incoming.Comment != "" {
		existing.Comment = incoming.Comment
	}
	if !knownFieldTypes[existing.Type] && knownFieldTypes[incoming.Type] {
		existing.Type = incoming.Type
	}
}

func addField(ev *Event, f GameEventField) {
	for i := range ev.Fields {
		if ev.Fields[i].Name == f.Name {
			mergeField(&ev.Fields[i], f)
			return
		}
	}
	ev.Fields = append(ev.Fields, f)
}

func blank(line string) bool {
	t := strings.TrimSpace(line)
	return t == "" || strings.HasPrefix(t, "//")
}

func parseFile(content string) []*Event {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	byName := map[string]*Event{}
	var order []*Event
	getOrCreate := func(name string) *Event {
		ev := byName[name]
		if ev == nil {
			ev = &Event{Name: name}
			byName[name] = ev
			order = append(order, ev)
		}
		return ev
	}
	nextContent := func(k int) int {
		for k < len(lines) && blank(lines[k]) {
			k++
		}
		return k
	}

	var parseBlock func(start int, event *Event) int
	parseBlock = func(start int, event *Event) int {
		i, depth := start, 1
		for i < len(lines) && depth > 0 {
			raw := strings.TrimSpace(lines[i])
			i++
			switch {
			case raw == "" || strings.HasPrefix(raw, "//"):
				continue
			case strings.HasPrefix(raw, "}"):
				depth--
				continue
			case strings.HasPrefix(raw, "{"):
				depth++
				continue
			}

			if m := eventNameRe.FindStringSubmatch(raw); m != nil && !strings.Contains(raw, `""`) {
				name, comment := m[1], inlineComment(lines[i-1])
				named := func() {
					ev := getOrCreate(name)
					if comment != "" && ev.Comment == "" {
						ev.Comment = comment
					}
				}
				if strings.Contains(lines[i-1], "{}") {
					named()
					continue
				}
				k := nextContent(i)
				if k < len(lines) && strings.TrimSpace(lines[k]) == "{}" {
					named()
					i = k + 1
					continue
				}
				if k < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[k]), "{") {
					named()
					i = parseBlock(k+1, getOrCreate(name))
					continue
				}
			}

			if m := fieldRe.FindStringSubmatch(raw); m != nil && event != nil {
				typ := strings.ToLower(m[2])
				switch typ {
				case "none", "local", "1", "0":
					continue
				case "uint64_t":
					typ = "uint64"
				case "ehandle_t":
					typ = "ehandle"
				}
				addField(event, GameEventField{m[1], typ, m[3]})
			}
		}
		return i
	}

	for i := 0; i < len(lines); {
		raw := strings.TrimSpace(lines[i])
		i++
		if raw == "" || strings.HasPrefix(raw, "//") || !eventNameRe.MatchString(raw) {
			continue
		}
		j := nextContent(i)
		if j >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[j]), "{") {
			continue
		}
		i = parseBlock(j+1, nil)
	}
	return order
}
