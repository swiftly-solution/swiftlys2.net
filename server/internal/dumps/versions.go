package dumps

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
)

type Version struct {
	SHA           string  `json:"sha" proto:"1"`
	BuildID       *string `json:"buildId,omitempty" proto:"2"`
	PatchVersion  *string `json:"patchVersion,omitempty" proto:"3"`
	FilesModified *int32  `json:"filesModified,omitempty" proto:"4"`
	BuildDate     *string `json:"buildDate,omitempty" proto:"5"`
	CommitDate    string  `json:"commitDate" proto:"6"`
	Message       string  `json:"message" proto:"7"`
}

var versionPattern = regexp.MustCompile(`^(\d+) - ([\d.]+) \| (\d+) modified \| (.+)$`)

const maxVersionPages = 10

type ghCommit struct {
	SHA    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Date string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

func Versions(ctx context.Context, g Game, path, since string) ([]Version, error) {
	return Cached(ctx, "versions:"+g.ID+":"+path, g.Commit(LatestRef, path), func(ctx context.Context) ([]Version, error) {
		var out []Version
		for page := 1; page <= maxVersionPages; page++ {
			commits, err := FetchJSON[[]ghCommit](ctx, fmt.Sprintf(
				"https://api.github.com/repos/%s/%s/commits?path=%s&per_page=100&page=%d",
				g.RepoOwner, g.RepoName, url.QueryEscape(path), page))
			if err != nil {
				return nil, fmt.Errorf("version history: %w", err)
			}
			for _, c := range commits {
				out = append(out, parseVersion(c))
				if since != "" && c.SHA == since {
					return out, nil
				}
			}
			if len(commits) < 100 {
				break
			}
		}
		return out, nil
	})
}

func parseVersion(c ghCommit) Version {
	v := Version{SHA: c.SHA, CommitDate: c.Commit.Author.Date, Message: c.Commit.Message}
	if m := versionPattern.FindStringSubmatch(c.Commit.Message); m != nil {
		n, _ := strconv.Atoi(m[3])
		files := int32(n)
		v.BuildID, v.PatchVersion, v.FilesModified, v.BuildDate = &m[1], &m[2], &files, &m[4]
	}
	return v
}

func VersionsHandler(path, since func(Game) string) func(context.Context, *GameInput) (*VersionsOutput, error) {
	return func(ctx context.Context, in *GameInput) (*VersionsOutput, error) {
		g, err := MustGame(in.Game)
		if err != nil {
			return nil, err
		}
		vs, err := Versions(ctx, g, path(g), since(g))
		if err != nil {
			return nil, Unavailable()
		}
		out := &VersionsOutput{}
		out.Body.Versions = vs
		if vs == nil {
			out.Body.Versions = []Version{}
		}
		return out, nil
	}
}

func NoSince(Game) string { return "" }
