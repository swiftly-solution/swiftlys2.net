package github

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/swiftly-headquarters/minato/server"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
)

const (
	Owner   = "swiftly-solution"
	Repo    = "swiftlys2"
	RepoURL = "https://github.com/" + Owner + "/" + Repo
	apiBase = "https://api.github.com/repos/" + Owner + "/" + Repo
	ttl     = 60 * time.Second
)

type cached struct {
	value      any
	at         time.Time
	refreshing bool
}

var (
	mu    sync.Mutex
	cache = map[string]*cached{}
)

func fetch[T any](ctx context.Context, path string) (T, error) {
	mu.Lock()
	hit := cache[path]
	if hit != nil {
		v, stale := hit.value.(T), time.Since(hit.at) >= ttl && !hit.refreshing
		if stale {
			hit.refreshing = true
		}
		mu.Unlock()
		if stale {
			go func() {
				bg, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				nv, err := dumps.FetchJSON[T](bg, apiBase+path)
				mu.Lock()
				defer mu.Unlock()
				hit.refreshing = false
				if err == nil {
					hit.value, hit.at = nv, time.Now()
				} else {
					hit.at = time.Now()
				}
			}()
		}
		return v, nil
	}
	mu.Unlock()
	v, err := dumps.FetchJSON[T](ctx, apiBase+path)
	if err != nil {
		return v, err
	}
	mu.Lock()
	cache[path] = &cached{value: v, at: time.Now()}
	mu.Unlock()
	return v, nil
}

type RepoStats struct {
	Stars      int32   `json:"stars" proto:"1"`
	Forks      int32   `json:"forks" proto:"2"`
	OpenIssues int32   `json:"openIssues" proto:"3"`
	PushedAt   *string `json:"pushedAt,omitempty" proto:"4"`
	URL        string  `json:"url" proto:"5"`
}

type LanguageShare struct {
	Name    string  `json:"name" proto:"1"`
	Percent float64 `json:"percent" proto:"2"`
}

type ReleaseAsset struct {
	Name string `json:"name" proto:"1"`
	URL  string `json:"url" proto:"2"`
}

type Release struct {
	Tag         string         `json:"tag" proto:"1"`
	PublishedAt *string        `json:"publishedAt,omitempty" proto:"2"`
	URL         string         `json:"url" proto:"3"`
	Prerelease  bool           `json:"prerelease" proto:"4"`
	Assets      []ReleaseAsset `json:"assets" proto:"5"`
}

type Contributor struct {
	Login         string `json:"login" proto:"1"`
	AvatarURL     string `json:"avatarUrl" proto:"2"`
	Contributions int32  `json:"contributions" proto:"3"`
	URL           string `json:"url" proto:"4"`
}

type Commit struct {
	SHA     string  `json:"sha" proto:"1"`
	URL     string  `json:"url" proto:"2"`
	Author  *string `json:"author,omitempty" proto:"3"`
	Message string  `json:"message" proto:"4"`
}

type Changes struct {
	Commits    []Commit `json:"commits" proto:"1"`
	Total      int32    `json:"total" proto:"2"`
	CompareURL string   `json:"compareUrl" proto:"3"`
}

type ghRelease struct {
	TagName     string  `json:"tag_name"`
	Name        string  `json:"name"`
	PublishedAt *string `json:"published_at"`
	HTMLURL     string  `json:"html_url"`
	Prerelease  bool    `json:"prerelease"`
	Draft       bool    `json:"draft"`
	Assets      []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func (r ghRelease) release() Release {
	out := Release{
		Tag:         cmp.Or(r.TagName, r.Name, "release"),
		PublishedAt: r.PublishedAt,
		URL:         cmp.Or(r.HTMLURL, RepoURL),
		Prerelease:  r.Prerelease,
		Assets:      []ReleaseAsset{},
	}
	for _, a := range r.Assets {
		out.Assets = append(out.Assets, ReleaseAsset{a.Name, a.URL})
	}
	return out
}

type LimitInput struct {
	Limit int32 `query:"limit" minimum:"0" maximum:"100" doc:"How many; 0 or left out uses the default" proto:"1"`
}

func Stats(ctx context.Context) RepoStats {
	d, err := fetch[struct {
		Stars    int32   `json:"stargazers_count"`
		Forks    int32   `json:"forks_count"`
		Issues   int32   `json:"open_issues_count"`
		PushedAt *string `json:"pushed_at"`
		HTMLURL  string  `json:"html_url"`
	}](ctx, "")
	if err != nil {
		return RepoStats{URL: RepoURL}
	}
	return RepoStats{d.Stars, d.Forks, d.Issues, d.PushedAt, cmp.Or(d.HTMLURL, RepoURL)}
}

func AllReleases(ctx context.Context) []Release {
	out := []Release{}
	for page := 1; page <= 5; page++ {
		data, err := fetch[[]ghRelease](ctx, fmt.Sprintf("/releases?per_page=100&page=%d", page))
		if err != nil {
			break
		}
		for _, r := range data {
			if !r.Draft {
				out = append(out, r.release())
			}
		}
		if len(data) < 100 {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return deref(out[i].PublishedAt) > deref(out[j].PublishedAt)
	})
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func Register(api *server.API) {
	tag := func(o *server.Operation) { o.Tags = []string{"github"} }

	type StatsOutput struct {
		Body RepoStats `proto:"1"`
	}
	server.Get(api, "/api/github/stats", func(ctx context.Context, _ *struct{}) (*StatsOutput, error) {
		return &StatsOutput{Stats(ctx)}, nil
	}, tag)

	type LanguagesOutput struct {
		Body struct {
			Languages []LanguageShare `json:"languages" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/github/languages", func(ctx context.Context, _ *struct{}) (*LanguagesOutput, error) {
		out := &LanguagesOutput{}
		out.Body.Languages = []LanguageShare{}
		data, err := fetch[map[string]float64](ctx, "/languages")
		if err != nil {
			return out, nil
		}
		var total float64
		for _, b := range data {
			total += b
		}
		if total == 0 {
			return out, nil
		}
		for name, b := range data {
			out.Body.Languages = append(out.Body.Languages, LanguageShare{name, b / total * 100})
		}
		sort.Slice(out.Body.Languages, func(i, j int) bool { return out.Body.Languages[i].Percent > out.Body.Languages[j].Percent })
		return out, nil
	}, tag)

	type ReleasesOutput struct {
		Body struct {
			Releases []Release `json:"releases" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/github/releases", func(ctx context.Context, in *LimitInput) (*ReleasesOutput, error) {
		out := &ReleasesOutput{}
		out.Body.Releases = []Release{}
		data, err := fetch[[]ghRelease](ctx, fmt.Sprintf("/releases?per_page=%d", cmp.Or(in.Limit, 6)))
		if err == nil {
			for _, r := range data {
				out.Body.Releases = append(out.Body.Releases, r.release())
			}
		}
		return out, nil
	}, tag)

	server.Get(api, "/api/github/releases/all", func(ctx context.Context, _ *struct{}) (*ReleasesOutput, error) {
		out := &ReleasesOutput{}
		out.Body.Releases = AllReleases(ctx)
		return out, nil
	}, tag, func(o *server.Operation) { o.OperationID = "list-all-releases" })

	type LatestStableOutput struct {
		Body struct {
			Release *Release `json:"release,omitempty" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/github/latest-stable", func(ctx context.Context, _ *struct{}) (*LatestStableOutput, error) {
		out := &LatestStableOutput{}
		if r, err := fetch[ghRelease](ctx, "/releases/latest"); err == nil {
			rel := r.release()
			rel.Prerelease = false
			out.Body.Release = &rel
		}
		return out, nil
	}, tag)

	type ContributorsOutput struct {
		Body struct {
			Contributors []Contributor `json:"contributors" proto:"1"`
		} `proto:"1"`
	}
	server.Get(api, "/api/github/contributors", func(ctx context.Context, in *LimitInput) (*ContributorsOutput, error) {
		out := &ContributorsOutput{}
		out.Body.Contributors = []Contributor{}
		data, err := fetch[[]struct {
			Login         string `json:"login"`
			AvatarURL     string `json:"avatar_url"`
			Contributions int32  `json:"contributions"`
			HTMLURL       string `json:"html_url"`
		}](ctx, fmt.Sprintf("/contributors?per_page=%d", cmp.Or(in.Limit, 8)))
		if err == nil {
			for _, c := range data {
				out.Body.Contributors = append(out.Body.Contributors, Contributor{c.Login, c.AvatarURL, c.Contributions, c.HTMLURL})
			}
		}
		return out, nil
	}, tag)

	type CompareInput struct {
		Base string `query:"base" required:"true" minLength:"1" maxLength:"128" proto:"1"`
		Head string `query:"head" required:"true" minLength:"1" maxLength:"128" proto:"2"`
	}
	type CompareOutput struct {
		Body Changes `proto:"1"`
	}
	server.Get(api, "/api/github/compare", func(ctx context.Context, in *CompareInput) (*CompareOutput, error) {
		data, err := fetch[struct {
			Commits []struct {
				SHA     string `json:"sha"`
				HTMLURL string `json:"html_url"`
				Author  *struct {
					Login string `json:"login"`
				} `json:"author"`
				Commit struct {
					Message string `json:"message"`
				} `json:"commit"`
			} `json:"commits"`
			Total   int32  `json:"total_commits"`
			HTMLURL string `json:"html_url"`
		}](ctx, "/compare/"+url.PathEscape(in.Base)+"..."+url.PathEscape(in.Head))
		if err != nil {
			return nil, server.NewError(503, "changes are unavailable")
		}
		ch := Changes{Total: data.Total, CompareURL: cmp.Or(data.HTMLURL, RepoURL+"/compare/"+in.Base+"..."+in.Head), Commits: []Commit{}}
		for i := len(data.Commits) - 1; i >= 0; i-- {
			c := data.Commits[i]
			var author *string
			if c.Author != nil {
				author = &c.Author.Login
			}
			msg, _, _ := strings.Cut(c.Commit.Message, "\n")
			ch.Commits = append(ch.Commits, Commit{c.SHA, c.HTMLURL, author, msg})
		}
		return &CompareOutput{ch}, nil
	}, tag)
}

type DownloadLink struct {
	Tag string `json:"tag" proto:"1"`
	URL string `json:"url" proto:"2"`
}

func FindDownload(ctx context.Context, version, os string) *DownloadLink {
	data, err := fetch[[]ghRelease](ctx, "/releases?per_page=100")
	if err != nil {
		return nil
	}
	wantPre := strings.HasSuffix(version, "-beta")
	wantRuntimes := strings.HasPrefix(version, "latest-runtimes")
	for _, r := range data {
		if r.Draft || r.Prerelease != wantPre {
			continue
		}
		rel := r.release()
		for _, a := range rel.Assets {
			if strings.HasPrefix(a.Name, "swiftlys2-"+os+"-") && !strings.Contains(a.Name, "-pdb") &&
				strings.Contains(a.Name, "-with-runtimes") == wantRuntimes {
				return &DownloadLink{rel.Tag, a.URL}
			}
		}
		return nil
	}
	return nil
}

func Warm(ctx context.Context) {
	Stats(ctx)
	AllReleases(ctx)
	FindDownload(ctx, "latest-stable", "windows")
	fetch[[]ghRelease](ctx, "/releases?per_page=20")
	fetch[ghRelease](ctx, "/releases/latest")
	fetch[map[string]float64](ctx, "/languages")
}
