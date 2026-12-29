import { t } from "@lingui/core/macro";
import { Card } from "@/components/Card";
import { useCrowd } from "@/lib/hooks/useCrowd";
import { cn } from "@/lib/cn";
import { intlLocale } from "@/lib/locale";

const SOURCE_URL =
  "https://assetfeed.com/market-data/api?utm_source=github&utm_medium=pr&utm_campaign=integrations&utm_content=TraderMemos";

function dayLabel(date: string): string {
  return new Intl.DateTimeFormat(intlLocale(), {
    weekday: "short",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${date}T00:00:00Z`));
}

/**
 * How much the traded symbol was talked about on recent days, and in what mood.
 * Renders nothing unless the server has an AssetFeed key.
 */
export function TradeCrowdCard({
  symbol,
  instrumentType,
  openedAt,
}: {
  symbol: string;
  instrumentType: string;
  openedAt: string;
}) {
  const crowdQ = useCrowd(symbol, instrumentType);
  const crowd = crowdQ.data;
  if (!crowd?.configured) return null;
  const entryDay = openedAt.slice(0, 10);

  return (
    <Card
      title={t`Crowd`}
      description={t`Posts mentioning the symbol and sentiment from 0 (very bearish) to 100 (very bullish). Daily figures, delayed, days in UTC.`}
    >
      {crowd.days.length === 0 ? (
        <p className="text-sm text-muted-foreground">{crowd.message}</p>
      ) : (
        <table className="w-full text-sm tabular-nums">
          <thead>
            <tr className="text-left text-xs text-muted-foreground">
              <th className="font-medium">{t`Day`}</th>
              <th className="text-right font-medium">{t`Mentions`}</th>
              <th className="text-right font-medium">{t`Sentiment`}</th>
            </tr>
          </thead>
          <tbody>
            {[...crowd.days].reverse().map((day) => (
              <tr
                key={day.date}
                className={cn(day.date === entryDay && "font-semibold")}
                aria-current={day.date === entryDay ? "date" : undefined}
              >
                <td>
                  {dayLabel(day.date)}
                  {day.date === entryDay ? ` · ${t`entry day`}` : null}
                </td>
                <td className="text-right">{day.mentions?.toLocaleString(intlLocale()) ?? "—"}</td>
                <td className="text-right">{day.sentiment ?? "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <p className="mt-2 text-xs text-muted-foreground">
        <a href={SOURCE_URL} target="_blank" rel="noreferrer" className="underline">
          AssetFeed
        </a>
        {" · "}
        {t`Background only, not a trading signal.`}
      </p>
    </Card>
  );
}
