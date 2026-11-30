package dumps

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/swiftly-headquarters/minato/server"
)

type GameInput struct {
	Game string `query:"game" required:"true" minLength:"1" maxLength:"32" doc:"Game id, e.g. cs2" proto:"1"`
}

type DiffInput struct {
	Game string `query:"game" required:"true" minLength:"1" maxLength:"32" doc:"Game id, e.g. cs2" proto:"1"`
	From string `query:"from" required:"true" minLength:"1" maxLength:"64" doc:"Older commit SHA" proto:"2"`
	To   string `query:"to" required:"true" minLength:"1" maxLength:"64" doc:"Newer commit SHA" proto:"3"`
}

type VersionsOutput struct {
	Body struct {
		Versions []Version `json:"versions" proto:"1"`
	} `proto:"1"`
}

func MustGame(id string) (Game, error) {
	g, ok := GetGame(id)
	if !ok {
		return g, server.NewError(400, "unknown game")
	}
	return g, nil
}

func Unavailable() error { return server.NewError(503, "unavailable") }

func NotFound() error { return server.Error404("not_found") }

var changeOrder = map[string]int{"added": 0, "removed": 1, "changed": 2}

func ByChangeThenName(changeA, nameA, changeB, nameB string) int {
	return cmp.Or(changeOrder[changeA]-changeOrder[changeB], LocaleCompare(nameA, nameB))
}

const icuPunct = `_-,;:!?.'"()[]{}@*/\&#%` + "`" + `^+<=>|~$`

func collationKey(r rune) (int, rune) {
	switch {
	case unicode.IsLetter(r):
		return 2, unicode.ToLower(r)
	case unicode.IsDigit(r):
		return 1, r
	}
	if i := strings.IndexRune(icuPunct, r); i >= 0 {
		return 0, rune(i)
	}
	return 0, 100 + r
}

func LocaleCompare(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	for i := 0; i < len(ra) && i < len(rb); i++ {
		ga, ka := collationKey(ra[i])
		gb, kb := collationKey(rb[i])
		if c := cmp.Or(cmp.Compare(ga, gb), cmp.Compare(ka, kb)); c != 0 {
			return c
		}
	}
	if c := cmp.Compare(len(ra), len(rb)); c != 0 {
		return c
	}
	for i := range ra {
		if ra[i] != rb[i] {
			return -cmp.Compare(ra[i], rb[i])
		}
	}
	return 0
}

func Index[T any](items []T, key func(T) string) (keys []string, byKey map[string]T) {
	byKey = make(map[string]T, len(items))
	for _, it := range items {
		k := key(it)
		if _, ok := byKey[k]; !ok {
			keys = append(keys, k)
		}
		byKey[k] = it
	}
	return keys, byKey
}

func UnionKeys(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, k := range append(append([]string{}, a...), b...) {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

type Entry[T any] struct {
	Key    string
	Change string
	Before *T
	After  *T
}

func DiffList[T any](before, after []T, key func(T) string, equal func(a, b T) bool) []Entry[T] {
	bk, bm := Index(before, key)
	ak, am := Index(after, key)
	var out []Entry[T]
	for _, k := range bk {
		if _, ok := am[k]; !ok {
			v := bm[k]
			out = append(out, Entry[T]{k, "removed", &v, nil})
		}
	}
	for _, k := range ak {
		a := am[k]
		if b, ok := bm[k]; !ok {
			out = append(out, Entry[T]{k, "added", nil, &a})
		} else if !equal(b, a) {
			out = append(out, Entry[T]{k, "changed", &b, &a})
		}
	}
	return out
}

func ParseIntFlexible(s string) (int64, bool) {
	base, digits := 10, "0123456789"
	neg := false
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		neg, s = s[0] == '-', s[1:]
	}
	if len(s) > 1 && (s[:2] == "0x" || s[:2] == "0X") {
		base, digits, s = 16, "0123456789abcdefABCDEF", s[2:]
	}
	end := 0
	for end < len(s) && strings.IndexByte(digits, s[end]) >= 0 {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.ParseInt(s[:end], base, 64)
	if err != nil {
		return 0, false
	}
	if neg {
		n = -n
	}
	return n, true
}

func EncodeURIComponent(s string) string {
	const keep = "-_.!~*'()"
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(keep, c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
