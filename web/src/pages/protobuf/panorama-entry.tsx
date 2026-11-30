import { useParams } from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { PropertyDetail } from "@/components/panorama/property-detail";
import { NotFound } from "@/components/not-found";
import { api, nullIfNotFound } from "@/lib/api";

export default function PanoramaEntryPage() {
    const { game: gameId = "", name = "" } = useParams();
    const { data } = useSuspenseQuery({
        queryKey: ["panorama", "entry", gameId, name],
        queryFn: () =>
            api
                .getApiPanoramaEntry({ game: gameId, name })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound),
    });

    if (!data) return <NotFound />;
    return <PropertyDetail data={data} gameId={gameId} />;
}
