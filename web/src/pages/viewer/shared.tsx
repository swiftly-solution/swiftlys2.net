import { Suspense, type ReactNode } from "react";
import {
    Navigate,
    Outlet,
    useLocation,
    useParams,
    useSearchParams,
} from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import Link from "@/components/link";
import { ErrorBoundary, Unavailable } from "@/components/error-boundary";
import { NotFound } from "@/components/not-found";
import { formatTimestamp } from "@/lib/github";
import { DEFAULT_GAME_ID, getGame, type Game } from "@/lib/schema/games";
import type { Version } from "@/lib/sdk";

export function ViewerShell({
    title,
    errorText,
}: {
    title: ReactNode;
    errorText: string;
}) {
    const { pathname } = useLocation();
    return (
        <div className="relative flex-1 overflow-hidden px-6 pb-16 pt-12">
            <div
                className="pointer-events-none absolute inset-x-0 top-0 -z-10"
                style={{
                    backgroundImage:
                        "linear-gradient(rgba(255,255,255,0.05) 1px, transparent 1px), linear-gradient(90deg, rgba(255,255,255,0.05) 1px, transparent 1px)",
                    backgroundSize: "48px 48px",
                    maskImage: "linear-gradient(to bottom, black, transparent)",
                    height: "420px",
                }}
            />
            <div className="mx-auto max-w-[1800px]">
                <h1 className="text-3xl font-bold tracking-tight text-zinc-300 sm:text-4xl">
                    {title}
                </h1>

                <ErrorBoundary
                    resetKey={pathname}
                    fallback={
                        <div className="mt-8">
                            <Unavailable>{errorText}</Unavailable>
                        </div>
                    }
                >
                    <Suspense fallback={null}>
                        <Outlet />
                    </Suspense>
                </ErrorBoundary>
            </div>
        </div>
    );
}

export function DefaultGame({ base }: { base: string }) {
    return <Navigate to={`${base}/${DEFAULT_GAME_ID}`} replace />;
}

export function useGame(): Game | undefined {
    return getGame(useParams().game ?? "");
}

export function KnownGame({
    children,
}: {
    children: (game: Game) => ReactNode;
}) {
    const game = useGame();
    return game ? children(game) : <NotFound />;
}

function versionLabel(v: Version): string {
    const version = v.patchVersion ?? v.sha.slice(0, 7);
    return v.buildId ? `${version} (build ${v.buildId})` : version;
}

export function VersionsPage({
    base,
    load,
}: {
    base: string;
    load: (game: string) => Promise<Version[]>;
}) {
    const gameId = useParams().game ?? "";
    const { data: versions } = useSuspenseQuery({
        queryKey: [base, "versions", gameId],
        queryFn: () => load(gameId).catch(() => null),
    });

    if (!versions) {
        return (
            <Unavailable>
                Version history is temporarily unavailable - try again shortly.
            </Unavailable>
        );
    }

    if (versions.length === 0) {
        return (
            <div className="rounded-2xl border border-white/10 bg-zinc-950/40 p-6 text-center text-sm text-zinc-500">
                No version history found for this game.
            </div>
        );
    }

    return (
        <div className="space-y-6">
            {versions.length > 1 && (
                <div className="rounded-2xl border border-white/10 bg-zinc-950/40 p-6">
                    <div className="font-mono text-xs uppercase tracking-wide text-zinc-500">
                        Compare versions
                    </div>
                    <form
                        action={`${base}/${gameId}/diff`}
                        method="get"
                        className="mt-3 flex flex-wrap items-center gap-3"
                    >
                        <select
                            name="from"
                            defaultValue={versions[1].sha}
                            className="rounded-lg border border-white/10 bg-black/40 px-3 py-2 font-mono text-sm text-white focus:outline-none"
                        >
                            {versions.map((v) => (
                                <option key={v.sha} value={v.sha}>
                                    {versionLabel(v)}
                                </option>
                            ))}
                        </select>
                        <span className="font-mono text-sm text-zinc-500">
                            &rarr;
                        </span>
                        <select
                            name="to"
                            defaultValue={versions[0].sha}
                            className="rounded-lg border border-white/10 bg-black/40 px-3 py-2 font-mono text-sm text-white focus:outline-none"
                        >
                            {versions.map((v) => (
                                <option key={v.sha} value={v.sha}>
                                    {versionLabel(v)}
                                </option>
                            ))}
                        </select>
                        <button
                            type="submit"
                            className="rounded-lg bg-accent px-4 py-2 font-mono text-sm font-medium text-black transition-opacity hover:opacity-90"
                        >
                            view diff
                        </button>
                    </form>
                </div>
            )}

            <div className="divide-y divide-white/10 rounded-2xl border border-white/10 bg-zinc-950/40">
                {versions.map((version, index) => {
                    const previous = versions[index + 1];
                    return (
                        <div
                            key={version.sha}
                            className="flex flex-wrap items-center justify-between gap-3 px-6 py-4"
                        >
                            <div>
                                <div className="flex items-center gap-2">
                                    <span className="font-mono text-lg font-bold text-white">
                                        {version.patchVersion ??
                                            version.sha.slice(0, 7)}
                                    </span>
                                    {version.buildId && (
                                        <span className="rounded-full border border-white/10 px-2 py-0.5 font-mono text-[10px] text-zinc-500">
                                            build {version.buildId}
                                        </span>
                                    )}
                                    {version.filesModified != null && (
                                        <span className="rounded-full border border-accent/20 bg-accent/10 px-2 py-0.5 font-mono text-[10px] text-accent">
                                            {version.filesModified} modified
                                        </span>
                                    )}
                                </div>
                                <div className="mt-1 font-mono text-xs text-zinc-500">
                                    {version.buildDate ??
                                        formatTimestamp(version.commitDate)}
                                </div>
                            </div>

                            {previous && (
                                <Link
                                    href={`${base}/${gameId}/diff?from=${previous.sha}&to=${version.sha}`}
                                    className="rounded-lg border border-white/10 px-3 py-1.5 font-mono text-xs text-zinc-300 transition-colors hover:border-accent/30 hover:text-accent"
                                >
                                    view changes since{" "}
                                    {previous.patchVersion ??
                                        previous.sha.slice(0, 7)}
                                </Link>
                            )}
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

export function DiffPage<T>({
    base,
    load,
    render,
}: {
    base: string;
    load: (game: string, from: string, to: string) => Promise<T>;
    render: (diff: T, from: string, to: string) => ReactNode;
}) {
    const gameId = useParams().game ?? "";
    const [params] = useSearchParams();
    const from = params.get("from") ?? "";
    const to = params.get("to") ?? "";

    if (!from || !to) {
        return (
            <Unavailable>
                Missing <span className="font-mono">from</span>/
                <span className="font-mono">to</span> parameters - pick two
                versions from the{" "}
                <Link
                    href={`${base}/${gameId}/versions`}
                    className="text-accent hover:underline"
                >
                    versions page
                </Link>
                .
            </Unavailable>
        );
    }
    return (
        <LoadedDiff
            base={base}
            gameId={gameId}
            from={from}
            to={to}
            load={load}
            render={render}
        />
    );
}

function LoadedDiff<T>({
    base,
    gameId,
    from,
    to,
    load,
    render,
}: {
    base: string;
    gameId: string;
    from: string;
    to: string;
    load: (game: string, from: string, to: string) => Promise<T>;
    render: (diff: T, from: string, to: string) => ReactNode;
}) {
    const { data } = useSuspenseQuery({
        queryKey: [base, "diff", gameId, from, to],
        queryFn: () => load(gameId, from, to).catch(() => null),
    });
    if (data === null) {
        return (
            <Unavailable>
                Diff data is temporarily unavailable - try again shortly.
            </Unavailable>
        );
    }
    return render(data, from, to);
}
