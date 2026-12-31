import { useSuspenseQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import {
    buildMonthlyCadence,
    REWIND_FALLBACK_STATS,
    REWIND_YEAR,
} from "@/lib/rewind-2026";
import { TelemetryRail } from "@/components/rewind/telemetry-rail";
import {
    PulseHero,
    type PulseMetrics,
} from "@/components/rewind/pulse-hero";
import { StackScrolly } from "@/components/rewind/stack-scrolly";
import { DiffComparator } from "@/components/rewind/diff-comparator";
import { RepoExplorer } from "@/components/rewind/repo-explorer";
import { BuildManifest } from "@/components/rewind/build-manifest";

export default function RewindPage() {
    const { data } = useSuspenseQuery({
        queryKey: ["rewind", REWIND_YEAR],
        queryFn: async () => {
            const [statsRes, releasesRes, contributorsRes] = await Promise.all([
                api.getApiGithubStats({}).catch(() => null),
                api.listAllReleases({}).catch(() => null),
                api.getApiGithubContributors({ limit: 100 }).catch(() => null),
            ]);

            const releases = releasesRes?.body?.releases ?? [];
            const prefix = `${REWIND_YEAR}-`;
            const releasesInYear = releases.filter((r) =>
                r.publishedAt?.startsWith(prefix),
            );
            const stableCount = releasesInYear.filter(
                (r) => !r.prerelease,
            ).length;

            const metrics: PulseMetrics = {
                commits2026: REWIND_FALLBACK_STATS.commits2026,
                mergedPRs2026: REWIND_FALLBACK_STATS.mergedPRs2026,
                releasesTotal2026:
                    releasesInYear.length > 0
                        ? Math.max(
                              releasesInYear.length,
                              REWIND_FALLBACK_STATS.releasesTotal2026,
                          )
                        : REWIND_FALLBACK_STATS.releasesTotal2026,
                releasesStable2026:
                    stableCount > 0
                        ? stableCount
                        : REWIND_FALLBACK_STATS.releasesStable2026,
                stars:
                    statsRes?.body?.stars && statsRes.body.stars > 0
                        ? statsRes.body.stars
                        : REWIND_FALLBACK_STATS.stars,
                forks:
                    statsRes?.body?.forks && statsRes.body.forks > 0
                        ? statsRes.body.forks
                        : REWIND_FALLBACK_STATS.forks,
            };

            return {
                metrics,
                monthly: buildMonthlyCadence(releases),
                contributors: contributorsRes?.body?.contributors ?? [],
            };
        },
    });

    return (
        <div className="flex flex-1 flex-col">
            <TelemetryRail />
            <PulseHero metrics={data.metrics} monthly={data.monthly} />
            <StackScrolly />
            <DiffComparator
                stars={data.metrics.stars}
                forks={data.metrics.forks}
            />
            <RepoExplorer contributors={data.contributors} />
            <BuildManifest metrics={data.metrics} />
        </div>
    );
}
