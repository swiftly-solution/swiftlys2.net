import { Suspense, useEffect } from "react";
import { Outlet, Route, Routes, useLocation } from "react-router";
import { SiteHeader } from "@/components/site-header";
import { SiteFooter } from "@/components/site-footer";
import { NotFound } from "@/components/not-found";
import { ErrorBoundary, Unavailable } from "@/components/error-boundary";
import { siteRoutes } from "@/pages/site/routes";
import { docsRoutes } from "@/pages/docs/routes";
import { schemaRoutes } from "@/pages/schema/routes";
import { convarsRoutes } from "@/pages/convars/routes";
import { protobufRoutes } from "@/pages/protobuf/routes";

function titleOf(pathname: string): string {
    if (pathname === "/features") return "Features - SwiftlyS2";
    if (pathname === "/releases" || pathname.startsWith("/releases/"))
        return "Releases - SwiftlyS2";
    if (pathname === "/rewind" || pathname === "/rewind/2026")
        return "2026 Rewind - SwiftlyS2";
    return "SwiftlyS2";
}

function Layout() {
    const { pathname, hash } = useLocation();

    useEffect(() => {
        document.title = titleOf(pathname);
    }, [pathname]);
    useEffect(() => {
        if (!hash) {
            window.scrollTo(0, 0);
            return;
        }
        const id = decodeURIComponent(hash.slice(1));
        const scroll = () => {
            const el = document.getElementById(id);
            el?.scrollIntoView();
            return Boolean(el);
        };
        if (scroll()) return;
        const observer = new MutationObserver(
            () => scroll() && observer.disconnect(),
        );
        observer.observe(document.body, { childList: true, subtree: true });
        const timer = setTimeout(() => observer.disconnect(), 10_000);
        return () => {
            observer.disconnect();
            clearTimeout(timer);
        };
    }, [pathname, hash]);

    return (
        <>
            <SiteHeader />
            <main className="flex flex-1 flex-col">
                <ErrorBoundary
                    resetKey={pathname}
                    fallback={
                        <div className="mx-auto w-full max-w-6xl px-6 py-24">
                            <Unavailable>
                                This page is temporarily unavailable - try again
                                shortly.
                            </Unavailable>
                        </div>
                    }
                >
                    <Suspense fallback={null}>
                        <Outlet />
                    </Suspense>
                </ErrorBoundary>
            </main>
            <SiteFooter />
        </>
    );
}

export default function App() {
    return (
        <Routes>
            <Route element={<Layout />}>
                {siteRoutes()}
                {docsRoutes()}
                {schemaRoutes()}
                {convarsRoutes()}
                {protobufRoutes()}
                <Route path="*" element={<NotFound />} />
            </Route>
        </Routes>
    );
}
