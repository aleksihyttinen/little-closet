export type ParsedOutfit = {
  clothes: { name: string; size?: string }[];
  reason: string;
  tip: string;
};

/**
 * Splits the model's "1) What to wear: … 2) Why: … 3) Weather tip: …" text into
 * parts. Returns null when the text has another shape, so it can be shown as is.
 */
export function parseOutfit(text: string): ParsedOutfit | null {
  const match = text.trim().match(
    /^1\)[^:\n]*:([\s\S]+?)\n\s*2\)[^:\n]*:([\s\S]+?)\n\s*3\)[^:\n]*:([\s\S]+)$/,
  );
  if (!match) return null;
  const [clothes, reason, tip] = match.slice(1).map((part) => part.trim());

  // Names contain commas ("Hat, green (size 80)"), so only split after a size.
  const parts = clothes
    .replace(/\)\s*(?:,\s*(?:(?:ja|sekä|and)\s+)?|(?:ja|sekä|and)\s+)/gi, ")\n")
    .split("\n")
    .map((part) => part.trim().replace(/\.$/, ""))
    .filter(Boolean);

  return {
    clothes: parts.map((part) => {
      const sized = part.match(/^(.+?)\s*\(((?:koko|size)\s[^)]+)\)$/i);
      const name = sized?.[1] ?? part;
      return { name: name.charAt(0).toUpperCase() + name.slice(1), size: sized?.[2] };
    }),
    reason,
    tip,
  };
}
