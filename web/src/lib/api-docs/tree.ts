import type { ApiBranch } from "@/lib/api-docs/types";

export type {
    ApiNavType,
    ApiNavCategory,
    FlatEntry,
    TypeLink as UidIndexEntry,
} from "@/lib/sdk";

export const API_BRANCHES: readonly ApiBranch[] = ["stable", "beta"];

export function isApiBranch(value: string | undefined): value is ApiBranch {
    return value === "stable" || value === "beta";
}

export function apiDocsPrefix(branch: ApiBranch): string {
    return `/api-docs/${branch}`;
}

export function apiDocsHref(branch: ApiBranch, ...segments: string[]): string {
    return [apiDocsPrefix(branch), ...segments.filter(Boolean)].join("/");
}

export type ParsedBranchSlug = {
    branch: ApiBranch;
    rest: string[];
    legacy: boolean;
};

export function parseBranchSlug(slug: string[] | undefined): ParsedBranchSlug {
    const parts = slug ?? [];
    if (isApiBranch(parts[0])) {
        return { branch: parts[0], rest: parts.slice(1), legacy: false };
    }
    return { branch: "stable", rest: parts, legacy: true };
}

export function slugify(name: string): string {
    const withoutGenericMarker = name.replace(/`(\d+)/g, "-$1");
    return withoutGenericMarker
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-+|-+$/g, "");
}

