import { useState } from "react";
import { Check, Copy } from "lucide-react";
import Link from "@/components/link";
import { REPO_URL } from "@/lib/github";
import {
    REWIND_COMMUNITY,
    REWIND_FALLBACK_STATS,
    REWIND_YEAR,
} from "@/lib/rewind-2026";
import type { PulseMetrics } from "@/components/rewind/pulse-hero";

export function BuildManifest({ metrics }: { metrics: PulseMetrics }) {
    const [copied, setCopied] = useState(false);

    const recapMarkdown = [
        `# SwiftlyS2 — ${REWIND_YEAR} Rewind`,
        `- Releases: ${metrics.releasesTotal2026} (${metrics.releasesStable2026} stable: ${REWIND_FALLBACK_STATS.firstStable2026} -> ${REWIND_FALLBACK_STATS.lastStable2026})`,
        `- Commits: ${metrics.commits2026} (${metrics.mergedPRs2026} merged PRs)`,
        `- GitHub: ${metrics.stars} stars · ${metrics.forks} forks`,
        `- New Repos: ${REWIND_FALLBACK_STATS.newRepos2026} (codegen, swiftlys2.net, swiftlys2-extension-sdk, coreclr-tracer, devtools, ...)`,
        `- Highlights: AG2, GameHooks, New Menu System, C++ Extensions, MCP Server, Kura/Minato Rewrite, Zero-Lag Sprint`,
        `https://swiftlys2.net/rewind`,
    ].join("\n");

    const copyRecap = async () => {
        try {
            await navigator.clipboard.writeText(recapMarkdown);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            // Clipboard unavailable
        }
    };

    const rows = [
        [
            "Version span",
            `${REWIND_FALLBACK_STATS.firstStable2026} → ${REWIND_FALLBACK_STATS.lastStable2026}`,
        ],
        [
            "Releases",
            `${metrics.releasesTotal2026} (${metrics.releasesStable2026} stable)`,
        ],
        [
            "Commits / PRs",
            `${metrics.commits2026} commits · ${metrics.mergedPRs2026} PRs`,
        ],
        ["GitHub", `${metrics.stars} stars · ${metrics.forks} forks`],
        [
            "New repos",
            `${REWIND_FALLBACK_STATS.newRepos2026} launched (${REWIND_FALLBACK_STATS.activeRepos2026} active)`,
        ],
        ["Next map", "2027"],
    ];

    return (
        <section
            id="manifest"
            className="border-t border-white/[0.08] px-4 py-20 sm:px-6 sm:py-28"
        >
            <div className="mx-auto max-w-5xl">
                <div className="flex flex-wrap items-baseline justify-between gap-4">
                    <h2 className="text-2xl font-semibold tracking-[-0.02em] text-white sm:text-3xl">
                        GG WP {REWIND_YEAR}
                    </h2>
                    <button
                        type="button"
                        onClick={copyRecap}
                        className="inline-flex cursor-pointer items-center gap-1.5 font-mono text-xs text-zinc-400 transition-colors hover:text-accent"
                    >
                        {copied ? (
                            <>
                                <Check className="h-3.5 w-3.5 text-accent" />
                                copied
                            </>
                        ) : (
                            <>
                                <Copy className="h-3.5 w-3.5" />
                                copy stats
                            </>
                        )}
                    </button>
                </div>

                <div className="mt-8 grid border-y border-white/[0.08] font-mono text-xs sm:grid-cols-2 sm:text-sm">
                    {rows.map(([k, v], i) => (
                        <div
                            key={k}
                            className={`flex items-baseline justify-between gap-4 py-3.5 ${
                                i > 0 ? "border-t border-white/[0.06]" : ""
                            } ${
                                i === 1 ? "sm:border-t-0" : ""
                            } ${
                                i % 2 === 1
                                    ? "sm:border-l sm:border-white/[0.08] sm:pl-6"
                                    : "sm:pr-6"
                            }`}
                        >
                            <span className="text-zinc-500">{k}</span>
                            <span className="text-zinc-200">{v}</span>
                        </div>
                    ))}
                </div>

                <div className="mt-10 flex flex-wrap items-center justify-between gap-6">
                    <p className="max-w-lg text-sm text-zinc-400">
                        GGs to every contributor, plugin dev, and server owner
                        who ran SwiftlyS2 in {REWIND_YEAR}. See you on the
                        server in 2027.
                    </p>
                    <div className="flex flex-wrap items-center gap-5 font-mono text-xs">
                        <Link
                            href="/docs"
                            className="cursor-pointer text-accent hover:underline"
                        >
                            docs
                        </Link>
                        <Link
                            href="/releases"
                            className="cursor-pointer text-zinc-400 hover:text-white"
                        >
                            releases
                        </Link>
                        <a
                            href={REPO_URL}
                            target="_blank"
                            rel="noreferrer"
                            className="cursor-pointer text-zinc-400 hover:text-white"
                        >
                            github
                        </a>
                        <a
                            href={REWIND_COMMUNITY.discordUrl}
                            target="_blank"
                            rel="noreferrer"
                            className="cursor-pointer text-zinc-400 hover:text-white"
                        >
                            discord
                        </a>
                    </div>
                </div>
            </div>
        </section>
    );
}
