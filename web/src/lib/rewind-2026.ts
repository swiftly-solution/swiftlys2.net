import type { Release } from "@/lib/sdk";

export const REWIND_YEAR = 2026;

export const REWIND_FALLBACK_STATS = {
    commits2026: 424,
    mergedPRs2026: 112,
    releasesTotal2026: 681,
    releasesStable2026: 40,
    releasesBeta2026: 641,
    stars: 128,
    forks: 41,
    stars2025: 45,
    forks2025: 17,
    activeRepos2026: 17,
    newRepos2026: 7,
    firstStable2026: "v1.1.1",
    lastStable2026: "v1.6.1",
};

// Update these with your exact 2026 Discord & plugin ecosystem numbers
export const REWIND_COMMUNITY = {
    discordMembers: 1000,
    discordMessages: 25000,
    pluginsPublished: 120,
    discordUrl: "https://swiftlys2.net/discord",
};

export interface RewindChapter {
    id: string;
    num: string;
    label: string;
}

export const REWIND_CHAPTERS: RewindChapter[] = [
    { id: "pulse", num: "01", label: "PATCHES" },
    { id: "stack", num: "02", label: "LOADOUT" },
    { id: "diff", num: "03", label: "BUFFS" },
    { id: "repos", num: "04", label: "REPOS" },
    { id: "manifest", num: "05", label: "GG 2026" },
];

export interface MonthCadence {
    monthIndex: number;
    label: string;
    total: number;
    stable: number;
    beta: number;
    highlights: string[];
}

const MONTH_LABELS = [
    "Jan",
    "Feb",
    "Mar",
    "Apr",
    "May",
    "Jun",
    "Jul",
    "Aug",
    "Sep",
    "Oct",
    "Nov",
    "Dec",
];

const FALLBACK_MONTHLY: Omit<MonthCadence, "monthIndex" | "label">[] = [
    { total: 48, stable: 4, beta: 44, highlights: ["v1.1.1", "v1.1.4"] },
    { total: 52, stable: 2, beta: 50, highlights: ["v1.2.0"] },
    { total: 46, stable: 2, beta: 44, highlights: ["v1.2.2"] },
    { total: 64, stable: 4, beta: 60, highlights: ["v1.2.3", "v1.3.0 (AG2)"] },
    { total: 58, stable: 4, beta: 54, highlights: ["v1.3.5"] },
    { total: 62, stable: 4, beta: 58, highlights: ["v1.4.0 (GameHooks)"] },
    { total: 54, stable: 3, beta: 51, highlights: ["v1.4.6"] },
    { total: 59, stable: 3, beta: 56, highlights: ["swiftlys2.net launch"] },
    { total: 61, stable: 4, beta: 57, highlights: ["MCP Server", "Search V2"] },
    { total: 66, stable: 4, beta: 62, highlights: ["v1.5.0 (Menus + C++ SDK)"] },
    { total: 55, stable: 3, beta: 52, highlights: ["coreclr-tracer", "devtools"] },
    { total: 56, stable: 3, beta: 53, highlights: ["v1.6.0", "v1.6.1"] },
];

export function buildMonthlyCadence(releases: Release[]): MonthCadence[] {
    const prefix = `${REWIND_YEAR}-`;
    const inYear = releases.filter((r) => r.publishedAt?.startsWith(prefix));
    if (inYear.length < 20) {
        return MONTH_LABELS.map((label, i) => ({
            monthIndex: i,
            label,
            ...FALLBACK_MONTHLY[i],
        }));
    }

    const buckets: MonthCadence[] = MONTH_LABELS.map((label, i) => ({
        monthIndex: i,
        label,
        total: 0,
        stable: 0,
        beta: 0,
        highlights: [],
    }));

    for (const r of inYear) {
        const m = Number(r.publishedAt!.slice(5, 7)) - 1;
        if (m < 0 || m > 11) continue;
        const b = buckets[m];
        b.total += 1;
        if (r.prerelease) {
            b.beta += 1;
        } else {
            b.stable += 1;
            if (b.highlights.length < 3) b.highlights.push(r.tag);
        }
    }

    return buckets;
}

export interface StackLayer {
    id: string;
    layerCode: string;
    shortTitle: string;
    date: string;
    title: string;
    summary: string;
    tags: string[];
    svgLabel: string;
    svgSub: string;
}

export const STACK_LAYERS: StackLayer[] = [
    {
        id: "platform-mcp",
        layerCode: "L4 // SITE & AI",
        shortTitle: "swiftlys2.net & MCP",
        date: "Aug – Dec 2026",
        title: "New swiftlys2.net, 6 CS2 Viewers & AI MCP",
        summary:
            "Ditched the old docs site for swiftlys2.net — browse live CS2 Schemas, Entities, ConVars, GameEvents, Protobufs, and Panorama with patch diffs, plus an MCP server so your AI coding buddy can look up real CS2 data.",
        tags: ["Go / Minato", "6 CS2 Viewers", "MCP Server", "Search V2"],
        svgLabel: "swiftlys2.net + MCP",
        svgSub: "Docs · Viewers · AI Lookup",
    },
    {
        id: "managed-csharp",
        layerCode: "L3 // C# PLUGINS",
        shortTitle: "C# Core & New Menus",
        date: "Jan – Oct 2026 · v1.1 → v1.5",
        title: "New Menu System, String Tables & Traces",
        summary:
            "Packed C# plugin dev with new gear all year: a brand-new Menu System (v1.5.0), reworked Traces API, String Tables, Datamap dumps, shared interfaces, and auto-generated comments in .jsonc/.toml configs.",
        tags: ["v1.5.0 Menus", "Traces API", "String Tables", "Config Comments"],
        svgLabel: "C# Plugin Layer",
        svgSub: "Plugins · Menus · Traces · Configs",
    },
    {
        id: "profiler-tracer",
        layerCode: "L2 // FPS & PROFILING",
        shortTitle: "CoreCLR Tracer & DevTools",
        date: "Nov – Dec 2026 · v1.5.5 → v1.6.1",
        title: "CoreCLR Tracer, DevTools & Zero-Lag Sprint",
        summary:
            "Rebuilt the profiler on coreclr-tracer, dropped DevTools, and closed the year with a December speedrun on performance: zero-alloc hashing and menu frames, lock-free GameEvents, and off-thread logging so server ticks stay smooth.",
        tags: ["coreclr-tracer", "devtools", "Zero-Alloc", "Lock-Free"],
        svgLabel: "CoreCLR Tracer",
        svgSub: "Profiling · DevTools · Smooth Ticks",
    },
    {
        id: "native-interop",
        layerCode: "L1 // HOOKS & C++",
        shortTitle: "GameHooks & C++ SDK",
        date: "Jun – Oct 2026 · v1.4 → v1.5",
        title: "GameHooks & Native C++ Extensions",
        summary:
            "Dropped GameHooks (v1.4.0) so you can hook CS2 functions cleanly from C#, plus native C++ Extensions via swiftlys2-extension-sdk (v1.5.0) when you need raw C++ speed.",
        tags: ["GameHooks", "C++ Extensions", "swiftlys2-extension-sdk"],
        svgLabel: "GameHooks & C++ SDK",
        svgSub: "Clean Hooks · Native Extensions",
    },
    {
        id: "source2-engine",
        layerCode: "L0 // CS2 ENGINE",
        shortTitle: "AG2 & Auto Sync",
        date: "Apr – Dec 2026 · v1.3.0+",
        title: "AnimGraph2 (AG2) & Auto CS2 Update Sync",
        summary:
            "Got servers through Valve's massive AnimGraph2 (AG2) update in v1.3.0 and kept offsets, schemas, and gamedata up to date all year with SwiftlyChan auto-syncing across 40 stable patches.",
        tags: ["AG2 Ready", "40 Stable Patches", "SwiftlyChan"],
        svgLabel: "CS2 / Source 2 Engine",
        svgSub: "AG2 · Schemas · Gamedata Sync",
    },
];

export interface DiffTab {
    id: string;
    label: string;
    filename: string;
    summary: string;
    removed: string[];
    added: string[];
}

export const DIFF_TABS: DiffTab[] = [
    {
        id: "kura-rewrite",
        label: "Kura / Minato Rewrite",
        filename: "swiftlys2.net // architecture.diff",
        summary:
            "Rewrote swiftlys2.net from Next.js into a single Go (Minato) binary serving REST, gRPC-web, MCP, and an embedded React 19 + Vite SPA.",
        removed: [
            "Next.js SSR runtime + separate API routes",
            "NDJSON streaming & manual fetch wrappers",
            "Static docs site without live CS2 viewers",
        ],
        added: [
            "Single Go binary (minato) + embedded Vite SPA",
            "Typed gRPC-web SDK generated from api.proto",
            "In-memory CS2 dump cache with SHA revalidation",
            "Built-in Streamable HTTP MCP server at /api/mcp",
        ],
    },
    {
        id: "perf-sprint",
        label: "Dec Zero-Alloc Sprint",
        filename: "swiftlys2 // v1.5.8...v1.6.1.diff",
        summary:
            "December's v1.5.8–v1.6.1 sprint eliminated hot-path allocations and locks across menus, events, permissions, hashing, and logging.",
        removed: [
            "Per-frame string allocations in menu rendering",
            "Contended locks on GameEvent key resolution",
            "Synchronous console writes on the game thread",
            "Repeated permission lookups per check",
        ],
        added: [
            "Allocation-free MenuFrameComposer",
            "Lock-free GameEvent key resolution",
            "Zero-alloc ASCII MurmurHash2 hashing",
            "Cached permission resolution + background SwiftlyLogger",
        ],
    },
    {
        id: "dx-leap",
        label: "GameHooks & Menus",
        filename: "swiftlys2 // plugin-dx.diff",
        summary:
            "Cleaner native hooking, richer in-game menus, and self-documenting configs shipped across v1.4.0 and v1.5.0.",
        removed: [
            "Boilerplate raw native signature hooking",
            "Rigid legacy menu layouts",
            "Undocumented generated JSON/TOML configs",
        ],
        added: [
            "Managed GameHooks API (v1.4.0)",
            "Ground-up New Menu System (v1.5.0)",
            "Native C++ Extensions via swiftlys2-extension-sdk",
            "Auto [Description] comments in .jsonc & .toml configs",
        ],
    },
];

export type RepoCategory = "All" | "Core" | "Native/C++" | "Platform/AI";

export interface NewRepo2026 {
    name: string;
    category: Exclude<RepoCategory, "All">;
    language: string;
    month: string;
    description: string;
    role: string;
    url: string;
}

export const NEW_REPOS_2026: NewRepo2026[] = [
    {
        name: "codegen",
        category: "Core",
        language: "C#",
        month: "Jan 2026",
        description:
            "Automated code generator for SwiftlyS2 natives, schemas, and managed bindings.",
        role: "Keeps C# bindings synchronized with CS2 engine updates with minimal manual work.",
        url: "https://github.com/swiftly-solution/codegen",
    },
    {
        name: "swiftlys2.net",
        category: "Platform/AI",
        language: "Go / TypeScript",
        month: "Aug 2026",
        description:
            "Next-gen documentation hub, 6 interactive CS2 data viewers, and built-in MCP server.",
        role: "Single-binary developer portal serving docs, diffs, and AI tooling.",
        url: "https://github.com/swiftly-solution/swiftlys2.net",
    },
    {
        name: "swiftlys2.net-docs",
        category: "Platform/AI",
        language: "MDX / C#",
        month: "Sep 2026",
        description:
            "Open-source MDX documentation and generated API reference powering swiftlys2.net.",
        role: "Decoupled content repo hot-reloaded in memory by the Go server on commit changes.",
        url: "https://github.com/swiftly-solution/swiftlys2.net-docs",
    },
    {
        name: "discord-bot",
        category: "Platform/AI",
        language: "Go",
        month: "Sep 2026",
        description: "Official SwiftlyS2 Discord community bot.",
        role: "Automates community support, release notifications, and server workflows.",
        url: "https://github.com/swiftly-solution/discord-bot",
    },
    {
        name: "swiftlys2-extension-sdk",
        category: "Native/C++",
        language: "C++",
        month: "Oct 2026",
        description:
            "Native C++ SDK for building high-performance SwiftlyS2 extensions.",
        role: "Unlocks direct C++ engine extensions alongside managed C# plugins.",
        url: "https://github.com/swiftly-solution/swiftlys2-extension-sdk",
    },
    {
        name: "coreclr-tracer",
        category: "Native/C++",
        language: "C++",
        month: "Nov 2026",
        description:
            "Next-generation .NET CoreCLR tracer for deep plugin profiling.",
        role: "Powers low-overhead CPU and allocation profiling for CS2 server plugins.",
        url: "https://github.com/swiftly-solution/coreclr-tracer",
    },
    {
        name: "devtools",
        category: "Platform/AI",
        language: "TypeScript",
        month: "Nov 2026",
        description: "Web-based SwiftlyS2 developer tooling suite.",
        role: "Companion browser tools at devtools.swiftlys2.net for inspecting and debugging.",
        url: "https://github.com/swiftly-solution/devtools",
    },
];
