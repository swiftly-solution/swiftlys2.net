package schema

import (
	"strconv"
	"strings"
	"unicode"
)

var unmanagedTypes = [][2]string{
	{"int8", "byte"}, {"int16", "short"}, {"int32", "int"}, {"int64", "long"},
	{"uint8", "byte"}, {"uint16", "ushort"}, {"uint32", "uint"}, {"uint64", "ulong"},
	{"float32", "float"}, {"float64", "double"}, {"double", "double"}, {"bool", "bool"}, {"char", "char"},
	{"VectorWS", "Vector"}, {"VectorAligned", "Vector"}, {"Vector", "Vector"}, {"QAngle", "QAngle"},
	{"CUtlVector", "CUtlVector"}, {"CUtlLeanVector", "CUtlLeanVector"}, {"Quaternion", "Quaternion"},
	{"Vector2D", "Vector2D"}, {"Vector4D", "Vector4D"}, {"CStrongHandle", "CStrongHandle"},
	{"CUtlSymbolLarge", "CUtlSymbolLarge"}, {"CUtlString", "CUtlString"},
	{"CGameSoundEventName", "CGameSoundEventName"}, {"Color", "Color"}, {"CHandle", "CHandle"},
	{"CBufferString", "CBufferString"}, {"CGlobalSymbolCaseSensitive", "CGlobalSymbol"},
	{"CGlobalSymbol", "CGlobalSymbol"}, {"CTransformWS", "CTransform"}, {"CTransform", "CTransform"},
	{"CNetworkedQuantizedFloat", "CNetworkedQuantizedFloat"}, {"CUtlBinaryBlock", "CUtlBinaryBlock"},
	{"fltx4", "fltx4"}, {"FourVectors", "FourVectors"}, {"CEntityIndex", "uint"},
	{"CSplitScreenSlot", "uint"}, {"CPlayerSlot", "uint"}, {"WorldGroupId_t", "uint"},
	{"matrix3x4_t", "matrix3x4_t"}, {"matrix3x4a_t", "matrix3x4_t"}, {"RadianEuler", "RadianEuler"},
	{"CNetworkUtlVectorBase", "CUtlVector"}, {"CEntityHandle", "CHandle<CEntityInstance>"},
	{"CTakeDamageInfo", "CTakeDamageInfo"}, {"CTakeDamageResult", "CTakeDamageResult"},
	{"ChangeAccessorFieldPathIndex_t", "ChangeAccessorFieldPathIndex_t"},
	{"CNetworkVarChainer", "CNetworkVarChainer"}, {"HSCRIPT", "HSCRIPTHandler"},
	{"QuaternionStorage", "QuaternionStorage"}, {"Range_t", "Range_t"}, {"RnSphere_t", "RnSphere_t"},
	{"CEntityIOOutput", "CEntityIOOutput"},
	{"CVariantBase<CVariantDefaultAllocator>", "CVariant<CVariantDefaultAllocator>"},
	{"CAnimGraph2ParamOptionalRef<float32>", "CAnimGraph2ParamOptionalRefFloat"},
	{"CAnimGraph2ParamOptionalRef<bool>", "CAnimGraph2ParamOptionalRefBool"},
	{"CAnimGraph2ParamOptionalRef<CGlobalSymbol>", "CAnimGraph2ParamOptionalRefCGlobalSymbol"},
	{"CTypedBitVec<64>", "CBitVec64"},
}

var blacklistedTypes = []string{
	"CUtlStringTokenWithStorage", "FourVectors2D", "FeSimdTri_t", "CStrongHandleVoid",
	"CUtlVectorFixedGrowable", "CUtlLeanVectorFixedGrowable", "CWeakHandle", "DegreeEuler",
	"CUtlSymbol", "CUtlOrderedMap", "CUtlStringMap", "CUtlMap", "CSmartPtr", "CUtlHashtable",
	"CPulseValueFullType", "PulseSymbol_t", "CColorGradient", "CPiecewiseCurve", "Range_t",
	"CAnimGraphParamRef", "bitfield", "KeyValues3", "KeyValues", "CResourceName",
	"CParticleNamedValueRef", "CKV3MemberNameSet", "CAnimGraphTagRef", "CResourceNameTyped",
	"CResourceArray", "CAnimGraphParamOptionalRef", "CAnimVariant", "RotationVector",
	"CAnimScriptParam", "CKV3MemberNameWithStorage", "CModelAnimNameWithDeltas", "CAnimValue",
	"CEntityOutputTemplate", "SphereBase_t", "CAttachmentNameSymbolWithStorage", "std::pair",
	"CCompressor", "CUtlVectorSIMDPaddedVector", "ParticleParamID_t",
	"CAnimGraph2ParamAutoResetOptionalRef", "ENTITYFUNCPTR", "BASEPTR", "USEPTR",
	"CSoundEventName", "CEntityNameString", "CRelativeArray", "void", "CRotation",
	"CMotionTransform", "CAnimNetVar", "CEntityKeyValues",
}

var reservedNames = map[string]bool{"SchemaClass": true, "SchemaField": true, "SchemaFixedArray": true, "SchemaFixedString": true}

func InterfaceName(className string) string {
	if reservedNames[className] {
		return "I" + className
	}
	return strings.ReplaceAll(className, ":", "_")
}

var fieldTypePrefixes = []string{
	"psz", "fl", "a", "n", "i", "isz", "vec", "us", "u", "ub", "un", "sz", "b", "f",
	"clr", "h", "ang", "af", "ch", "q", "p", "v", "arr", "bv", "e", "s",
}

func FieldName(name string) string {
	name = strings.TrimPrefix(name, "m_")
	for _, p := range fieldTypePrefixes {
		if strings.HasPrefix(strings.ToLower(name), strings.ToLower(p)) {
			rest := strings.TrimPrefix(name, p)
			if rest != "" && rest[0] >= 'A' && rest[0] <= 'Z' {
				return rest
			}
		}
	}
	if name == "" {
		return name
	}
	r := []rune(name)
	return string(unicode.ToUpper(r[0])) + string(r[1:])
}

type conv struct {
	name      string
	valueType bool
}

func convertHandleType(t string) conv {
	variable, n := "CHandle", len("CHandle")
	switch {
	case strings.HasPrefix(t, "CWeakHandle"):
		variable, n = "CWeakHandle", len("CWeakHandle")
	case strings.HasPrefix(t, "CStrongHandleCopyable"):
		variable, n = "CStrongHandle", len("CStrongHandleCopyable")
	case strings.HasPrefix(t, "CStrongHandle"):
		variable, n = "CStrongHandle", len("CStrongHandle")
	}
	return conv{variable + "<" + InterfaceName(jsSlice(t, n+1, -1)) + ">", true}
}

func jsSlice(s string, start, end int) string {
	if start > len(s) {
		return ""
	}
	s = s[start:]
	if len(s)+end < 0 {
		return ""
	}
	return s[:len(s)+end]
}

func convertUtlVectorType(t string, classes, enums map[string]bool) conv {
	variable, n := "CUtlVector", len("CUtlVector")
	switch {
	case strings.HasPrefix(t, "CUtlVectorFixedGrowable"):
		variable, n = "CUtlVectorFixedGrowable", len("CUtlVectorFixedGrowable")
	case strings.HasPrefix(t, "CUtlLeanVector"):
		variable, n = "CUtlLeanVector", len("CUtlLeanVector")
	case strings.HasPrefix(t, "CUtlVectorEmbeddedNetworkVar"):
		n = len("CUtlVectorEmbeddedNetworkVar")
	case strings.HasPrefix(t, "CNetworkUtlVectorBase"):
		n = len("CNetworkUtlVectorBase")
	}
	if n+1 > len(t) {
		return conv{"SchemaUntypedField", true}
	}
	g := jsSlice(t, n+1, -1)
	if i := strings.Index(g, ","); i >= 0 {
		g = strings.TrimSpace(g[:i])
	}
	isPtr := strings.HasSuffix(g, "*")
	if isPtr {
		g = strings.TrimSpace(g[:len(g)-1])
	}
	inner := convertFieldType(g, "ref", classes, enums).name

	if variable == "CUtlLeanVector" {
		switch {
		case isPtr && inner == "char":
			return conv{variable + "<CString, int>", true}
		case isPtr:
			return conv{variable + "<PointerTo<" + inner + ">, int>", true}
		}
		return conv{variable + "<" + inner + ", int>", true}
	}
	if isPtr && inner == "char" {
		return conv{variable + "<CString>", true}
	}
	if isPtr {
		return conv{variable + "<PointerTo<" + inner + ">>", true}
	}
	for _, b := range blacklistedTypes {
		if strings.Contains(inner, b) {
			return conv{variable + "<SchemaUntypedField>", true}
		}
	}
	return conv{variable + "<" + inner + ">", true}
}

func convertFieldType(raw, kind string, classes, enums map[string]bool) conv {
	t := strings.TrimSpace(strings.ReplaceAll(raw, " ", ""))
	t = strings.ReplaceAll(t, ":", "_")
	const prefix = "I"

	for _, b := range blacklistedTypes {
		if strings.HasPrefix(t, b) && t != "CUtlSymbolLarge" {
			return conv{"SchemaUntypedField", false}
		}
	}
	if kind == "ptr" && t == "char" {
		return conv{"CString", true}
	}
	for _, m := range unmanagedTypes {
		key, value := m[0], m[1]
		if !strings.HasPrefix(t, key) {
			continue
		}
		if strings.HasPrefix(t, "CWeakHandle") || strings.HasPrefix(t, "CStrongHandle") || strings.HasPrefix(t, "CHandle") {
			h := convertHandleType(t)
			if kind == "fixed_array" {
				return conv{prefix + "SchemaFixedArray<" + h.name + ">", false}
			}
			return h
		}
		if strings.HasPrefix(t, "CUtlVector") || strings.HasPrefix(t, "CNetworkUtlVector") || strings.HasPrefix(t, "CUtlLeanVector") {
			v := convertUtlVectorType(t, classes, enums)
			if kind == "fixed_array" {
				return conv{prefix + "SchemaFixedArray<" + v.name + ">", false}
			}
			return v
		}
		if kind == "fixed_array" {
			if t == "char" {
				return conv{prefix + "SchemaFixedString", false}
			}
			if !strings.Contains(t, "[") {
				return conv{prefix + "SchemaFixedArray<" + strings.ReplaceAll(t, key, value) + ">", false}
			}
			return conv{"SchemaUntypedField", false}
		}
		return conv{strings.ReplaceAll(t, key, value), true}
	}
	if enums[t] {
		if kind == "fixed_array" {
			return conv{prefix + "SchemaFixedArray<" + t + ">", false}
		}
		return conv{t, true}
	}
	if classes[t] {
		if kind == "fixed_array" {
			return conv{prefix + "SchemaClassFixedArray<" + t + ">", false}
		}
		return conv{InterfaceName(t), false}
	}
	return conv{"SchemaUntypedField", false}
}

type FieldDisplay struct {
	Name string
	Type string
}

func ClassFieldDisplays(c *Class, classes, enums map[string]bool) []FieldDisplay {
	existing := map[string]bool{}
	dup := 0
	out := make([]FieldDisplay, len(c.Fields))
	for i, f := range c.Fields {
		processed := f.Type
		if f.Templated != nil {
			processed = *f.Templated
		}
		name := FieldName(f.Name)
		if existing[name] {
			dup++
			name += strconv.Itoa(dup)
		} else {
			existing[name] = true
		}
		isFixedChar := f.Kind == "fixed_array" && processed == "char"
		isCharPtr := f.Kind == "ptr" && processed == "char"
		isSymbol := processed == "CUtlSymbolLarge"
		isUtlString := processed == "CUtlString"

		t := convertFieldType(processed, f.Kind, classes, enums).name
		switch {
		case isFixedChar || isCharPtr || isSymbol || isUtlString:
			t = "string"
			if f.Kind == "fixed_array" && (isSymbol || isUtlString) {
				t = "ISchemaUtlStringFixedArray"
				if isSymbol {
					t = "ISchemaStringFixedArray"
				}
			}
		case t == "SchemaUntypedField":
			t = "SchemaUntypedField /* " + processed + " */"
		}
		out[i] = FieldDisplay{name, t}
	}
	return out
}
