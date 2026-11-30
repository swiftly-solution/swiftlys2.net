import { Suspense } from "react";
import * as runtime from "react/jsx-runtime";
import { useSuspenseQuery } from "@tanstack/react-query";
import rehypeSlug from "rehype-slug";
import remarkGfm from "remark-gfm";
import { api, nullIfNotFound } from "@/lib/api";
import { extractOutline } from "@/lib/docs/outline";
import { mdxComponents } from "@/components/docs/mdx-components";
import { DocContext } from "@/components/docs/doc-context";
import { Toc } from "@/components/docs/toc";
import { NotFound } from "@/components/not-found";
import { Unavailable } from "@/components/error-boundary";

async function loadPage(slug: string) {
    const [page, { evaluate }] = await Promise.all([
        api
            .getApiDocsPage({ slug })
            .then((r) => r.body ?? null)
            .catch(nullIfNotFound),
        import("@mdx-js/mdx"),
    ]);
    if (!page) return null;
    const { default: Content } = await evaluate(page.content, {
        ...runtime,
        remarkPlugins: [remarkGfm],
        rehypePlugins: [rehypeSlug],
    });
    return {
        title: page.title,
        Content,
        outline: extractOutline(page.content),
        data: {
            codeBlocks: page.codeBlocks,
            refs: page.refs,
            downloads: page.downloads,
        },
    };
}

export function DocPage({ slugParts }: { slugParts: string[] }) {
    const slug = slugParts.join("/");
    const { data } = useSuspenseQuery({
        queryKey: ["docs", "page", slug],
        queryFn: () => loadPage(slug).catch(() => "unavailable" as const),
        structuralSharing: false,
    });

    if (data === "unavailable") {
        return (
            <Unavailable>
                Docs are temporarily unavailable - try again shortly.
            </Unavailable>
        );
    }
    if (!data) return <NotFound />;
    const { title, Content, outline } = data;

    return (
        <DocContext.Provider value={data.data}>
            <div className="grid gap-8 xl:grid-cols-[minmax(0,48rem)_1fr_280px]">
                <article className="min-w-0 xl:col-start-1">
                    {title && (
                        <h1 className="font-mono text-3xl font-bold text-white">
                            {title}
                        </h1>
                    )}
                    <div className="mt-4">
                        <Suspense fallback={null}>
                            <Content components={mdxComponents} />
                        </Suspense>
                    </div>
                </article>
                <div className="hidden xl:col-start-3 xl:block">
                    <Toc items={outline} />
                </div>
            </div>
        </DocContext.Provider>
    );
}
