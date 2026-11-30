import { lazy } from "react";
import { Route } from "react-router";
import { api } from "@/lib/api";
import {
    DefaultGame,
    DiffPage,
    VersionsPage,
    ViewerShell,
} from "@/pages/viewer/shared";

const ProtobufLayout = lazy(() => import("./protobuf-layout"));
const ProtobufIndex = lazy(() => import("./protobuf-index"));
const ProtobufEntry = lazy(() => import("./protobuf-entry"));
const PanoramaLayout = lazy(() => import("./panorama-layout"));
const PanoramaIndex = lazy(() => import("./panorama-index"));
const PanoramaEntry = lazy(() => import("./panorama-entry"));
const ProtobufDiffView = lazy(() =>
    import("@/components/protobuf/protobuf-diff-view").then((m) => ({
        default: m.ProtobufDiffView,
    })),
);
const PanoramaDiffView = lazy(() =>
    import("@/components/panorama/panorama-diff-view").then((m) => ({
        default: m.PanoramaDiffView,
    })),
);

const PROTOBUF = "/protobuf-viewer";
const PANORAMA = "/panorama-viewer";

export function protobufRoutes() {
    return (
        <>
            <Route
                path="protobuf-viewer"
                element={
                    <ViewerShell
                        title={
                            <>
                                Protobuf{" "}
                                <span className="text-accent">Viewer</span>
                            </>
                        }
                        errorText="Protobuf data is temporarily unavailable - try again shortly."
                    />
                }
            >
                <Route index element={<DefaultGame base={PROTOBUF} />} />
                <Route path=":game" element={<ProtobufLayout />}>
                    <Route index element={<ProtobufIndex />} />
                    <Route
                        path="versions"
                        element={
                            <VersionsPage
                                base={PROTOBUF}
                                load={async (game) =>
                                    (await api.getApiProtobufVersions({ game }))
                                        .body?.versions ?? []
                                }
                            />
                        }
                    />
                    <Route
                        path="diff"
                        element={
                            <DiffPage
                                base={PROTOBUF}
                                load={async (game, from, to) =>
                                    (
                                        await api.getApiProtobufDiff({
                                            game,
                                            from,
                                            to,
                                        })
                                    ).body!
                                }
                                render={(diff, from, to) => (
                                    <ProtobufDiffView
                                        diff={diff}
                                        from={from}
                                        to={to}
                                    />
                                )}
                            />
                        }
                    />
                    <Route path=":file/:name" element={<ProtobufEntry />} />
                </Route>
            </Route>
            <Route
                path="panorama-viewer"
                element={
                    <ViewerShell
                        title={
                            <>
                                Panorama{" "}
                                <span className="text-accent">Property</span>{" "}
                                Viewer
                            </>
                        }
                        errorText="Panorama data is temporarily unavailable - try again shortly."
                    />
                }
            >
                <Route index element={<DefaultGame base={PANORAMA} />} />
                <Route path=":game" element={<PanoramaLayout />}>
                    <Route index element={<PanoramaIndex />} />
                    <Route
                        path="versions"
                        element={
                            <VersionsPage
                                base={PANORAMA}
                                load={async (game) =>
                                    (await api.getApiPanoramaVersions({ game }))
                                        .body?.versions ?? []
                                }
                            />
                        }
                    />
                    <Route
                        path="diff"
                        element={
                            <DiffPage
                                base={PANORAMA}
                                load={async (game, from, to) =>
                                    (
                                        await api.getApiPanoramaDiff({
                                            game,
                                            from,
                                            to,
                                        })
                                    ).body!
                                }
                                render={(diff, from, to) => (
                                    <PanoramaDiffView
                                        diff={diff}
                                        from={from}
                                        to={to}
                                    />
                                )}
                            />
                        }
                    />
                    <Route path=":name" element={<PanoramaEntry />} />
                </Route>
            </Route>
        </>
    );
}
