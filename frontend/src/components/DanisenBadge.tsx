// Danisen rank badge: 15 ranks (1st–15th Dan)
// rank = clamp(floor((rating - 1000) / 100) + 1, 1, 15)

const RANK_COLORS: Record<number, string> = {
  1: "bg-zinc-600",
  2: "bg-zinc-500",
  3: "bg-amber-800",
  4: "bg-amber-700",
  5: "bg-amber-600",
  6: "bg-sky-700",
  7: "bg-sky-600",
  8: "bg-sky-500",
  9: "bg-emerald-700",
  10: "bg-emerald-600",
  11: "bg-purple-700",
  12: "bg-purple-600",
  13: "bg-rose-700",
  14: "bg-rose-600",
  15: "bg-yellow-500",
};

function ordinal(n: number): string {
  if (n === 1) return "1st";
  if (n === 2) return "2nd";
  if (n === 3) return "3rd";
  return `${n}th`;
}

export function ratingToRank(rating: number): number {
  return Math.max(1, Math.min(15, Math.floor((rating - 1000) / 100) + 1));
}

export function DanisenBadge({ rating, className = "" }: { rating: number; className?: string }) {
  const rank = ratingToRank(rating);
  const color = RANK_COLORS[rank] ?? "bg-zinc-600";

  return (
    <span
      className={`inline-flex items-center rounded-full px-3 py-1 text-sm font-semibold text-white ${color} ${className}`}
    >
      {ordinal(rank)} Dan
    </span>
  );
}
