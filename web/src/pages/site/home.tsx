import { Hero } from "@/components/hero";
import { StatsBar } from "@/components/stats-bar";
import { LanguageBreakdown } from "@/components/language-breakdown";
import { WhySwiftly } from "@/components/why-swiftly";
import { CapabilityGrid } from "@/components/capability-grid";
import { RecentReleases } from "@/components/recent-releases";
import { TopCreators } from "@/components/top-creators";
import { Faq } from "@/components/faq";
import { DeveloperCta } from "@/components/developer-cta";
import { Reveal } from "@/components/reveal";
import { useSuspenseQueries } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { timeAgo, type Release } from "@/lib/github";

const safe = <T,>(p: Promise<T>, fallback: T) => p.catch(() => fallback);

export default function Home() {
    const [stats, languages, releases, latestStableRelease, contributors] =
        useSuspenseQueries({
            queries: [
                {
                    queryKey: ["github", "stats"],
                    queryFn: () =>
                        safe(
                            api.getApiGithubStats({}).then((r) => r.body),
                            undefined,
                        ),
                },
                {
                    queryKey: ["github", "languages"],
                    queryFn: () =>
                        safe(
                            api
                                .getApiGithubLanguages({})
                                .then((r) => r.body?.languages ?? []),
                            [],
                        ),
                },
                {
                    queryKey: ["github", "releases", 20],
                    queryFn: () =>
                        safe(
                            api
                                .getApiGithubReleases({ limit: 20 })
                                .then((r) => r.body?.releases ?? []),
                            [],
                        ),
                },
                {
                    queryKey: ["github", "latest-stable"],
                    queryFn: () =>
                        safe(
                            api
                                .getApiGithubLatestStable({})
                                .then((r) => r.body?.release ?? null),
                            null,
                        ),
                },
                {
                    queryKey: ["github", "contributors"],
                    queryFn: () =>
                        safe(
                            api
                                .getApiGithubContributors({})
                                .then((r) => r.body?.contributors ?? []),
                            [],
                        ),
                },
            ],
            combine: (results) =>
                [
                    results[0].data ?? {
                        stars: 0,
                        forks: 0,
                        openIssues: 0,
                        url: "",
                    },
                    results[1].data,
                    results[2].data,
                    results[3].data,
                    results[4].data,
                ] as const,
        });

    const latestBeta =
        releases.find((r) => r.prerelease)?.tag ?? releases[0]?.tag ?? null;
    const recentBetas = releases.filter((r) => r.prerelease).slice(0, 5);
    const releaseFeed = [latestStableRelease, ...recentBetas].filter(
        (release): release is Release => release !== null,
    );

    return (
        <>
            <Hero
                latestBeta={latestBeta}
                latestStable={latestStableRelease?.tag ?? null}
            />
            <Reveal>
                <StatsBar
                    stars={stats.stars}
                    forks={stats.forks}
                    openIssues={stats.openIssues}
                    lastPush={timeAgo(stats.pushedAt)}
                />
            </Reveal>
            <Reveal delay={80}>
                <LanguageBreakdown languages={languages} />
            </Reveal>
            <Reveal>
                <WhySwiftly />
            </Reveal>
            <Reveal>
                <CapabilityGrid />
            </Reveal>
            <Reveal>
                <RecentReleases releases={releaseFeed} />
            </Reveal>
            <Reveal>
                <TopCreators contributors={contributors} />
            </Reveal>
            <Reveal>
                <Faq />
            </Reveal>
            <Reveal>
                <DeveloperCta />
            </Reveal>
        </>
    );
}
