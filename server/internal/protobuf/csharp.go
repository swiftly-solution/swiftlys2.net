package protobuf

import (
	"strings"
)

var netMessageEnums = map[string]struct {
	prefix          string
	messagePrefixes []string
}{
	"EBaseUserMessages":      {"UM_", []string{"CUserMessage", "CUserMsg_"}},
	"ETEProtobufIds":         {"TE_", []string{"CMsgTE"}},
	"ECsgoGameEvents":        {"GE_", []string{"CMsgTE"}},
	"ECstrike15UserMessages": {"CS_UM_", []string{"CCSUsrMsg_"}},
	"EBaseGameEvents":        {"GE_", []string{"CMsg"}},
	"CLC_Messages":           {"clc_", []string{"CCLCMsg_"}},
	"SVC_Messages":           {"svc_", []string{"CSVCMsg_"}},
	"NET_Messages":           {"net_", []string{"CNETMsg_"}},
}

var baseTypes = map[string]string{
	"bool": "bool", "int32": "int", "sint32": "int", "fixed32": "uint", "int64": "long", "fixed64": "ulong",
	"sint64": "long", "uint32": "uint", "uint64": "ulong", "float": "float", "double": "double",
	"string": "string", "bytes": "byte[]",
}

var managedNestedTypes = map[string]string{
	"CMsgVector": "Vector", "CMsgQAngle": "QAngle", "CMsgVector2D": "Vector2D", "CMsgRGBA": "Color",
}

var scalarTypes = map[string]bool{
	"double": true, "float": true, "int32": true, "int64": true, "uint32": true, "uint64": true,
	"sint32": true, "sint64": true, "fixed32": true, "fixed64": true, "sfixed32": true, "sfixed64": true,
	"bool": true, "string": true, "bytes": true,
}

func CSharpName(name string) string {
	return strings.ReplaceAll(strings.TrimLeft(name, "."), ".", "_")
}

func CSharpFieldName(name string) string {
	var b strings.Builder
	for _, p := range strings.Split(name, "_") {
		if p != "" {
			b.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}
	return b.String()
}

func NetMessageIDs(f *File) map[string]int32 {
	ids := map[string]int32{}
	for _, en := range f.Enums {
		if strings.Contains(en.Name, ".") {
			continue
		}
		info, ok := netMessageEnums[en.Name]
		if !ok {
			continue
		}
		for _, v := range en.Values {
			name := strings.TrimPrefix(v.Name, info.prefix)
			if (en.Name == "ETEProtobufIds" || en.Name == "ECsgoGameEvents") && strings.HasSuffix(name, "Id") {
				name = name[:len(name)-2]
			}
			for _, m := range f.Messages {
				if strings.Contains(m.Name, ".") {
					continue
				}
				for _, mp := range info.messagePrefixes {
					if strings.Contains(m.Name, mp) && strings.Contains(m.Name, name) {
						ids[m.Name] = v.Value
						break
					}
				}
			}
		}
	}
	return ids
}

type CSharpType struct {
	Kind    string        `json:"kind" enum:"plain,repeated" proto:"1"`
	Text    string        `json:"text" proto:"2"`
	Wrapper string        `json:"wrapper" proto:"3"`
	Inner   string        `json:"inner" proto:"4"`
	Link    *ProtobufLink `json:"link,omitempty" proto:"5"`
}

func plain(text string, link *ProtobufLink) CSharpType {
	return CSharpType{Kind: "plain", Text: text, Link: link}
}

func repeated(wrapper, inner string, link *ProtobufLink) CSharpType {
	return CSharpType{Kind: "repeated", Wrapper: wrapper, Inner: inner, Link: link}
}

func (d *Dump) csharpType(f ProtoField) CSharpType {
	isRepeated := f.Label == "repeated"
	link := d.Resolve(f.Type)
	flat := CSharpName(f.Type)
	if link != nil {
		flat = CSharpName(link.Name)
	}
	if link != nil && link.Kind == "enum" {
		return plain(flat, link)
	}
	if cs, ok := baseTypes[f.Type]; ok && scalarTypes[f.Type] {
		if isRepeated {
			return repeated("IProtobufRepeatedFieldValueType", cs, nil)
		}
		return plain(cs, nil)
	}
	if managed, ok := managedNestedTypes[flat]; ok {
		if isRepeated {
			return repeated("IProtobufRepeatedFieldValueType", managed, nil)
		}
		return plain(managed, nil)
	}
	if isRepeated {
		return repeated("IProtobufRepeatedFieldSubMessageType", flat, link)
	}
	return plain(flat, link)
}
