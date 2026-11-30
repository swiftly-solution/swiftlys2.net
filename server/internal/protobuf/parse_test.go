package protobuf

import "testing"

func TestParseFile(t *testing.T) {
	src := `import "networkbasetypes.proto";
/* block */
enum NET_Messages { net_NOP = 0; net_Tick = 4; }
message CNETMsg_Tick {
	optional uint32 tick = 1 [default = 7]; // trailing
	repeated CMsgVector points = 2;
	message Inner { required string name = 1; }
	oneof which { int32 a = 3; }
}`
	p := ParseFile(src)
	if len(p.Imports) != 1 || p.Imports[0] != "networkbasetypes.proto" {
		t.Errorf("imports = %v", p.Imports)
	}
	if len(p.Enums) != 1 || len(p.Enums[0].Values) != 2 || p.Enums[0].Values[1] != (ProtoEnumValue{"net_Tick", 4}) {
		t.Fatalf("enums = %+v", p.Enums)
	}
	if len(p.Messages) != 2 || p.Messages[1].Name != "CNETMsg_Tick.Inner" {
		t.Fatalf("messages = %+v", p.Messages)
	}
	m := p.Messages[0]
	if len(m.Fields) != 3 || *m.Fields[0].DefaultValue != "7" || m.Fields[2].Label != "optional" {
		t.Fatalf("fields = %+v", m.Fields)
	}

	f := &File{FileName: "netmessages.proto", ParsedFile: p}
	if id := NetMessageIDs(f)["CNETMsg_Tick"]; id != 4 {
		t.Errorf("message id = %d", id)
	}
	d := &Dump{Files: []*File{f}}
	if ct := d.csharpType(m.Fields[1]); ct.Kind != "repeated" || ct.Inner != "Vector" {
		t.Errorf("csharp type = %+v", ct)
	}
	if CSharpFieldName("player_slot") != "PlayerSlot" || CSharpName(".A.B") != "A_B" {
		t.Error("names")
	}
}
