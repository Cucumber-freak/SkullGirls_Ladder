export const SKULLGIRLS_CHARACTERS = [
  { id: "annie", name: "Annie" },
  { id: "beowulf", name: "Beowulf" },
  { id: "bigband", name: "Big Band" },
  { id: "blackdahlia", name: "Black Dahlia" },
  { id: "cerebella", name: "Cerebella" },
  { id: "double", name: "Double" },
  { id: "eliza", name: "Eliza" },
  { id: "filia", name: "Filia" },
  { id: "fukua", name: "Fukua" },
  { id: "marie", name: "Marie" },
  { id: "msfortune", name: "Ms. Fortune" },
  { id: "painwheel", name: "Painwheel" },
  { id: "parasoul", name: "Parasoul" },
  { id: "peacock", name: "Peacock" },
  { id: "robofortune", name: "Robo-Fortune" },
  { id: "squigly", name: "Squigly" },
  { id: "umbrella", name: "Umbrella" },
  { id: "valentine", name: "Valentine" },
] as const;

export function getCharacterName(id: string | undefined): string {
  if (!id) return "Unknown";
  return SKULLGIRLS_CHARACTERS.find((c) => c.id === id)?.name || id;
}

export function getCharacterIcon(id: string | undefined): string {
  if (!id) return "/characters/unknown.png"; // Placeholder if needed
  const safeId = id.toLowerCase().replace(/[^a-z]/g, "");
  return `/characters/${safeId || "unknown"}.png`;
}
