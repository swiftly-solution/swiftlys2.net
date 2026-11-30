package dumps

import "fmt"

type GameEventsPath struct {
	File string
	Path string
}

type Game struct {
	ID                   string
	Name                 string
	Icon                 string
	RepoOwner            string
	RepoName             string
	DumpPath             string
	ConvarsPath          string
	ConvarsVersionsSince string
	CommandsPath         string
	EntitiesPath         string
	DatamapsPath         string
	ProtobufsPath        string
	GameEventsPaths      []GameEventsPath
	PanoramaPath         string
}

var Games = []Game{{
	ID:                   "cs2",
	Name:                 "Counter-Strike 2",
	Icon:                 "https://shared.fastly.steamstatic.com/community_assets/images/apps/730/8dbc71957312bbd3baea65848b545be9eae2a355.jpg",
	RepoOwner:            "Swiftly-Tracker",
	RepoName:             "CS2-Dumps",
	DumpPath:             "dump/sdk.json",
	ConvarsPath:          "dump/convars.json",
	ConvarsVersionsSince: "4a18dfa0e582bd997f2976fb979d1cfeb61956d4",
	CommandsPath:         "dump/commands.json",
	EntitiesPath:         "dump/entities.json",
	DatamapsPath:         "dump/datamaps.json",
	ProtobufsPath:        "protobufs",
	GameEventsPaths: []GameEventsPath{
		{"core.gameevents", "install/game/core/pak01/resource/core.gameevents"},
		{"game.gameevents", "install/game/csgo/pak01/resource/game.gameevents"},
		{"mod.gameevents", "install/game/csgo/pak01/resource/mod.gameevents"},
	},
	PanoramaPath: "dump/panorama.json",
}}

var DefaultGameID = Games[0].ID

func GetGame(id string) (Game, bool) {
	for _, g := range Games {
		if g.ID == id {
			return g, true
		}
	}
	return Game{}, false
}

func FileURL(g Game, path, ref string) string {
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", g.RepoOwner, g.RepoName, ref, path)
}

func (g Game) Commit(ref, path string) CommitTarget {
	return CommitTarget{Owner: g.RepoOwner, Repo: g.RepoName, Ref: ref, Path: path}
}
