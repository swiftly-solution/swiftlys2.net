import type { Commit, Release } from "@/lib/sdk";

export type { Changes, Commit } from "@/lib/sdk";
export type FullRelease = Release;

export function previousStable(
    releases: FullRelease[],
    tag: string,
): FullRelease | undefined {
    const i = releases.findIndex((r) => r.tag === tag);
    return releases.slice(i + 1).find((r) => !r.prerelease);
}

export function diffBase(
    releases: FullRelease[],
    release: FullRelease,
): FullRelease | undefined {
    return release.prerelease
        ? releases[releases.findIndex((r) => r.tag === release.tag) + 1]
        : previousStable(releases, release.tag);
}

export function cycleBetas(
    releases: FullRelease[],
    stable: FullRelease,
): FullRelease[] {
    const i = releases.findIndex((r) => r.tag === stable.tag);
    const rest = releases.slice(i + 1);
    const end = rest.findIndex((r) => !r.prerelease);
    return (end === -1 ? rest : rest.slice(0, end)).filter((r) => r.prerelease);
}

export type GroupId = "breaking" | "feat" | "fix" | "docs" | "other";

export const GROUPS: { id: GroupId; label: string; open: boolean }[] = [
    { id: "breaking", label: "Breaking", open: true },
    { id: "feat", label: "Features", open: true },
    { id: "fix", label: "Fixes", open: true },
    { id: "docs", label: "Docs", open: false },
    { id: "other", label: "Other", open: false },
];

export type ParsedCommit = Commit & {
    group: GroupId;
    scope?: string;
    title: string;
};

const CONVENTIONAL = /^(\w+)(?:\(([^)]+)\))?(!)?:\s*(.+)$/;

export function parseCommit(commit: Commit): ParsedCommit {
    const m = CONVENTIONAL.exec(commit.message);
    if (!m) {
        return {
            ...commit,
            group: "other",
            scope: undefined,
            title: commit.message,
        };
    }
    const [, type, scope, bang, title] = m;
    const group: GroupId = bang
        ? "breaking"
        : type === "feat"
          ? "feat"
          : type === "fix"
            ? "fix"
            : type === "docs"
              ? "docs"
              : "other";
    return { ...commit, group, scope, title };
}

export function groupChanges(commits: Commit[]) {
    const parsed = commits
        .filter((c) => !c.message.startsWith("Merge "))
        .map(parseCommit);
    return GROUPS.map((g) => ({
        ...g,
        commits: parsed.filter((c) => c.group === g.id),
    })).filter((g) => g.commits.length > 0);
}
