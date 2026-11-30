package gameevents

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"strconv"
	"strings"
)

type csInfo struct {
	csType string
	canSet bool
}

var typeMap = map[string]csInfo{
	"string": {"string", true}, "bool": {"bool", true}, "byte": {"byte", true}, "short": {"short", true},
	"long": {"int", true}, "int": {"int", true}, "float": {"float", true}, "uint64": {"ulong", true},
	"player_controller": {"int", true}, "player_controller_and_pawn": {"int", true},
	"player_pawn": {"int", false}, "ehandle": {"nint", true},
}

var fieldOverrides = map[string]map[string]csInfo{
	"player_hurt": {
		"health": {"int", true}, "armor": {"int", true}, "dmg_health": {"int", true},
		"dmg_armor": {"int", true}, "hitgroup": {"HitGroup_t", true},
	},
	"player_death": {
		"dmg_health": {"int", true}, "dmg_armor": {"int", true}, "hitgroup": {"HitGroup_t", true},
	},
}

var nonIdent = regexp.MustCompile(`[^0-9a-zA-Z_]`)

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func PascalCase(name string) string {
	var b strings.Builder
	for _, p := range strings.Split(nonIdent.ReplaceAllString(name, "_"), "_") {
		b.WriteString(upperFirst(p))
	}
	s := b.String()
	if s == "" {
		return "Unnamed"
	}
	if s[0] >= '0' && s[0] <= '9' {
		s = "E" + s
	}
	return s
}

func propertyBaseName(field string) string {
	if strings.ToLower(field) == "userid" {
		return "UserId"
	}
	if strings.Contains(field, "_") {
		return PascalCase(field)
	}
	return upperFirst(field)
}

func InterfaceName(event string) string { return "Event" + PascalCase(event) }

func HashHex(event string) string {
	h := fnv.New32a()
	h.Write([]byte(event))
	return fmt.Sprintf("0x%08X", h.Sum32())
}

type GameEventProperty struct {
	Kind           string `json:"kind" enum:"plain,player" proto:"1"`
	Name           string `json:"name" proto:"2"`
	CSType         string `json:"csType" proto:"3"`
	CanSet         bool   `json:"canSet" proto:"4"`
	IsActualOf     string `json:"isActualOf" proto:"5"`
	BaseName       string `json:"baseName" proto:"6"`
	ControllerName string `json:"controllerName" proto:"7"`
	PawnName       string `json:"pawnName" proto:"8"`
	PlayerName     string `json:"playerName" proto:"9"`
	RawName        string `json:"rawName" proto:"10"`
}

func Properties(ev *Event) []GameEventProperty {
	used := map[string]int{}
	unique := func(base string) string {
		n, ok := used[base]
		if !ok {
			used[base] = 1
			return base
		}
		used[base] = n + 1
		return base + strconv.Itoa(n+1)
	}
	props := []GameEventProperty{}
	for _, f := range ev.Fields {
		if f.Type == "player_controller" || f.Type == "player_controller_and_pawn" || strings.ToLower(f.Name) == "userid" {
			base := propertyBaseName(f.Name)
			props = append(props, GameEventProperty{
				Kind: "player", BaseName: base,
				ControllerName: unique(base + "Controller"), PawnName: unique(base + "Pawn"),
				PlayerName: unique(base + "Player"), RawName: unique(base),
			})
			continue
		}
		info, ok := typeMap[f.Type]
		if !ok {
			continue
		}
		name := unique(propertyBaseName(f.Name))
		props = append(props, GameEventProperty{Kind: "plain", Name: name, CSType: info.csType, CanSet: info.canSet})
		if o, ok := fieldOverrides[ev.Name][f.Name]; ok {
			props = append(props, GameEventProperty{Kind: "plain", Name: unique("Actual" + name), CSType: o.csType, CanSet: o.canSet, IsActualOf: name})
		}
	}
	return props
}
