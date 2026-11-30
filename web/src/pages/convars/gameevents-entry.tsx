import { useParams } from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { EventDetail } from "@/components/gameevents/event-detail";
import { NotFound } from "@/components/not-found";
import { api, nullIfNotFound } from "@/lib/api";

export default function GameEventEntryPage() {
    const { game: gameId = "", name = "" } = useParams();
    const { data } = useSuspenseQuery({
        queryKey: ["gameevents", "entry", gameId, name],
        queryFn: () =>
            api
                .getApiGameeventsEntry({ game: gameId, name })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound),
    });

    if (!data) return <NotFound />;
    return <EventDetail data={data} gameId={gameId} />;
}
