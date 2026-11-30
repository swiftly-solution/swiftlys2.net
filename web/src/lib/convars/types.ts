import type { ConCommand, ConVar } from "@/lib/sdk";

export type {
    ConVar,
    ConCommand,
    ConvarEntry as ConvarsEntryResponse,
} from "@/lib/sdk";

export type ConvarsFacets = { modules: string[]; flags: string[] };

export type ConvarsKind = "convar" | "concommand";

export type ConVarAttributes = Pick<
    NonNullable<ConVar["attributes"]>,
    "has_callback" | "has_default" | "has_max" | "has_min"
>;
export type ConCommandAttributes = Pick<
    NonNullable<ConCommand["attributes"]>,
    "has_callback" | "has_completion_callback"
>;
