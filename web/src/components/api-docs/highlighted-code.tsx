import { createContext, useContext } from "react";

export const HighlightContext = createContext<Record<string, string>>({});

const BOX = "overflow-x-auto rounded-xl border border-white/10 bg-zinc-950 p-4 font-mono text-sm [&_pre]:m-0 [&_pre]:bg-transparent [&_pre]:p-0";

export function HighlightedCode({ code, className }: { code: string; className?: string }) {
    const html = useContext(HighlightContext)[code];
    return (
        <div className={`${BOX} ${className ?? ""}`}>
            <pre className="text-zinc-300">
                {html ? <code dangerouslySetInnerHTML={{ __html: html }} /> : <code>{code}</code>}
            </pre>
        </div>
    );
}
