package schema

import (
	"testing"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

func TestFieldName(t *testing.T) {
	for in, want := range map[string]string{
		"m_flSpeed": "Speed", "m_fFlags": "Flags", "m_iHealth": "Health", "m_hOwner": "Owner",
		"m_bAlive": "Alive", "m_name": "Name", "m_Flags": "Flags", "m_vecOrigin": "Origin",
	} {
		if got := FieldName(in); got != want {
			t.Errorf("FieldName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFieldDisplays(t *testing.T) {
	c := &Class{Fields: []Field{
		{Name: "m_hOwner", Kind: "ref", Type: "CHandle< CBaseEntity >"},
		{Name: "m_szName", Kind: "fixed_array", Type: "char"},
		{Name: "m_vec", Kind: "ref", Type: "CUtlVector< int32 >"},
		{Name: "m_Thing", Kind: "ref", Type: "CThing"},
		{Name: "m_Thing2", Kind: "ref", Type: "KeyValues3"},
		{Name: "m_flSpeed", Kind: "ref", Type: "float32"},
		{Name: "m_flSpeed", Kind: "ref", Type: "float32"},
	}}
	got := ClassFieldDisplays(c, map[string]bool{"CThing": true}, nil)
	want := []FieldDisplay{
		{"Owner", "CHandle<CBaseEntity>"}, {"Name", "string"}, {"Vec", "CUtlVector<int>"},
		{"Thing", "CThing"}, {"Thing2", "SchemaUntypedField /* KeyValues3 */"},
		{"Speed", "float"}, {"Speed1", "float"},
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("field %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseIntFlexible(t *testing.T) {
	for in, want := range map[string]int64{"12": 12, "0x1f": 31, "12abc": 12, "-5": -5} {
		if got, ok := dumps.ParseIntFlexible(in); !ok || got != want {
			t.Errorf("ParseIntFlexible(%q) = %d, %v", in, got, ok)
		}
	}
	if _, ok := dumps.ParseIntFlexible("abc"); ok {
		t.Error("abc parsed")
	}
}
