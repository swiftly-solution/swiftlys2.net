import { QueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { Client, GrpcError } from "@/lib/sdk";

export const api = new Client().app;

export const queryClient = new QueryClient({
    defaultOptions: {
        queries: { staleTime: 60_000, retry: 1, refetchOnWindowFocus: false },
    },
});

export function useAllReleases() {
    return useSuspenseQuery({
        queryKey: ["releases"],
        queryFn: async () =>
            (await api.listAllReleases({})).body?.releases ?? [],
    }).data;
}

export function useChanges(base?: string, head?: string) {
    return useSuspenseQuery({
        queryKey: ["compare", base, head],
        queryFn: async () =>
            base && head
                ? ((
                      await api
                          .getApiGithubCompare({ base, head })
                          .catch(() => null)
                  )?.body ?? null)
                : null,
    }).data;
}

export function nullIfNotFound(err: unknown): null {
    if (err instanceof GrpcError && err.code === 5) return null;
    throw err;
}
