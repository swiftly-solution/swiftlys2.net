package gameevents

import "testing"

func TestParseFile(t *testing.T) {
	src := "\"ModEvents\"\r\n{\r\n\t\"player_death\" // someone died\r\n\t{\r\n\t\t\"userid\" \"player_controller\" // victim\r\n\t\t\"weapon\" \"string\"\r\n\t\t\"local\" \"1\"\r\n\t\t\"id\" \"uint64_t\"\r\n\t}\r\n\t\"round_start\" {}\r\n}\r\n"
	evs := parseFile(src)
	if len(evs) != 2 || evs[0].Name != "player_death" || evs[1].Name != "round_start" {
		t.Fatalf("events = %+v", evs)
	}
	d := evs[0]
	if d.Comment != "someone died" || len(d.Fields) != 3 {
		t.Fatalf("player_death = %+v", d)
	}
	if f := d.Fields[0]; f != (GameEventField{"userid", "player_controller", "victim"}) {
		t.Errorf("field 0 = %+v", f)
	}
	if d.Fields[2].Type != "uint64" {
		t.Errorf("uint64_t not normalized: %+v", d.Fields[2])
	}
	props := Properties(d)
	if props[0].Kind != "player" || props[0].ControllerName != "UserIdController" || props[1].Name != "Weapon" {
		t.Errorf("properties = %+v", props)
	}
}

func TestNames(t *testing.T) {
	if got := InterfaceName("player_death"); got != "EventPlayerDeath" {
		t.Errorf("InterfaceName = %s", got)
	}
	if got := PascalCase("3d_thing"); got != "E3dThing" {
		t.Errorf("PascalCase = %s", got)
	}
	if got := HashHex("player_death"); len(got) != 10 || got[:2] != "0x" {
		t.Errorf("HashHex = %s", got)
	}
}
