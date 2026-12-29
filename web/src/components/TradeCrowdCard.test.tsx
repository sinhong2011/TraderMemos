import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vite-plus/test";
import "../i18n";
import type { Crowd } from "../lib/api/crowd";
import { TradeCrowdCard } from "./TradeCrowdCard";

const crowdMock = vi.hoisted(() => ({ current: undefined as Crowd | undefined }));

vi.mock("../lib/hooks/useCrowd", () => ({
  useCrowd: () => ({ data: crowdMock.current }),
}));

// Seven days that end the day before yesterday, as the delayed data does.
const dates = Array.from({ length: 7 }, (_, i) =>
  new Date(Date.now() - (8 - i) * 86_400_000).toISOString().slice(0, 10),
);

const card = (openedAt: string) => (
  <TradeCrowdCard symbol="AAPL" instrumentType="stock" openedAt={openedAt} />
);

describe("TradeCrowdCard", () => {
  it("renders nothing when the server has no key", () => {
    crowdMock.current = { configured: false, days: [], message: "" };
    const { container } = render(card(`${dates[2]}T14:30:00Z`));
    expect(container).toBeEmptyDOMElement();
  });

  it("lists seven days and marks the entry day", () => {
    crowdMock.current = {
      configured: true,
      message: "",
      days: dates.map((date, i) => ({
        date,
        mentions: (i + 1) * 100,
        sentiment: i === 1 ? null : 50 + i,
      })),
    };
    render(card(`${dates[2]}T14:30:00Z`));

    expect(screen.getAllByRole("row")).toHaveLength(8);
    expect(screen.getByText(/entry day/).closest("tr")).toHaveTextContent("300");
    expect(screen.getByText("—")).toBeInTheDocument();
  });

  it("shows the server's explanation when there are no days", () => {
    crowdMock.current = {
      configured: true,
      days: [],
      message: "AssetFeed request limit reached (HTTP 429).",
    };
    render(card(`${dates[0]}T10:00:00Z`));
    expect(screen.getByText("AssetFeed request limit reached (HTTP 429).")).toBeInTheDocument();
  });
});
