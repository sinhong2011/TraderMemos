import { apiFetch, qs } from "./client";

export interface CrowdDay {
  /** YYYY-MM-DD, UTC */
  date: string;
  /** null when there were too few posts, which is not zero */
  mentions: number | null;
  /** 0 very bearish, 100 very bullish */
  sentiment: number | null;
}

export interface Crowd {
  /** false when the server has no AssetFeed key */
  configured: boolean;
  days: CrowdDay[];
  message: string;
}

export const crowdApi = {
  get: (params: { symbol: string; instrument_type: string }) =>
    apiFetch<Crowd>(`/crowd${qs(params)}`),
};
