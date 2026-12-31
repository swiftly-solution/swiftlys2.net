import { useState } from "react";
import { CountUp } from "@/components/count-up";
import {
    REWIND_FALLBACK_STATS,
    REWIND_YEAR,
    type MonthCadence,
} from "@/lib/rewind-2026";

export interface PulseMetrics {
    commits2026: number;
    mergedPRs2026: number;
    releasesTotal2026: number;
    releasesStable2026: number;
    stars: number;
    forks: number;
}

export function PulseHero({
    metrics,
    monthly,
}: {
    metrics: PulseMetrics;
    monthly: MonthCadence[];
}) {
    const [selectedIdx, setSelectedIdx] = useState(monthly.length - 1);
    const active = monthly[selectedIdx] ?? monthly[0];
    const maxTotal = Math.max(...monthly.map((m) => m.total), 1);

    return (
        <section id="pulse" className="px-4 pb-20 pt-16 sm:px-6 sm:pt-24">
            <div className="mx-auto max-w-5xl">
                <div className="flex flex-wrap items-baseline justify-between gap-2 font-mono text-xs text-zinc-500">
                    <span>swiftlys2 · year in review</span>
                    <span>
                        {REWIND_FALLBACK_STATS.firstStable2026} –{" "}
                        {REWIND_FALLBACK_STATS.lastStable2026}
                    </span>
                </div>

                <h1 className="mt-4 text-4xl font-semibold tracking-[-0.035em] text-white sm:text-7xl">
                    SwiftlyS2 in {REWIND_YEAR}
                    <span className="text-accent">.</span>
                </h1>

                <p className="mt-5 max-w-2xl text-base leading-relaxed text-zinc-400 sm:text-lg">
                    Twelve months of CS2 patches, framework rewrites, new tools,
                    and community plugins. Here is everything that shipped.
                </p>

                {/* Flat hairline stat strip */}
                <div className="mt-12 grid grid-cols-2 gap-y-8 border-y border-white/[0.08] py-8 font-mono sm:grid-cols-4 sm:gap-y-0">
                    {[
                        {
                            label: "Releases",
                            value: metrics.releasesTotal2026,
                            sub: `${metrics.releasesStable2026} stable`,
                        },
                        {
                            label: "Commits",
                            value: metrics.commits2026,
                            sub: `${metrics.mergedPRs2026} merged PRs`,
                        },
                        {
                            label: "Stars",
                            value: metrics.stars,
                            sub: `up from ${REWIND_FALLBACK_STATS.stars2025}`,
                        },
                        {
                            label: "Forks",
                            value: metrics.forks,
                            sub: `up from ${REWIND_FALLBACK_STATS.forks2025}`,
                        },
                    ].map((stat, i) => (
                        <div
                            key={stat.label}
                            className={
                                i > 0
                                    ? "sm:border-l sm:border-white/[0.08] sm:pl-6"
                                    : ""
                            }
                        >
                            <div className="text-xs text-zinc-500">
                                {stat.label}
                            </div>
                            <div className="mt-1 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
                                <CountUp value={stat.value} format />
                            </div>
                            <div className="mt-1 text-xs text-zinc-500">
                                {stat.sub}
                            </div>
                        </div>
                    ))}
                </div>

                {/* Minimal 12-month patch chart */}
                <div className="mt-12">
                    <div className="flex flex-wrap items-baseline justify-between gap-4 font-mono text-xs">
                        <div className="text-zinc-400">
                            Monthly patch drops{" "}
                            <span className="text-zinc-600">
                                (hover or click a month)
                            </span>
                        </div>
                        {active && (
                            <div className="flex items-center gap-3 text-zinc-400">
                                <span className="text-white">
                                    {active.label} {REWIND_YEAR}
                                </span>
                                <span>{active.total} total</span>
                                <span className="text-accent">
                                    {active.stable} stable
                                </span>
                                <span className="text-zinc-500">
                                    {active.beta} beta
                                </span>
                            </div>
                        )}
                    </div>

                    <div className="mt-5 grid grid-cols-12 items-end gap-1.5 border-b border-white/[0.08] pb-3 sm:gap-2.5">
                        {monthly.map((m, idx) => {
                            const isSelected = idx === selectedIdx;
                            const totalPct = Math.max(
                                12,
                                Math.round((m.total / maxTotal) * 100),
                            );
                            const stablePct = Math.max(
                                m.stable > 0 ? 18 : 0,
                                Math.round(
                                    (m.stable / Math.max(m.total, 1)) * 100,
                                ),
                            );
                            return (
                                <button
                                    key={m.label}
                                    type="button"
                                    onMouseEnter={() => setSelectedIdx(idx)}
                                    onFocus={() => setSelectedIdx(idx)}
                                    onClick={() => setSelectedIdx(idx)}
                                    className="group flex cursor-pointer flex-col items-center gap-2 focus:outline-none"
                                >
                                    <div className="flex h-36 w-full items-end sm:h-44">
                                        <div
                                            className={`flex w-full flex-col justify-end transition-colors ${
                                                isSelected
                                                    ? "bg-white/25"
                                                    : "bg-white/[0.08] group-hover:bg-white/15"
                                            }`}
                                            style={{ height: `${totalPct}%` }}
                                        >
                                            <div
                                                className={`w-full transition-colors ${
                                                    isSelected
                                                        ? "bg-accent"
                                                        : "bg-accent/55 group-hover:bg-accent"
                                                }`}
                                                style={{
                                                    height: `${stablePct}%`,
                                                }}
                                            />
                                        </div>
                                    </div>
                                    <span
                                        className={`font-mono text-[10px] sm:text-xs ${
                                            isSelected
                                                ? "text-white"
                                                : "text-zinc-600 group-hover:text-zinc-300"
                                        }`}
                                    >
                                        <span className="sm:hidden">
                                            {m.label[0]}
                                        </span>
                                        <span className="hidden sm:inline">
                                            {m.label}
                                        </span>
                                    </span>
                                </button>
                            );
                        })}
                    </div>

                    {active && active.highlights.length > 0 && (
                        <div className="mt-3 flex flex-wrap items-center gap-x-2 gap-y-1 font-mono text-xs text-zinc-500">
                            <span>{active.label} drops:</span>
                            <span className="text-zinc-300">
                                {active.highlights.join(" · ")}
                            </span>
                        </div>
                    )}
                </div>
            </div>
        </section>
    );
}
