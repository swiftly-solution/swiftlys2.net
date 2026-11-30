import type { Release, ReleaseAsset } from "@/lib/sdk";

export type {
    Contributor,
    LanguageShare,
    Release,
    ReleaseAsset,
    RepoStats,
} from "@/lib/sdk";

export const REPO_URL = "https://github.com/swiftly-solution/swiftlys2";

export function timeAgo(dateString?: string | null): string {
    if (!dateString) return "-";
    const diffMs = Date.now() - new Date(dateString).getTime();
    const minutes = Math.floor(diffMs / 60000);
    if (minutes < 60) return `${Math.max(minutes, 1)}m ago`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours}h ago`;
    const days = Math.floor(hours / 24);
    return `${days}d ago`;
}

export function formatTimestamp(dateString?: string | null): string {
    if (!dateString) return "-";
    const d = new Date(dateString);
    const pad = (n: number) => String(n).padStart(2, "0");
    return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())} ${pad(
        d.getUTCHours(),
    )}:${pad(d.getUTCMinutes())}:${pad(d.getUTCSeconds())}`;
}

export type DownloadVariant =
    | "latest-stable"
    | "latest-beta"
    | "latest-runtimes-stable"
    | "latest-runtimes-beta";

export function findAsset(
    assets: ReleaseAsset[],
    os: "windows" | "linux",
    wantRuntimes: boolean,
): ReleaseAsset | undefined {
    return assets.find((a) => {
        if (!a.name.startsWith(`swiftlys2-${os}-`)) return false;
        if (a.name.includes("-pdb")) return false;
        const hasRuntimes = a.name.includes("-with-runtimes");
        return wantRuntimes ? hasRuntimes : !hasRuntimes;
    });
}
