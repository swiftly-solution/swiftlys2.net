import { useEffect, useState } from "react";
import { REWIND_CHAPTERS } from "@/lib/rewind-2026";

export function TelemetryRail() {
    const [activeId, setActiveId] = useState(REWIND_CHAPTERS[0].id);
    const [progress, setProgress] = useState(0);

    useEffect(() => {
        const onScroll = () => {
            const doc = document.documentElement;
            const max = doc.scrollHeight - window.innerHeight;
            setProgress(
                max > 0 ? Math.min(1, Math.max(0, window.scrollY / max)) : 0,
            );
        };
        onScroll();
        window.addEventListener("scroll", onScroll, { passive: true });
        return () => window.removeEventListener("scroll", onScroll);
    }, []);

    useEffect(() => {
        const elements = REWIND_CHAPTERS.map((c) =>
            document.getElementById(c.id),
        ).filter((el): el is HTMLElement => Boolean(el));
        if (elements.length === 0) return;

        const observer = new IntersectionObserver(
            (entries) => {
                const visible = entries
                    .filter((e) => e.isIntersecting)
                    .sort((a, b) => b.intersectionRatio - a.intersectionRatio);
                if (visible[0]?.target.id) {
                    setActiveId(visible[0].target.id);
                }
            },
            { rootMargin: "-25% 0px -55% 0px", threshold: [0, 0.25, 0.5] },
        );

        for (const el of elements) observer.observe(el);
        return () => observer.disconnect();
    }, []);

    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if (
                e.metaKey ||
                e.ctrlKey ||
                e.altKey ||
                e.target instanceof HTMLInputElement ||
                e.target instanceof HTMLTextAreaElement
            ) {
                return;
            }
            const idx = Number(e.key) - 1;
            if (idx >= 0 && idx < REWIND_CHAPTERS.length) {
                document
                    .getElementById(REWIND_CHAPTERS[idx].id)
                    ?.scrollIntoView({ behavior: "smooth" });
            }
        };
        window.addEventListener("keydown", onKeyDown);
        return () => window.removeEventListener("keydown", onKeyDown);
    }, []);

    return (
        <nav
            aria-label="Rewind sections"
            className="sticky top-14 z-40 border-b border-white/[0.08] bg-[#08090a]/90 backdrop-blur-md"
        >
            <div className="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 sm:px-6">
                <div className="flex items-center gap-4 overflow-x-auto font-mono text-xs sm:gap-6">
                    {REWIND_CHAPTERS.map((ch) => {
                        const active = ch.id === activeId;
                        return (
                            <button
                                key={ch.id}
                                type="button"
                                onClick={() =>
                                    document
                                        .getElementById(ch.id)
                                        ?.scrollIntoView({ behavior: "smooth" })
                                }
                                className={`shrink-0 cursor-pointer border-b-2 py-3 transition-colors ${
                                    active
                                        ? "border-accent text-white"
                                        : "border-transparent text-zinc-500 hover:text-zinc-200"
                                }`}
                            >
                                {ch.label.toLowerCase()}
                            </button>
                        );
                    })}
                </div>
                <span className="hidden shrink-0 font-mono text-[11px] text-zinc-600 sm:inline">
                    1–5 to jump
                </span>
            </div>
            <div className="h-px w-full bg-transparent">
                <div
                    className="h-px bg-accent transition-[width] duration-150"
                    style={{ width: `${Math.round(progress * 100)}%` }}
                />
            </div>
        </nav>
    );
}
