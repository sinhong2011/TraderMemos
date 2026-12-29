import { useQuery } from "@tanstack/react-query";
import { crowdApi } from "../api/crowd";

/** Daily mentions and sentiment for a symbol. The server keeps answers for an hour. */
export function useCrowd(symbol: string, instrumentType: string) {
  return useQuery({
    queryKey: ["crowd", symbol, instrumentType],
    queryFn: () => crowdApi.get({ symbol, instrument_type: instrumentType }),
    staleTime: 15 * 60_000,
    retry: false,
    refetchOnWindowFocus: false,
  });
}
