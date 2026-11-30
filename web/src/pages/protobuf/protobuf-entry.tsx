import { useParams } from "react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { MessageDetail } from "@/components/protobuf/message-detail";
import { EnumDetail } from "@/components/protobuf/enum-detail";
import { NotFound } from "@/components/not-found";
import { api, nullIfNotFound } from "@/lib/api";

export default function ProtobufEntryPage() {
    const { game: gameId = "", file = "", name = "" } = useParams();
    const { data } = useSuspenseQuery({
        queryKey: ["protobuf", "entry", gameId, file, name],
        queryFn: () =>
            api
                .getApiProtobufEntry({ game: gameId, file, name })
                .then((r) => r.body ?? null)
                .catch(nullIfNotFound),
    });

    if (!data) return <NotFound />;
    if (data.kind === "message") {
        return <MessageDetail data={data} gameId={gameId} />;
    }
    return <EnumDetail data={data} gameId={gameId} />;
}
