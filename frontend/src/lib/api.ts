export interface Session {
  userId: string;
  email: string;
  csrfToken: string;
  expiresAt?: number; // Unix seconds, omitted by local fake login.
  expiresIn?: number; // Remaining seconds measured by the server.
}
export interface Content {
  profile: { displayName: string; headline: string; imageId: string | null };
  bio: string;
  skills: string[];
  experience: { company: string; role: string; period: string }[];
  education: { school: string; qualification: string; period: string }[];
  projects: {
    title: string;
    description: string;
    url: string;
    imageId: string | null;
  }[];
  links: { label: string; url: string }[];
}
export interface Version {
  draftId?: string;
  revision: number;
}
export interface Draft extends Version {
  portfolio: Content;
  publishedSlug: string | null;
}
export class ApiError extends Error {
  constructor(publicCode: string, message: string, version?: Version) {
    super(message);
    this.code = publicCode;
    this.version = version;
  }
  readonly code: string;
  readonly version?: Version;
}
export async function request<T>(
  path: string,
  method = "GET",
  data?: unknown,
  session?: Pick<Session, "csrfToken">,
  tag?: Version,
): Promise<T> {
  const headers = new Headers();
  if (session) headers.set("X-CSRF-Token", session.csrfToken);
  if (tag)
    headers.set("If-Match", '"' + tag.draftId + "-" + tag.revision + '"');
  if (data !== undefined)
    headers.set(
      "Content-Type",
      data instanceof File ? data.type : "application/json",
    );
  const response = await fetch("/api/v1/" + path, {
    method,
    headers,
    body: data instanceof File ? data : JSON.stringify(data),
    signal: AbortSignal.timeout(15000),
  });
  if (!response.ok) {
    const failure = (await response.json()) as {
      code: string;
      error: string;
      draftId?: string;
      revision?: number;
    };
    throw new ApiError(
      failure.code,
      failure.error,
      failure.draftId && failure.revision
        ? { draftId: failure.draftId, revision: failure.revision }
        : undefined,
    );
  }
  return response.status === 204 ? (undefined as T) : response.json();
}
export const imagePath = (id: string, slug?: string) =>
  "/api/v1/" +
  (slug ? "public/" + encodeURIComponent(slug) + "/" : "") +
  "images/" +
  encodeURIComponent(id);
export const message = (e: unknown) =>
  e instanceof ApiError ? e.message : "Connection failed. Please try again.";
