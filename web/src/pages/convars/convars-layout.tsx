import { Suspense } from "react";
import { Outlet, useParams } from "react-router";
import { NotFound } from "@/components/not-found";
import Link from "@/components/link";
import { History } from "lucide-react";
import { GAMES, getGame } from "@/lib/schema/games";
import { GameSwitcher } from "@/components/schema/game-switcher";
import { ConvarsSidebar } from "@/components/convars/convars-sidebar";
import { ConvarsSearchResults } from "@/components/convars/convars-search-results";
import { ConvarsSearchFilterSync } from "@/components/convars/convars-search-filter-sync";
import {
    ConvarsFilterProvider,
    ConvarsFilterButton,
} from "@/components/convars/filter-context";
import { ViewerSearchProvider } from "@/components/search/viewer-search-context";
import { ViewerSearchBar } from "@/components/search/viewer-search-bar";

export default function ConvarsGameLayout() {
    const gameId = useParams().game ?? "";
    const game = getGame(gameId);
    if (!game) {
        return <NotFound />;
    }

    return (
        <ConvarsFilterProvider gameId={gameId}>
            <ViewerSearchProvider>
                <ConvarsSearchFilterSync />
                <div className="mt-6 flex flex-wrap items-center gap-3">
                    <GameSwitcher
                        games={GAMES}
                        current={game}
                        basePath="/convars-viewer"
                    />
                    <Link
                        href={`/convars-viewer/${gameId}/versions`}
                        className="flex items-center gap-2 rounded-lg border border-white/10 bg-white/5 px-3 py-2 font-mono text-sm text-zinc-300 transition-colors hover:border-white/20 hover:text-white"
                    >
                        <History className="h-4 w-4 text-zinc-500" />
                        versions
                    </Link>
                    <ConvarsFilterButton />
                    <ViewerSearchBar
                        viewerId="convars"
                        gameId={gameId}
                        placeholder="grep convar"
                        resultsSlot={<ConvarsSearchResults gameId={gameId} />}
                    />
                </div>

                <div className="mt-8 grid gap-6 lg:grid-cols-[320px_1fr]">
                    <ConvarsSidebar gameId={gameId} />

                    <div className="min-w-0">
                        <Suspense fallback={null}>
                            <Outlet />
                        </Suspense>
                    </div>
                </div>
            </ViewerSearchProvider>
        </ConvarsFilterProvider>
    );
}
