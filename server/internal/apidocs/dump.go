package apidocs

import (
	"context"
	"fmt"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

const (
	docsOwner = "swiftly-solution"
	docsRepo  = "swiftlys2.net-docs"
	apiPath   = "api"
)

var Branches = []string{"stable", "beta"}

type TypeRefToken struct {
	Text string `json:"text" proto:"1"`
	URL  string `json:"url,omitempty" proto:"2"`
	UID  string `json:"uid,omitempty" proto:"3"`
}

func (t *TypeRefToken) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		t.Text = n.Value
		return nil
	}
	type plain TypeRefToken
	return n.Decode((*plain)(t))
}

type ApiParameter struct {
	Name        string         `json:"name" yaml:"name" proto:"1"`
	Type        []TypeRefToken `json:"type,omitempty" yaml:"type" proto:"2"`
	Description string         `json:"description,omitempty" yaml:"description" proto:"3"`
	Optional    bool           `json:"optional,omitempty" yaml:"optional" proto:"4"`
}

type ApiException struct {
	Type        []TypeRefToken `json:"type,omitempty" yaml:"type" proto:"1"`
	Description string         `json:"description,omitempty" yaml:"description" proto:"2"`
}

type ApiTypeParameter struct {
	Name        string `json:"name" yaml:"name" proto:"1"`
	Description string `json:"description,omitempty" yaml:"description" proto:"2"`
}

type ApiReturns struct {
	Type        []TypeRefToken `json:"type,omitempty" yaml:"type" proto:"1"`
	Description string         `json:"description,omitempty" yaml:"description" proto:"2"`
}

type ApiMember struct {
	Name           string             `json:"name" yaml:"name" proto:"1"`
	UID            string             `json:"uid" yaml:"uid" proto:"2"`
	SourceURL      string             `json:"sourceUrl,omitempty" yaml:"sourceUrl" proto:"3"`
	Summary        string             `json:"summary,omitempty" yaml:"summary" proto:"4"`
	Description    string             `json:"description,omitempty" yaml:"description" proto:"5"`
	Declaration    string             `json:"declaration" yaml:"declaration" proto:"6"`
	Default        *float64           `json:"default,omitempty" yaml:"default" proto:"7"`
	Parameters     []ApiParameter     `json:"parameters,omitempty" yaml:"parameters" proto:"8"`
	Returns        *ApiReturns        `json:"returns,omitempty" yaml:"returns" proto:"9"`
	ValueType      []TypeRefToken     `json:"valueType,omitempty" yaml:"valueType" proto:"10"`
	Remarks        string             `json:"remarks,omitempty" yaml:"remarks" proto:"11"`
	Exceptions     []ApiException     `json:"exceptions,omitempty" yaml:"exceptions" proto:"12"`
	TypeParameters []ApiTypeParameter `json:"typeParameters,omitempty" yaml:"typeParameters" proto:"13"`
}

type ApiType struct {
	Name           string             `json:"name" yaml:"name" proto:"1"`
	Type           string             `json:"type" yaml:"type" proto:"2"`
	UID            string             `json:"uid" yaml:"uid" proto:"3"`
	Parent         string             `json:"parent,omitempty" yaml:"parent" proto:"4"`
	SourceURL      string             `json:"sourceUrl,omitempty" yaml:"sourceUrl" proto:"5"`
	Summary        string             `json:"summary,omitempty" yaml:"summary" proto:"6"`
	Declaration    string             `json:"declaration" yaml:"declaration" proto:"7"`
	Remarks        string             `json:"remarks,omitempty" yaml:"remarks" proto:"8"`
	TypeParameters []ApiTypeParameter `json:"typeParameters,omitempty" yaml:"typeParameters" proto:"9"`
	Inherits       []TypeRefToken     `json:"inherits,omitempty" yaml:"inherits" proto:"10"`
	Implements     []TypeRefToken     `json:"implements,omitempty" yaml:"implements" proto:"11"`
	Operators      []ApiMember        `json:"operators,omitempty" yaml:"operators" proto:"12"`
	Constructors   []ApiMember        `json:"constructors,omitempty" yaml:"constructors" proto:"13"`
	Methods        []ApiMember        `json:"methods,omitempty" yaml:"methods" proto:"14"`
	Properties     []ApiMember        `json:"properties,omitempty" yaml:"properties" proto:"15"`
	Fields         []ApiMember        `json:"fields,omitempty" yaml:"fields" proto:"16"`
}

func (t *ApiType) MemberLists() [][]ApiMember {
	return [][]ApiMember{t.Operators, t.Constructors, t.Methods, t.Properties, t.Fields}
}

type ApiCategory struct {
	Category  string    `yaml:"category"`
	Namespace string    `yaml:"namespace"`
	Types     []ApiType `yaml:"types"`
}

type TypeLink struct {
	CategorySlug string `json:"categorySlug" proto:"1"`
	TypeSlug     string `json:"typeSlug" proto:"2"`
}

type indexed struct {
	TypeLink
	Category *ApiCategory
	Type     *ApiType
}

type Dump struct {
	Branch     string        `yaml:"branch"`
	Categories []ApiCategory `yaml:"categories"`

	once   sync.Once
	byUID  map[string]indexed
	byName map[string]indexed
	flat   []FlatEntry
}

func (d *Dump) index() {
	d.once.Do(func() {
		d.byUID, d.byName = map[string]indexed{}, map[string]indexed{}
		for ci := range d.Categories {
			c := &d.Categories[ci]
			cs := Slugify(c.Category)
			for ti := range c.Types {
				t := &c.Types[ti]
				e := indexed{TypeLink{cs, Slugify(t.Name)}, c, t}
				d.byUID[t.UID] = e
				if _, ok := d.byName[t.Name]; !ok {
					d.byName[t.Name] = e
				}
				d.flat = append(d.flat, FlatEntry{cs, e.TypeSlug, t.Name})
			}
		}
	})
}

func (d *Dump) ByName(name string) (TypeLink, *ApiType, bool) {
	d.index()
	e, ok := d.byName[name]
	return e.TypeLink, e.Type, ok
}

func (d *Dump) Find(categorySlug, typeSlug string) (*ApiCategory, *ApiType) {
	for ci := range d.Categories {
		c := &d.Categories[ci]
		if Slugify(c.Category) != categorySlug {
			continue
		}
		for ti := range c.Types {
			if Slugify(c.Types[ti].Name) == typeSlug {
				return c, &c.Types[ti]
			}
		}
	}
	return nil, nil
}

var parseMu sync.Mutex

func parse(src []byte, d *Dump) error {
	parseMu.Lock()
	defer parseMu.Unlock()
	err := yaml.Unmarshal(src, d)
	debug.FreeOSMemory()
	return err
}

func GetDump(ctx context.Context, branch string) (*Dump, error) {
	path := apiPath + "/" + branch + ".yaml"
	target := dumps.CommitTarget{Owner: docsOwner, Repo: docsRepo, Ref: dumps.LatestRef, Path: path}
	return dumps.Cached(ctx, "api-docs:"+branch, target, func(ctx context.Context) (*Dump, error) {
		src, err := dumps.Fetch(ctx, fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", docsOwner, docsRepo, dumps.LatestRef, path))
		if err != nil {
			return nil, err
		}
		d := &Dump{}
		if err := parse(src, d); err != nil {
			return nil, fmt.Errorf("api dump %s: %w", branch, err)
		}
		for ci := range d.Categories {
			for ti := range d.Categories[ci].Types {
				t := &d.Categories[ci].Types[ti]
				for fi := range t.Fields {
					f := &t.Fields[fi]
					if f.UID == "" {
						f.UID = t.UID + "." + f.Name
					}
					if f.Declaration == "" {
						f.Declaration = f.Name
						if f.Default != nil {
							f.Declaration += " = " + strconv.FormatFloat(*f.Default, 'f', -1, 64)
						}
					}
				}
			}
		}
		return d, nil
	})
}

var (
	genericMarker = regexp.MustCompile("`(\\d+)")
	nonSlug       = regexp.MustCompile(`[^a-z0-9]+`)
)

func Slugify(name string) string {
	s := genericMarker.ReplaceAllString(name, "-$1")
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

var (
	tagRe   = regexp.MustCompile(`<[^>]+>`)
	spaceRe = regexp.MustCompile(`\s+`)
	unesc   = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'")
)

func StripMarkup(text string) string {
	s := unesc.Replace(tagRe.ReplaceAllString(text, " "))
	s = strings.ReplaceAll(s, "&amp;", "&")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

func Href(branch string, l TypeLink) string {
	return "/api-docs/" + branch + "/" + l.CategorySlug + "/" + l.TypeSlug
}

func IsBranch(b string) bool { return b == "stable" || b == "beta" }
