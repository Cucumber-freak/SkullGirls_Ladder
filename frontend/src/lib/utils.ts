/**
 * Returns ordinal rank name, e.g. "5th Dan".
 * Rank is clamped to [1, 15].
 */
export function rankName(rank: number): string {
  const clamped = Math.max(1, Math.min(15, Math.round(rank)));
  const suffixes: Record<number, string> = { 1: "st", 2: "nd", 3: "rd" };
  const suffix = suffixes[clamped] ?? "th";
  return `${clamped}${suffix} Dan`;
}

/**
 * Compute Danisen rank from rating.
 * rank = floor((rating - 1000) / 100) + 1, clamped 1–15.
 */
export function danisenRank(rating: number): number {
  return Math.max(1, Math.min(15, Math.floor((rating - 1000) / 100) + 1));
}

/** Returns a human-readable relative time string, e.g. "2m ago", "1h ago", "3d ago". */
export function formatTimeAgo(dateString: string): string {
  const seconds = Math.floor(
    (Date.now() - new Date(dateString).getTime()) / 1000,
  );
  if (seconds < 0) return "just now";

  const units: [number, string][] = [
    [60, "s"],
    [3600, "m"],
    [86400, "h"],
    [604800, "d"],
    [2592000, "w"],
    [31536000, "mo"],
  ];

  for (let i = units.length - 1; i >= 0; i--) {
    const [threshold, label] = units[i];
    if (seconds >= threshold) {
      return `${Math.floor(seconds / threshold)}${label} ago`;
    }
  }

  return "just now";
}
