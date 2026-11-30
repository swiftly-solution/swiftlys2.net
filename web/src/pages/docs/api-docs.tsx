import { Suspense } from "react";
import { Navigate, useParams } from "react-router";
import { useQuery, useSuspenseQuery } from "@tanstack/react-query";
import { api, nullIfNotFound } from "@/lib/api";
import { apiDocsHref, parseBranchSlug } from "@/lib/api-docs/tree";
import type { ApiBranch } from "@/lib/api-docs/types";
import { ApiDocsSidebar } from "@/components/api-docs/api-docs-sidebar";
import { ApiDocsOverview } from "@/components/api-docs/overview";
import { HighlightContext } from "@/components/api-docs/highlighted-code";
import { TypePage } from "@/components/api-docs/type-page";
import { PrevNext } from "@/components/api-docs/prev-next";
import { GridBackdrop } from "@/components/grid-backdrop";
import { NotFound } from "@/components/not-found";
import { Unavailable } from "@/components/error-boundary";

function useNav(branch: ApiBranch) {
    return useQuery({
        queryKey: ["api-docs", "nav", branch],
        queryFn: async () =>
            (await api.getApiApiDocsNav({ branch })).body?.categories ?? [],
    });
}

function Overview({ branch }: { branch: ApiBranch }) {
    const { data, isError } = useNav(branch);
    if (isError)
        return (
            <Unavailable>
                API docs are temporarily unavailable - try again shortly.
            </Unavailable>
        );
    return data ? <ApiDocsOverview branch={branch} categories={data} /> : null;
}

function Type({
    branch,
    categorySlug,
    typeSlug,
}: {
    branch: ApiBranch;
    categorySlug: string;
    typeSlug: string;
}) {
    const { data } = useSuspenseQuery({
        queryKey: ["api-docs", "type", branch, categorySlug, typeSlug],
        queryFn: () =>
            api
                .getApiApiDocsType({
                    branch,
                    category: categorySlug,
                    type: typeSlug,
                })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound)
                .catch(() => "unavailable" as const),
    });
    if (data === "unavailable") {
        return (
            <Unavailable>
                API docs are temporarily unavailable - try again shortly.
            </Unavailable>
        );
    }
    if (!data?.type) return <NotFound />;

    return (
        <HighlightContext.Provider value={data.highlights}>
            <TypePage
                category={{
                    category: data.category,
                    namespace: data.namespace,
                }}
                type={data.type}
                branch={branch}
                uidIndex={new Map(Object.entries(data.links))}
                schemaIndex={new Map(Object.entries(data.schemaProjects))}
            />
            <PrevNext
                branch={branch}
                flat={data.neighbors}
                categorySlug={categorySlug}
                typeSlug={typeSlug}
            />
        </HighlightContext.Provider>
    );
}

export default function ApiDocsPage() {
    const slug = (useParams()["*"] ?? "").split("/").filter(Boolean);
    const { branch, rest, legacy } = parseBranchSlug(slug);
    const { data: categories = [] } = useNav(branch);

    if (legacy) return <Navigate to={apiDocsHref(branch, ...rest)} replace />;

    return (
        <div className="relative flex-1 px-6 pb-16 pt-12">
            <GridBackdrop />
            <div className="mx-auto grid max-w-[1440px] gap-8 lg:grid-cols-[340px_1fr]">
                <ApiDocsSidebar categories={categories} branch={branch} />
                <div className="min-w-0">
                    <Suspense fallback={null}>
                        {rest.length === 0 ? (
                            <Overview branch={branch} />
                        ) : rest.length === 2 ? (
                            <Type
                                branch={branch}
                                categorySlug={rest[0]}
                                typeSlug={rest[1]}
                            />
                        ) : (
                            <NotFound />
                        )}
                    </Suspense>
                </div>
            </div>
        </div>
    );
}
