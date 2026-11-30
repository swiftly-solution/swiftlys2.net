export type Game = { id: string; name: string; icon: string };

export const GAMES: Game[] = [
    {
        id: "cs2",
        name: "Counter-Strike 2",
        icon: "https://shared.fastly.steamstatic.com/community_assets/images/apps/730/8dbc71957312bbd3baea65848b545be9eae2a355.jpg",
    },
];

export const DEFAULT_GAME_ID = GAMES[0].id;

export function getGame(id: string): Game | undefined {
    return GAMES.find((game) => game.id === id);
}
