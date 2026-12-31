import type { Content } from "./api";

export function publicLink(value: string) {
  if (!/^https?:\/\/[^/\\\s]/i.test(value)) return undefined;
  try {
    const url = new URL(value);
    if (!url.username && !url.password && !value.includes("\\")) return value;
  } catch {
    // Incomplete addresses stay as plain text while editing.
  }
}

export function validSlug(slug: string) {
  return (
    slug.length >= 3 &&
    slug.length <= 40 &&
    /^[a-z0-9]+(-[a-z0-9]+)*$/.test(slug)
  );
}

export function suggestedSlug(displayName: string) {
  const name = displayName.trim().normalize("NFKD").toLowerCase();
  if (!name) return "";
  const slug = name
    .replaceAll("ß", "ss")
    .replaceAll("ł", "l")
    .replaceAll("ø", "o")
    .replaceAll("æ", "ae")
    .replaceAll("œ", "oe")
    .replaceAll("đ", "d")
    .replace(/[\p{M}'’]/gu, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-/, "")
    .slice(0, 40)
    .replace(/-$/, "");
  if (slug) return slug.length < 3 ? slug + "-portfolio" : slug;
  // The public route accepts ASCII only. Keep a stable name-based suggestion for other scripts.
  const suffix = Array.from(name)
    .slice(0, 4)
    .map((c) => c.codePointAt(0)?.toString(36))
    .join("");
  return "portfolio-" + suffix;
}

export function draftProblem(p: Content) {
  if (!p.profile.displayName.trim()) return "Enter a display name in Profile.";
  const project = p.projects.findIndex((x) => x.url && !publicLink(x.url));
  if (project !== -1)
    return `Project ${project + 1} needs an HTTP or HTTPS address, or leave its URL blank.`;
  const link = p.links.findIndex((x) => !publicLink(x.url));
  if (link !== -1)
    return `Enter an HTTP or HTTPS address for link ${link + 1}, or remove the link.`;
  return "";
}
