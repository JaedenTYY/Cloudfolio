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
