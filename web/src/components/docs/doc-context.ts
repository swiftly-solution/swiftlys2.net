import { createContext, useContext } from "react";
import type { DocRef, DownloadLink } from "@/lib/sdk";

export type DocData = {
    codeBlocks: string[];
    refs: Record<string, DocRef>;
    downloads: Record<string, DownloadLink>;
};

export const DocContext = createContext<DocData>({
    codeBlocks: [],
    refs: {},
    downloads: {},
});

export const useDocData = () => useContext(DocContext);

export function refKey(
    kind: string,
    name: string,
    member?: string,
    game?: string,
): string {
    return `${kind}|${name}|${member ?? ""}|${game ?? ""}`;
}

export const downloadKey = (version: string, os: string) => `${version}|${os}`;
