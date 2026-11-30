import { Suspense } from "react";
import { Outlet } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { DocsSidebar } from "@/components/docs/docs-sidebar";
import { GridBackdrop } from "@/components/grid-backdrop";
import { api } from "@/lib/api";

export default function DocsLayout() {
    const { data: navItems = [] } = useQuery({
        queryKey: ["docs", "nav"],
        queryFn: async () => (await api.getApiDocsNav({})).body?.items ?? [],
    });

    return (
        <div className="relative flex-1 px-6 pb-16 pt-12">
            <GridBackdrop />
            <div className="mx-auto grid max-w-[1350px] gap-8 lg:grid-cols-[260px_1fr]">
                <DocsSidebar items={navItems} />
                <div className="min-w-0">
                    <Suspense fallback={null}>
                        <Outlet />
                    </Suspense>
                </div>
            </div>
        </div>
    );
}
