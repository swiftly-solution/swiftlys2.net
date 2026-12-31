import { useEffect, useState } from "react";
import { STACK_LAYERS } from "@/lib/rewind-2026";

export function StackScrolly() {
    const [activeId, setActiveId] = useState(STACK_LAYERS[0].id);

    useEffect(() => {
        const nodes = STACK_LAYERS.map((l) =>
            document.getElementById(`stack-beat-${l.id}`),
        ).filter((n): n is HTMLElement => Boolean(n));
        if (nodes.length === 0) return;

        const observer = new IntersectionObserver(
            (entries) => {
                const visible = entries
                    .filter((e) => e.isIntersecting)
                    .sort((a, b) => b.intersectionRatio - a.intersectionRatio);
                if (visible[0]?.target.id) {
                    setActiveId(
                        visible[0].target.id.replace("stack-beat-", ""),
                    );
                }
            },
            { rootMargin: "-30% 0px -45% 0px", threshold: [0.1, 0.4, 0.7] },
        );

        for (const n of nodes) observer.observe(n);
        return () => observer.disconnect();
    }, []);

    return (
        <section
            id="stack"
            className="border-t border-white/[0.08] px-4 py-20 sm:px-6 sm:py-28"
        >
            <div className="mx-auto max-w-5xl">
                <div className="grid items-start gap-12 lg:grid-cols-12">
                    {/* Sticky Left Index */}
                    <div className="lg:sticky lg:top-32 lg:col-span-4">
                        <h2 className="text-2xl font-semibold tracking-[-0.02em] text-white sm:text-3xl">
                            Under the hood
                        </h2>
                        <p className="mt-2 text-sm leading-relaxed text-zinc-500">
                            From the website down to the CS2 engine. Click any
                            layer to jump.
                        </p>

                        <div className="mt-8 border-l border-white/[0.08]">
                            {STACK_LAYERS.map((layer) => {
                                const active = layer.id === activeId;
                                return (
                                    <button
                                        key={layer.id}
                                        type="button"
                                        onClick={() => {
                                            setActiveId(layer.id);
                                            document
                                                .getElementById(
                                                    `stack-beat-${layer.id}`,
                                                )
                                                ?.scrollIntoView({
                                                    behavior: "smooth",
                                                    block: "center",
                                                });
                                        }}
                                        className={`-ml-px flex w-full cursor-pointer flex-col border-l-2 py-2.5 pl-4 text-left transition-colors ${
                                            active
                                                ? "border-accent text-white"
                                                : "border-transparent text-zinc-500 hover:text-zinc-300"
                                        }`}
                                    >
                                        <span className="font-mono text-xs font-medium">
                                            {layer.svgLabel}
                                        </span>
                                        <span className="font-mono text-[11px] text-zinc-600">
                                            {layer.svgSub}
                                        </span>
                                    </button>
                                );
                            })}
                        </div>
                    </div>

                    {/* Flat Editorial Timeline */}
                    <div className="divide-y divide-white/[0.08] lg:col-span-8">
                        {STACK_LAYERS.map((layer) => {
                            const active = layer.id === activeId;
                            return (
                                <article
                                    key={layer.id}
                                    id={`stack-beat-${layer.id}`}
                                    onClick={() => setActiveId(layer.id)}
                                    onMouseEnter={() => setActiveId(layer.id)}
                                    className="cursor-pointer py-8 first:pt-0"
                                >
                                    <div className="flex flex-wrap items-baseline justify-between gap-2 font-mono text-xs">
                                        <span
                                            className={
                                                active
                                                    ? "text-accent"
                                                    : "text-zinc-500"
                                            }
                                        >
                                            {layer.shortTitle}
                                        </span>
                                        <span className="text-zinc-600">
                                            {layer.date}
                                        </span>
                                    </div>
                                    <h3 className="mt-2 text-xl font-semibold tracking-[-0.015em] text-white sm:text-2xl">
                                        {layer.title}
                                    </h3>
                                    <p className="mt-3 text-sm leading-relaxed text-zinc-400 sm:text-base">
                                        {layer.summary}
                                    </p>
                                    <div className="mt-4 font-mono text-xs text-zinc-500">
                                        {layer.tags.join(" · ")}
                                    </div>
                                </article>
                            );
                        })}
                    </div>
                </div>
            </div>
        </section>
    );
}
