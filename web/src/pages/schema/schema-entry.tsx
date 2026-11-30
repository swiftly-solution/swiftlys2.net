import { useParams } from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { ClassDetail } from "@/components/schema/class-detail";
import { EnumDetail } from "@/components/schema/enum-detail";
import { NotFound } from "@/components/not-found";
import { api, nullIfNotFound } from "@/lib/api";

export default function SchemaEntryPage() {
    const { game: gameId = "", project = "", name = "" } = useParams();
    const { data } = useSuspenseQuery({
        queryKey: ["schema", "entry", gameId, project, name],
        queryFn: () =>
            api
                .getApiSchemaEntry({ game: gameId, project, name })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound),
    });

    if (!data) return <NotFound />;
    if (data.kind === "class") {
        return <ClassDetail data={data} gameId={gameId} />;
    }
    return <EnumDetail data={data} gameId={gameId} />;
}
