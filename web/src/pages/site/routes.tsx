import { lazy } from "react";
import { Route } from "react-router";

const Home = lazy(() => import("./home"));
const Features = lazy(() => import("./features"));
const Ai = lazy(() => import("./ai"));
const Rewind = lazy(() => import("./rewind"));
const ReleasesLayout = lazy(() => import("./releases-layout"));
const ReleasesIndex = lazy(() =>
    import("./releases-layout").then((m) => ({ default: m.ReleasesIndex })),
);
const Release = lazy(() => import("./release"));

export function siteRoutes() {
    return (
        <>
            <Route index element={<Home />} />
            <Route path="features" element={<Features />} />
            <Route path="ai" element={<Ai />} />
            <Route path="rewind" element={<Rewind />} />
            <Route path="rewind/2026" element={<Rewind />} />
            <Route path="releases" element={<ReleasesLayout />}>
                <Route index element={<ReleasesIndex />} />
                <Route path=":tag" element={<Release />} />
            </Route>
        </>
    );
}
