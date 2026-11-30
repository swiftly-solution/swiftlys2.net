import { Suspense } from "react";
import { Navigate, Outlet } from "react-router";
import { GridBackdrop } from "@/components/grid-backdrop";
import { ReleaseRail } from "@/components/releases/release-rail";
import { Unavailable } from "@/components/error-boundary";
import { useAllReleases } from "@/lib/api";

export default function ReleasesLayout() {
    const releases = useAllReleases();

    return (
        <div className="relative flex-1 px-6 pb-16 pt-12">
            <GridBackdrop />
            <div className="mx-auto max-w-[1350px]">
                <h1 className="text-3xl font-bold tracking-tight text-zinc-300 sm:text-4xl">
                    Release <span className="text-accent">Notes</span>
                </h1>
                <div className="mt-8 grid gap-8 lg:grid-cols-[220px_1fr]">
                    <ReleaseRail
                        items={releases.map((r) => ({
                            tag: r.tag,
                            date: r.publishedAt?.slice(0, 10) ?? "-",
                            prerelease: r.prerelease,
                        }))}
                    />
                    <div className="min-w-0">
                        <Suspense fallback={null}>
                            <Outlet />
                        </Suspense>
                    </div>
                </div>
            </div>
        </div>
    );
}

export function ReleasesIndex() {
    const releases = useAllReleases();
    const latest = releases.find((r) => !r.prerelease) ?? releases[0];
    if (!latest) {
        return (
            <Unavailable>
                Releases are temporarily unavailable - try again shortly.
            </Unavailable>
        );
    }
    return (
        <Navigate to={`/releases/${encodeURIComponent(latest.tag)}`} replace />
    );
}
