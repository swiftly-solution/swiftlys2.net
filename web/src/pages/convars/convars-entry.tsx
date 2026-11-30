import { useParams } from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { ConvarDetail } from "@/components/convars/convar-detail";
import { ConcommandDetail } from "@/components/convars/concommand-detail";
import { NotFound } from "@/components/not-found";
import { api, nullIfNotFound } from "@/lib/api";

export default function ConvarsEntryPage() {
    const { game: gameId = "", module = "", name = "" } = useParams();
    const { data } = useSuspenseQuery({
        queryKey: ["convars", "entry", gameId, module, name],
        queryFn: () =>
            api
                .getApiConvarsEntry({ game: gameId, module, name })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound),
    });

    if (!data) return <NotFound />;
    if (data.kind === "convar") {
        return <ConvarDetail data={data} gameId={gameId} />;
    }
    return <ConcommandDetail data={data} gameId={gameId} />;
}
