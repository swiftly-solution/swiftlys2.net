import { useState } from "react";
import { ArrowUpRight } from "lucide-react";
import {
    NEW_REPOS_2026,
    REWIND_COMMUNITY,
    REWIND_FALLBACK_STATS,
    type RepoCategory,
} from "@/lib/rewind-2026";
import type { Contributor } from "@/lib/sdk";

const CATEGORIES: RepoCategory[] = ["All", "Core", "Native/C++", "Platform/AI"];

export function RepoExplorer({
    contributors,
}: {
    contributors: Contributor[];
}) {
    const [category, setCategory] = useState<RepoCategory>("All");
    const filtered =
        category === "All"
            ? NEW_REPOS_2026
            : NEW_REPOS_2026.filter((r) => r.category === category);

    const [selectedName, setSelectedName] = useState(NEW_REPOS_2026[0].name);
    const active =
        filtered.find((r) => r.name === selectedName) ?? filtered[0];

    return (
        <section
            id="repos"
            className="border-t border-white/[0.08] px-4 py-20 sm:px-6 sm:py-28"
        >
            <div className="mx-auto max-w-5xl space-y-16">
                <div>
                    <div className="flex flex-wrap items-baseline justify-between gap-4">
                        <div>
                            <h2 className="text-2xl font-semibold tracking-[-0.02em] text-white sm:text-3xl">
                                {REWIND_FALLBACK_STATS.newRepos2026} new repos
                            </h2>
                            <p className="mt-1 text-sm text-zinc-500">
                                Out of {REWIND_FALLBACK_STATS.activeRepos2026}{" "}
                                active repos in swiftly-solution this year.
                            </p>
                        </div>

                        <div className="flex flex-wrap gap-5 border-b border-white/[0.08] font-mono text-xs">
                            {CATEGORIES.map((cat) => (
                                <button
                                    key={cat}
                                    type="button"
                                    onClick={() => setCategory(cat)}
                                    className={`-mb-px cursor-pointer border-b-2 pb-2 transition-colors ${
                                        category === cat
                                            ? "border-accent text-white"
                                            : "border-transparent text-zinc-500 hover:text-zinc-200"
                                    }`}
                                >
                                    {cat}
                                </button>
                            ))}
                        </div>
                    </div>

                    <div className="mt-8 grid border-y border-white/[0.08] md:grid-cols-12">
                        <div className="divide-y divide-white/[0.06] border-b border-white/[0.08] md:col-span-5 md:border-b-0 md:border-r">
                            {filtered.map((repo) => {
                                const isSelected = repo.name === active?.name;
                                return (
                                    <button
                                        key={repo.name}
                                        type="button"
                                        onClick={() =>
                                            setSelectedName(repo.name)
                                        }
                                        className={`flex w-full cursor-pointer items-center justify-between gap-3 py-3 pr-4 text-left font-mono text-xs transition-colors ${
                                            isSelected
                                                ? "text-white"
                                                : "text-zinc-500 hover:text-zinc-200"
                                        }`}
                                    >
                                        <span className="flex items-center gap-2.5 truncate">
                                            <span
                                                className={`h-1.5 w-1.5 shrink-0 ${
                                                    isSelected
                                                        ? "bg-accent"
                                                        : "bg-transparent"
                                                }`}
                                            />
                                            {repo.name}
                                        </span>
                                        <span className="shrink-0 text-[11px] text-zinc-600">
                                            {repo.month}
                                        </span>
                                    </button>
                                );
                            })}
                        </div>

                        {active && (
                            <div className="flex flex-col justify-between py-6 md:col-span-7 md:pl-8">
                                <div>
                                    <div className="font-mono text-xs text-zinc-500">
                                        {active.category} · {active.language} ·{" "}
                                        {active.month}
                                    </div>
                                    <h3 className="mt-2 font-mono text-xl font-semibold text-white">
                                        swiftly-solution/{active.name}
                                    </h3>
                                    <p className="mt-3 text-sm leading-relaxed text-zinc-300 sm:text-base">
                                        {active.description}
                                    </p>
                                    <p className="mt-3 text-sm leading-relaxed text-zinc-500">
                                        {active.role}
                                    </p>
                                </div>

                                <div className="mt-6">
                                    <a
                                        href={active.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="inline-flex cursor-pointer items-center gap-1 font-mono text-xs text-accent hover:underline"
                                    >
                                        open on github
                                        <ArrowUpRight className="h-3.5 w-3.5" />
                                    </a>
                                </div>
                            </div>
                        )}
                    </div>
                </div>

                {/* Community + Contributors */}
                <div className="grid gap-10 lg:grid-cols-12">
                    <div className="grid grid-cols-3 gap-4 font-mono sm:gap-6 lg:col-span-5">
                        <div>
                            <div className="text-xs text-zinc-500">Discord</div>
                            <div className="mt-1 text-xl font-semibold text-white sm:text-2xl">
                                {REWIND_COMMUNITY.discordMembers.toLocaleString(
                                    "en-US",
                                )}
                                +
                            </div>
                        </div>
                        <div>
                            <div className="text-xs text-zinc-500">
                                Messages
                            </div>
                            <div className="mt-1 text-xl font-semibold text-white sm:text-2xl">
                                {Math.round(
                                    REWIND_COMMUNITY.discordMessages / 1000,
                                )}
                                k+
                            </div>
                        </div>
                        <div>
                            <div className="text-xs text-zinc-500">Plugins</div>
                            <div className="mt-1 text-xl font-semibold text-white sm:text-2xl">
                                {REWIND_COMMUNITY.pluginsPublished}+
                            </div>
                        </div>
                    </div>

                    {contributors.length > 0 && (
                        <div className="lg:col-span-7">
                            <div className="flex items-baseline justify-between font-mono text-xs text-zinc-500">
                                <span>
                                    {contributors.length} contributors on
                                    swiftlys2
                                </span>
                            </div>
                            <div className="mt-3 flex flex-wrap gap-2">
                                {contributors.map((c) => (
                                    <a
                                        key={c.login}
                                        href={c.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        title={`${c.login} (${c.contributions})`}
                                        className="cursor-pointer opacity-80 transition-opacity hover:opacity-100"
                                    >
                                        <img
                                            src={c.avatarUrl}
                                            alt={c.login}
                                            width={32}
                                            height={32}
                                            loading="lazy"
                                            className="h-8 w-8 rounded-full object-cover"
                                        />
                                    </a>
                                ))}
                            </div>
                        </div>
                    )}
                </div>
            </div>
        </section>
    );
}
