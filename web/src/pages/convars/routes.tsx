import { lazy } from "react";
import { Route } from "react-router";
import { api } from "@/lib/api";
import {
    DefaultGame,
    DiffPage,
    VersionsPage,
    ViewerShell,
} from "@/pages/viewer/shared";

const ConvarsLayout = lazy(() => import("./convars-layout"));
const ConvarsIndex = lazy(() => import("./convars-index"));
const ConvarsEntry = lazy(() => import("./convars-entry"));
const GameEventsLayout = lazy(() => import("./gameevents-layout"));
const GameEventsIndex = lazy(() => import("./gameevents-index"));
const GameEventsEntry = lazy(() => import("./gameevents-entry"));
const ConvarsDiffView = lazy(() =>
    import("@/components/convars/convars-diff-view").then((m) => ({
        default: m.ConvarsDiffView,
    })),
);
const GameEventsDiffView = lazy(() =>
    import("@/components/gameevents/gameevents-diff-view").then((m) => ({
        default: m.GameEventsDiffView,
    })),
);

const CONVARS = "/convars-viewer";
const GAMEEVENTS = "/gameevents-viewer";

export function convarsRoutes() {
    return (
        <>
            <Route
                path="convars-viewer"
                element={
                    <ViewerShell
                        title={
                            <>
                                ConVar &{" "}
                                <span className="text-accent">Command</span>{" "}
                                Viewer
                            </>
                        }
                        errorText="ConVar data is temporarily unavailable - try again shortly."
                    />
                }
            >
                <Route index element={<DefaultGame base={CONVARS} />} />
                <Route path=":game" element={<ConvarsLayout />}>
                    <Route index element={<ConvarsIndex />} />
                    <Route
                        path="versions"
                        element={
                            <VersionsPage
                                base={CONVARS}
                                load={async (game) =>
                                    (await api.getApiConvarsVersions({ game }))
                                        .body?.versions ?? []
                                }
                            />
                        }
                    />
                    <Route
                        path="diff"
                        element={
                            <DiffPage
                                base={CONVARS}
                                load={async (game, from, to) =>
                                    (
                                        await api.getApiConvarsDiff({
                                            game,
                                            from,
                                            to,
                                        })
                                    ).body!
                                }
                                render={(diff, from, to) => (
                                    <ConvarsDiffView
                                        diff={diff}
                                        from={from}
                                        to={to}
                                    />
                                )}
                            />
                        }
                    />
                    <Route path=":module/:name" element={<ConvarsEntry />} />
                </Route>
            </Route>
            <Route
                path="gameevents-viewer"
                element={
                    <ViewerShell
                        title={
                            <>
                                Game Events{" "}
                                <span className="text-accent">Viewer</span>
                            </>
                        }
                        errorText="Game event data is temporarily unavailable - try again shortly."
                    />
                }
            >
                <Route index element={<DefaultGame base={GAMEEVENTS} />} />
                <Route path=":game" element={<GameEventsLayout />}>
                    <Route index element={<GameEventsIndex />} />
                    <Route
                        path="versions"
                        element={
                            <VersionsPage
                                base={GAMEEVENTS}
                                load={async (game) =>
                                    (
                                        await api.getApiGameeventsVersions({
                                            game,
                                        })
                                    ).body?.versions ?? []
                                }
                            />
                        }
                    />
                    <Route
                        path="diff"
                        element={
                            <DiffPage
                                base={GAMEEVENTS}
                                load={async (game, from, to) =>
                                    (
                                        await api.getApiGameeventsDiff({
                                            game,
                                            from,
                                            to,
                                        })
                                    ).body!
                                }
                                render={(diff, from, to) => (
                                    <GameEventsDiffView
                                        diff={diff}
                                        from={from}
                                        to={to}
                                    />
                                )}
                            />
                        }
                    />
                    <Route path=":name" element={<GameEventsEntry />} />
                </Route>
            </Route>
        </>
    );
}
