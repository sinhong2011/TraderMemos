/** Calendar heatmap wash — TradeZella-style teal/rose with magnitude levels. */
const PROFIT_WASH = "rgb(82, 202, 150)";
const LOSS_WASH = "rgb(235, 75, 104)";

/**
 * Soft P&L cell wash with multi-level opacity from magnitude.
 * Reference curve: ~$3→0.09, ~$12→0.11, ~$120→0.33, ~$234→0.40.
 */
export function pnlBgTint(
  pnl: number,
  {
    minOpacity = 0.08,
    maxOpacity = 0.4,
    /** Dollars at which opacity reaches max (reference ≈ 0.08 + |pnl|/500). */
    scale = 500,
  }: { minOpacity?: number; maxOpacity?: number; scale?: number } = {},
): string {
  if (pnl === 0) return "transparent";
  const opacity = Math.min(maxOpacity, minOpacity + Math.abs(pnl) / scale);
  const pct = Math.round(opacity * 100);
  if (pnl > 0) return `color-mix(in srgb, ${PROFIT_WASH} ${pct}%, transparent)`;
  return `color-mix(in srgb, ${LOSS_WASH} ${pct}%, transparent)`;
}

/**
 * Label tiers for text sitting on a P&L wash (calendar cells).
 *
 * `muted-foreground` is a fixed neutral gray: over a saturated red/green tint it
 * loses contrast and reads muddy, and it drifts differently on each tint level.
 * Alpha-derived labels inherit the surface underneath, so the hierarchy holds at
 * every wash opacity and in both themes — the same reason platform design systems
 * define secondary/tertiary labels as alpha, not a second gray.
 *
 * The per-theme alpha follows the washes: light tints are pale, so the label has
 * to stay dark to clear AA, while dark tints reach it sooner. Hierarchy comes
 * from size and weight, not from dimming below legibility — worst case on the
 * month grid, the flat gray measured 1.9:1 (dark) / 3.3:1 (light); these land at
 * 4.7:1 / 5.6:1.
 */
export const TINTED_LABEL = "text-foreground/90 dark:text-foreground/85";
export const TINTED_LABEL_SUBTLE = "text-foreground/80 dark:text-foreground/75";

/** Calendar wash for days that hold still-open trades (no P&L yet). */
const OPEN_WASH = "var(--info)";

/**
 * Blue cell wash for open trades, stepped by how many were opened that day
 * (1 -> 14%, 5+ -> 42%). Open trades have no realized P&L to scale by.
 */
export function openBgTint(count: number): string {
  if (count <= 0) return "transparent";
  const pct = Math.round(Math.min(0.42, 0.07 + count * 0.07) * 100);
  return `color-mix(in srgb, ${OPEN_WASH} ${pct}%, transparent)`;
}

/** Ink for text sitting on an `openBgTint` wash. */
export const OPEN_INK = "var(--info-foreground)";

/** P&L ink for text sitting on a `pnlBgTint` wash (calendar cells). */
export function heatInk(pnl: number): string {
  return pnl >= 0 ? "var(--heat-profit)" : "var(--heat-loss)";
}

// Semantic P&L color by sign (green/red on dark, flat for zero).
export function pnlColor(v: number | null | undefined): string {
  if (v == null || v === 0) return "text-flat";
  return v > 0 ? "text-profit" : "text-loss";
}

export function heroPnlClass(v: number | null | undefined): string {
  const base = "text-[32px] font-semibold leading-none tracking-[-0.03em]";
  if (v == null || v === 0) return `${base} text-flat`;
  return v > 0 ? `${base} text-profit` : `${base} text-loss`;
}

const BENTO_TONE: Record<string, string> = {
  pos: "text-profit",
  neg: "text-loss",
  accent: "text-primary",
  amber: "text-warning-foreground",
};

export function bentoToneClass(tone?: "pos" | "neg" | "accent" | "amber"): string {
  return tone ? (BENTO_TONE[tone] ?? "text-foreground") : "text-foreground";
}
