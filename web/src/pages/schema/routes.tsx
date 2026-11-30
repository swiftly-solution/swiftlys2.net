import { lazy } from "react";
import { Route } from "react-router";
import { api } from "@/lib/api";
import {
    DefaultGame,
    DiffPage,
    VersionsPage,
    ViewerShell,
} from "@/pages/viewer/shared";

const SchemaLayout = lazy(() => import("./schema-layout"));
const SchemaIndex = lazy(() => import("./schema-index"));
const SchemaEntry = lazy(() => import("./schema-entry"));
const EntityLayout = lazy(() => import("./entity-layout"));
const EntityIndex = lazy(() => import("./entity-index"));
const EntityEntry = lazy(() => import("./entity-entry"));
const DiffView = lazy(() =>
    import("@/components/schema/diff-view").then((m) => ({
        default: m.DiffView,
    })),
);
const EntitiesDiffView = lazy(() =>
    import("@/components/entities/entities-diff-view").then((m) => ({
        default: m.EntitiesDiffView,
    })),
);

const SCHEMA = "/schema-viewer";
const ENTITY = "/entity-viewer";

export function schemaRoutes() {
    return (
        <>
            <Route
                path="schema-viewer"
                element={
                    <ViewerShell
                        title={
                            <>
                                Schema{" "}
                                <span className="text-accent">Viewer</span>
                            </>
                        }
                        errorText="Schema data is temporarily unavailable - try again shortly."
                    />
                }
            >
                <Route index element={<DefaultGame base={SCHEMA} />} />
                <Route path=":game" element={<SchemaLayout />}>
                    <Route index element={<SchemaIndex />} />
                    <Route
                        path="versions"
                        element={
                            <VersionsPage
                                base={SCHEMA}
                                load={async (game) =>
                                    (await api.getApiSchemaVersions({ game }))
                                        .body?.versions ?? []
                                }
                            />
                        }
                    />
                    <Route
                        path="diff"
                        element={
                            <DiffPage
                                base={SCHEMA}
                                load={async (game, from, to) =>
                                    (
                                        await api.getApiSchemaDiff({
                                            game,
                                            from,
                                            to,
                                        })
                                    ).body!
                                }
                                render={(diff, from, to) => (
                                    <DiffView diff={diff} from={from} to={to} />
                                )}
                            />
                        }
                    />
                    <Route path=":project/:name" element={<SchemaEntry />} />
                </Route>
            </Route>
            <Route
                path="entity-viewer"
                element={
                    <ViewerShell
                        title={
                            <>
                                Entity <span className="text-accent">Data</span>
                            </>
                        }
                        errorText="Entity data is temporarily unavailable - try again shortly."
                    />
                }
            >
                <Route index element={<DefaultGame base={ENTITY} />} />
                <Route path=":game" element={<EntityLayout />}>
                    <Route index element={<EntityIndex />} />
                    <Route
                        path="versions"
                        element={
                            <VersionsPage
                                base={ENTITY}
                                load={async (game) =>
                                    (await api.getApiEntitiesVersions({ game }))
                                        .body?.versions ?? []
                                }
                            />
                        }
                    />
                    <Route
                        path="diff"
                        element={
                            <DiffPage
                                base={ENTITY}
                                load={async (game, from, to) =>
                                    (
                                        await api.getApiEntitiesDiff({
                                            game,
                                            from,
                                            to,
                                        })
                                    ).body!
                                }
                                render={(diff, from, to) => (
                                    <EntitiesDiffView
                                        diff={diff}
                                        from={from}
                                        to={to}
                                    />
                                )}
                            />
                        }
                    />
                    <Route path=":className" element={<EntityEntry />} />
                </Route>
            </Route>
        </>
    );
}
