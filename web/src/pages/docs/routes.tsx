import { lazy } from "react";
import { Route, useParams } from "react-router";

const DocsLayout = lazy(() => import("./docs-layout"));
const DocPage = lazy(() =>
    import("@/components/docs/doc-page").then((m) => ({ default: m.DocPage })),
);
const ApiDocs = lazy(() => import("./api-docs"));

function DocsSlugPage() {
    return (
        <DocPage
            slugParts={(useParams()["*"] ?? "").split("/").filter(Boolean)}
        />
    );
}

export function docsRoutes() {
    return (
        <>
            <Route path="docs" element={<DocsLayout />}>
                <Route index element={<DocPage slugParts={["_index"]} />} />
                <Route path="*" element={<DocsSlugPage />} />
            </Route>
            <Route path="api-docs/*" element={<ApiDocs />} />
        </>
    );
}
