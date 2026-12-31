import { useState } from "react";
import { DIFF_TABS, REWIND_FALLBACK_STATS } from "@/lib/rewind-2026";

export function DiffComparator({
    stars,
    forks,
}: {
    stars: number;
    forks: number;
}) {
    const [activeTab, setActiveTab] = useState(DIFF_TABS[0].id);
    const current = DIFF_TABS.find((t) => t.id === activeTab) ?? DIFF_TABS[0];

    const starDeltaPct = Math.round(
        ((stars - REWIND_FALLBACK_STATS.stars2025) /
            REWIND_FALLBACK_STATS.stars2025) *
            100,
    );
    const forkDeltaPct = Math.round(
        ((forks - REWIND_FALLBACK_STATS.forks2025) /
            REWIND_FALLBACK_STATS.forks2025) *
            100,
    );

    return (
        <section
            id="diff"
            className="border-t border-white/[0.08] px-4 py-20 sm:px-6 sm:py-28"
        >
            <div className="mx-auto max-w-5xl">
                <div className="flex flex-wrap items-baseline justify-between gap-4">
                    <div>
                        <h2 className="text-2xl font-semibold tracking-[-0.02em] text-white sm:text-3xl">
                            What got buffed
                        </h2>
                        <p className="mt-1 text-sm text-zinc-500">
                            2025 vs 2026 across platform, performance, and
                            plugin APIs.
                        </p>
                    </div>

                    <div className="flex flex-wrap gap-5 border-b border-white/[0.08] font-mono text-xs">
                        {DIFF_TABS.map((tab) => {
                            const active = tab.id === current.id;
                            return (
                                <button
                                    key={tab.id}
                                    type="button"
                                    onClick={() => setActiveTab(tab.id)}
                                    className={`-mb-px cursor-pointer border-b-2 pb-2 transition-colors ${
                                        active
                                            ? "border-accent text-white"
                                            : "border-transparent text-zinc-500 hover:text-zinc-200"
                                    }`}
                                >
                                    {tab.label}
                                </button>
                            );
                        })}
                    </div>
                </div>

                <p className="mt-6 max-w-3xl text-sm leading-relaxed text-zinc-400">
                    {current.summary}
                </p>

                <div className="mt-6 border-y border-white/[0.08]">
                    <div className="flex items-center justify-between gap-2 border-b border-white/[0.08] py-2.5 font-mono text-xs text-zinc-500">
                        <span className="truncate">{current.filename}</span>
                        <span className="shrink-0">
                            <span className="text-rose-400">
                                -{current.removed.length}
                            </span>{" "}
                            <span className="text-accent">
                                +{current.added.length}
                            </span>
                        </span>
                    </div>

                    <div className="grid divide-y divide-white/[0.08] md:grid-cols-2 md:divide-x md:divide-y-0">
                        <div className="py-5 font-mono text-xs md:pr-6 sm:text-sm">
                            <div className="mb-3 text-[11px] text-zinc-500">
                                --- 2025
                            </div>
                            <ul className="space-y-2">
                                {current.removed.map((line, i) => (
                                    <li
                                        key={line}
                                        className="flex gap-3 text-zinc-500"
                                    >
                                        <span className="select-none text-zinc-700">
                                            0{i + 1}
                                        </span>
                                        <span className="select-none text-rose-400/80">
                                            -
                                        </span>
                                        <span>{line}</span>
                                    </li>
                                ))}
                            </ul>
                        </div>

                        <div className="py-5 font-mono text-xs md:pl-6 sm:text-sm">
                            <div className="mb-3 text-[11px] text-zinc-400">
                                +++ 2026
                            </div>
                            <ul className="space-y-2">
                                {current.added.map((line, i) => (
                                    <li
                                        key={line}
                                        className="flex gap-3 text-zinc-200"
                                    >
                                        <span className="select-none text-zinc-700">
                                            0{i + 1}
                                        </span>
                                        <span className="select-none text-accent">
                                            +
                                        </span>
                                        <span>{line}</span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    </div>
                </div>

                <div className="mt-6 flex flex-wrap gap-x-8 gap-y-2 font-mono text-xs text-zinc-500">
                    <span>
                        Stars:{" "}
                        <span className="text-zinc-200">
                            {REWIND_FALLBACK_STATS.stars2025} → {stars}
                        </span>{" "}
                        <span className="text-accent">(+{starDeltaPct}%)</span>
                    </span>
                    <span>
                        Forks:{" "}
                        <span className="text-zinc-200">
                            {REWIND_FALLBACK_STATS.forks2025} → {forks}
                        </span>{" "}
                        <span className="text-accent">(+{forkDeltaPct}%)</span>
                    </span>
                    <span>
                        Releases:{" "}
                        <span className="text-zinc-200">
                            472 → {REWIND_FALLBACK_STATS.releasesTotal2026}
                        </span>{" "}
                        <span className="text-accent">(+44%)</span>
                    </span>
                </div>
            </div>
        </section>
    );
}
