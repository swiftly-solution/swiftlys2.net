import { useParams } from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { EntityDetail } from "@/components/entities/entity-detail";
import { NotFound } from "@/components/not-found";
import { api, nullIfNotFound } from "@/lib/api";

export default function EntityEntryPage() {
    const { game: gameId = "", className = "" } = useParams();
    const { data } = useSuspenseQuery({
        queryKey: ["entities", "entry", gameId, className],
        queryFn: () =>
            api
                .getApiEntitiesEntry({ game: gameId, className })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound),
    });

    if (!data) return <NotFound />;
    return <EntityDetail data={data} gameId={gameId} />;
}
