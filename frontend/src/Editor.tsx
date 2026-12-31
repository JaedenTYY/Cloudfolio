import { useEffect, useRef, useState } from "react";
import {
  ApiError,
  imagePath,
  message,
  request,
  type Content,
  type Draft,
  type Session,
  type Version,
} from "./lib/api";
import {
  draftProblem,
  publicLink,
  suggestedSlug,
  validSlug,
} from "./lib/portfolio";
import { Book, Brand } from "./Book";
import { Login } from "./Login";
import Resume from "./Resume";
import LiveLink from "./LiveLink";

type ShareState = { editedSlug?: string; taken?: boolean; notice?: string };

const blank: Content = {
  profile: { displayName: "", headline: "", imageId: null },
  bio: "",
  skills: [],
  education: [],
  experience: [],
  projects: [],
  links: [],
};
const fields = {
  experience: { company: "", role: "", period: "" },
  education: { school: "", qualification: "", period: "" },
  projects: { title: "", description: "", url: "", imageId: null },
  links: { label: "", url: "" },
};
const sections = Object.keys(fields) as (keyof typeof fields)[];

function Upload({
  id,
  change,
}: {
  id: string | null;
  change: (file: File | null) => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      {id && (
        <img
          className="size-14 rounded-lg object-cover"
          src={imagePath(id)}
          alt="Current upload"
        />
      )}
      <label className="secondary relative cursor-pointer focus-within:ring-2">
        {id ? "Replace image" : "Upload image"}
        <input
          aria-label="Upload image"
          type="file"
          accept="image/jpeg,image/png,image/webp"
          className="absolute inset-0 w-full cursor-pointer opacity-0"
          onChange={(e) => {
            const f = e.target.files?.[0];
            e.target.value = "";
            if (f) change(f);
          }}
        />
      </label>
      {id && (
        <button className="action min-h-11" onClick={() => change(null)}>
          Remove image
        </button>
      )}
      <p className="w-full text-xs text-stone-500">
        JPEG, PNG or WebP · 2 MB maximum
      </p>
    </div>
  );
}

// Anchor the server's remaining time to the device clock once per sign-in.
function localDeadline(session: Session) {
  if (session.expiresIn !== undefined)
    return Date.now() + session.expiresIn * 1000;
}

export default function Editor({
  session,
  onSession,
}: {
  session: Session;
  onSession: (s: Session | null) => void;
}) {
  const [p, setP] = useState(blank);
  const [draft, setDraft] = useState<Draft>();
  const [share, setShare] = useState<ShareState>({});
  const { editedSlug } = share;
  const [operation, setOperation] = useState("");
  const busy = !!operation;
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [resume, setResume] = useState(false);
  const [deadline, setDeadline] = useState(() => localDeadline(session));
  const [pending, setPending] = useState<Version>();
  const [preview, setPreview] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [skills, setSkills] = useState("");
  const [reload, setReload] = useState(0);
  const staged = useRef(new Set<string>());
  const account = useRef<HTMLDetailsElement>(null);
  useEffect(() => {
    if (!share.notice) return;
    const timer = window.setTimeout(() => {
      setShare((current) => ({ ...current, notice: undefined }));
    }, 5000);
    return () => window.clearTimeout(timer);
  }, [share.notice]);
  useEffect(() => {
    const closeOutside = (event: Event) => {
      const menu = account.current;
      if (
        menu?.open &&
        event.target instanceof Node &&
        !menu.contains(event.target)
      )
        menu.open = false;
    };
    document.addEventListener("pointerdown", closeOutside);
    document.addEventListener("focusin", closeOutside);
    return () => {
      document.removeEventListener("pointerdown", closeOutside);
      document.removeEventListener("focusin", closeOutside);
    };
  }, []);
  useEffect(() => {
    if (deadline === undefined) return;
    const check = () => {
      if (Date.now() >= deadline) setResume(true);
    };
    const timer = window.setTimeout(
      () => setResume(true),
      Math.max(0, deadline - Date.now()),
    );
    document.addEventListener("visibilitychange", check);
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", check);
    };
  }, [deadline]);
  useEffect(() => {
    // Discard only uploads from this editor that were never saved.
    for (const id of staged.current) {
      if (
        p.profile.imageId === id ||
        p.projects.some((project) => project.imageId === id)
      )
        continue;
      staged.current.delete(id);
      void request(
        "images/" + encodeURIComponent(id),
        "DELETE",
        undefined,
        session,
      ).catch(() => {
        /* The server reclaims abandoned uploads later. */
      });
    }
  }, [p, session]);
  const dirty = p !== (draft?.portfolio ?? blank);
  const problem = dirty ? draftProblem(p) : "";
  const suggested = suggestedSlug(p.profile.displayName);
  const published = draft?.publishedSlug;
  const slug = editedSlug ?? published ?? suggested;
  const renaming = published && published !== slug;
  const addressValid = validSlug(slug);
  const addressError =
    share.taken && !dirty
      ? "That address is taken. Try adding a word or number."
      : !addressValid && (slug || editedSlug !== undefined)
        ? "Use 3–40 lowercase letters or digits with single hyphens between words."
        : "";
  const version: Version = draft
    ? { revision: draft.revision, draftId: draft.draftId }
    : { revision: 0 };
  function apply(d?: Draft, sharing: ShareState = {}) {
    setDraft(d);
    setP(d?.portfolio ?? blank);
    setSkills(d?.portfolio.skills.join(", ") ?? "");
    setShare(sharing);
    setPending(undefined);
    setLoaded(true);
  }
  function fail(e: unknown) {
    if (e instanceof ApiError) {
      if (e.code === "slug_taken") {
        setShare((prev) => ({ ...prev, taken: true }));
        return;
      }
      if (e.code === "unauthenticated" || e.code === "csrf_failed") {
        setResume(true);
        return;
      }
      if (e.code === "cleanup_incomplete" || e.code === "deletion_pending")
        setPending(e.version);
    }
    setError(message(e));
  }
  useEffect(() => {
    let active = true;
    request<Draft>("portfolio")
      .then((d) => {
        if (active) apply(d);
      })
      .catch((e: unknown) => {
        if (!active) return;
        if (e instanceof ApiError && e.code === "not_found") apply();
        else fail(e);
      });
    return () => {
      active = false;
    };
  }, [reload]);
  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);
  async function run(action: string, job: () => Promise<void>) {
    setOperation(action);
    setError("");
    setNotice("");
    try {
      await job();
    } catch (e) {
      fail(e);
    } finally {
      setOperation("");
    }
  }
  function upload(file: File | null, put: (id: string | null) => void) {
    if (!file) {
      put(null);
      return;
    }
    if (file.size > 2097152) {
      setError("Choose an image under 2 MB.");
      return;
    }
    void run("Uploading…", async () => {
      const { imageId } = await request<{ imageId: string }>(
        "images",
        "POST",
        file,
        session,
      );
      staged.current.add(imageId);
      put(imageId);
    });
  }
  function save() {
    void run("Saving…", async () => {
      const d = await request<Draft>(
        "portfolio",
        "PUT",
        { ...version, portfolio: p },
        session,
      );
      staged.current.clear();
      apply(d, { editedSlug });
      setNotice("Draft saved.");
    });
  }
  function publish(live: boolean) {
    if (
      live &&
      renaming &&
      !confirm(
        "Change your public address? The old link and QR code will no longer lead to your portfolio.",
      )
    )
      return;
    setShare({ editedSlug });
    void run(live ? "Publishing…" : "Unpublishing…", async () => {
      const d = await request<Draft>(
        "portfolio/" + (live ? "publish" : "unpublish"),
        "POST",
        live ? { ...version, slug } : version,
        session,
      );
      apply(d, {
        editedSlug: live ? undefined : (published ?? undefined),
        notice: live ? "Your portfolio is live." : "Portfolio unpublished.",
      });
    });
  }
  function remove() {
    if (
      !pending &&
      !confirm(
        "Delete your portfolio, public page and all uploaded images? This cannot be undone.",
      )
    )
      return;
    void run("Deleting…", async () => {
      await request(
        "portfolio",
        "DELETE",
        undefined,
        session,
        pending ?? version,
      );
      staged.current.clear();
      apply();
      setNotice("Portfolio deleted.");
    });
  }
  function logout(all: boolean) {
    if (dirty && !confirm("Discard unsaved edits and sign out?")) return;
    void run("Signing out…", async () => {
      try {
        await request(
          all ? "logout-all" : "logout",
          "POST",
          undefined,
          session,
        );
      } catch (e) {
        // An expired session is already signed out here. Other sessions may still exist.
        if (all || !(e instanceof ApiError && e.code === "unauthenticated"))
          throw e;
      }
      onSession(null);
    });
  }
  if (resume || exporting)
    return (
      <>
        {resume && (
          <main className="grid min-h-svh place-items-center bg-[#fcfbf6] p-6">
            <Login
              resume={session}
              onCancel={() => {
                if (
                  (!dirty && !exporting) ||
                  confirm("Discard unsaved edits and return to sign in?")
                )
                  onSession(null);
              }}
              onLogin={(s) => {
                onSession(s);
                setDeadline(localDeadline(s));
                setResume(false);
                if (!loaded) setReload((x) => x + 1);
              }}
            />
          </main>
        )}
        {exporting && (
          <div hidden={resume}>
            <Resume p={p} onBack={() => setExporting(false)} />
          </div>
        )}
      </>
    );
  return (
    <main>
      <h1 className="sr-only">Portfolio editor</h1>
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-stone-200 bg-white px-[5%] py-4 max-sm:justify-center">
        <Brand />
        <div className="flex flex-wrap items-center gap-2 sm:gap-3">
          {loaded && !pending && (
            <a
              className={
                (preview ? "hidden lg:inline-flex" : "inline-flex") +
                " action min-h-11 items-center"
              }
              href="#share"
            >
              Share
            </a>
          )}
          <button
            className="secondary px-3 lg:hidden"
            disabled={!loaded || !!pending}
            onClick={() => setPreview(!preview)}
          >
            {preview ? "Edit" : "Preview"}
          </button>
          <button
            className="primary max-sm:px-3"
            disabled={busy || !dirty || !loaded || !!pending || !!problem}
            onClick={save}
          >
            {operation === "Saving…" ? operation : "Save draft"}
          </button>
          <details
            ref={account}
            className="relative"
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                e.currentTarget.open = false;
                e.currentTarget.querySelector("summary")?.focus();
              }
            }}
          >
            <summary
              className="grid size-11 place-items-center rounded-full bg-[#dce9db] p-0"
              aria-label="Account"
            >
              <svg
                aria-hidden="true"
                width="22"
                height="22"
                viewBox="0 0 24 24"
                stroke="currentColor"
                strokeWidth="1.8"
                fill="none"
              >
                <circle cx="12" cy="8" r="4" />
                <path d="M4 21a8 8 0 0 1 16 0" />
              </svg>
            </summary>
            <div className="absolute right-0 z-20 mt-2 grid w-60 gap-4 rounded-xl border border-stone-200 bg-white p-5 text-sm shadow-xl">
              <span className="truncate">{session.email}</span>
              {deadline !== undefined && (
                <span>
                  Session ends at{" "}
                  {new Date(deadline).toLocaleTimeString([], {
                    hour: "numeric",
                    minute: "2-digit",
                  })}
                </span>
              )}
              <button
                className="secondary"
                disabled={busy}
                onClick={() => logout(false)}
              >
                Sign out
              </button>
              <button
                className="action"
                disabled={busy}
                onClick={() => logout(true)}
              >
                Sign out everywhere
              </button>
            </div>
          </details>
        </div>
      </header>
      <div className="mx-auto max-w-[1450px] px-[5%] py-7">
        {error && (
          <div
            role="alert"
            className="mb-4 rounded-xl bg-red-50 p-4 text-red-900"
          >
            {error}{" "}
            {pending ? (
              <button className="action" disabled={busy} onClick={remove}>
                Retry deletion
              </button>
            ) : (
              <button
                className="action"
                disabled={busy}
                onClick={() => {
                  if (
                    !dirty ||
                    confirm("Replace your edits with the saved version?")
                  ) {
                    setLoaded(false);
                    setError("");
                    setReload((x) => x + 1);
                  }
                }}
              >
                Reload draft
              </button>
            )}
          </div>
        )}
        {notice && (
          <p role="status" className="mb-5 text-emerald-800">
            {notice}
          </p>
        )}
        {problem && (
          <p
            id="draft-error"
            role="status"
            className="mb-4 rounded-xl bg-amber-50 p-4 text-amber-950"
          >
            {problem}
          </p>
        )}
        {!loaded && !error && <p>Loading draft…</p>}
        {loaded && !pending && (
          <div className="grid gap-10 lg:grid-cols-[minmax(330px,2fr)_minmax(0,3fr)]">
            <fieldset
              disabled={busy}
              className={preview ? "hidden min-w-0 lg:block" : "min-w-0"}
            >
              <div className="mb-6 flex flex-wrap items-center justify-between gap-2">
                <h2 className="font-serif text-3xl">Your portfolio</h2>
                <span className="rounded-full bg-[#e4e9d9] px-3 py-1 text-xs">
                  {dirty
                    ? "Unsaved edits"
                    : draft
                      ? "Saved · v" + draft.revision
                      : "New draft"}
                </span>
              </div>
              <div className="divide-y divide-stone-200 rounded-2xl border border-stone-200 bg-white px-6">
                <details open>
                  <summary>Profile</summary>
                  <div className="grid gap-4 pb-6">
                    <Upload
                      id={p.profile.imageId}
                      change={(file) =>
                        upload(file, (imageId) =>
                          setP({ ...p, profile: { ...p.profile, imageId } }),
                        )
                      }
                    />
                    <label>
                      Display name
                      <input
                        required
                        aria-invalid={dirty && !p.profile.displayName.trim()}
                        aria-describedby={
                          dirty && !p.profile.displayName.trim()
                            ? "draft-error"
                            : undefined
                        }
                        value={p.profile.displayName}
                        onChange={(e) =>
                          setP({
                            ...p,
                            profile: {
                              ...p.profile,
                              displayName: e.target.value,
                            },
                          })
                        }
                      />
                    </label>
                    <label>
                      Headline
                      <input
                        value={p.profile.headline}
                        onChange={(e) =>
                          setP({
                            ...p,
                            profile: { ...p.profile, headline: e.target.value },
                          })
                        }
                      />
                    </label>
                    <label>
                      Bio
                      <textarea
                        rows={4}
                        value={p.bio}
                        onChange={(e) => setP({ ...p, bio: e.target.value })}
                      />
                    </label>
                    <label>
                      Skills, separated by commas
                      <input
                        value={skills}
                        onChange={(e) => {
                          setSkills(e.target.value);
                          setP({
                            ...p,
                            skills: e.target.value
                              .split(",")
                              .map((s) => s.trim())
                              .filter(Boolean),
                          });
                        }}
                      />
                    </label>
                  </div>
                </details>
                {sections.map((k) => {
                  const rows = p[k];
                  const label = {
                    experience: "experience",
                    education: "education",
                    projects: "project",
                    links: "link",
                  }[k];
                  return (
                    <details key={k}>
                      <summary className="capitalize">
                        {k}{" "}
                        <span className="ml-2 text-sm font-normal text-stone-500">
                          {rows.length}
                        </span>
                      </summary>
                      {rows.map((row, i) => {
                        const badURL =
                          "url" in row &&
                          (k === "links" || !!row.url) &&
                          !publicLink(row.url);
                        const hint = k + "-url-" + i;
                        const update = (name: string, v: string | null) =>
                          setP({
                            ...p,
                            [k]: rows.map((r, j) =>
                              j === i ? { ...r, [name]: v } : r,
                            ),
                          });
                        return (
                          <div
                            key={i}
                            className="mb-4 grid gap-3 rounded-xl bg-stone-50 p-4"
                          >
                            {Object.entries(row).map(([name, val]) =>
                              name === "imageId" ? (
                                <Upload
                                  key={name}
                                  id={val}
                                  change={(f) =>
                                    upload(f, (id) => update(name, id))
                                  }
                                />
                              ) : (
                                <label className="capitalize" key={name}>
                                  {name === "url" ? "URL" : name}
                                  <input
                                    type={name === "url" ? "url" : "text"}
                                    aria-invalid={name === "url" && badURL}
                                    aria-describedby={
                                      name === "url" && badURL
                                        ? hint
                                        : undefined
                                    }
                                    className="normal-case"
                                    value={val ?? ""}
                                    onChange={(e) =>
                                      update(name, e.target.value)
                                    }
                                  />
                                </label>
                              ),
                            )}
                            {badURL && (
                              <p id={hint} className="text-sm text-red-800">
                                Use a full address like https://example.org
                                without login details.
                              </p>
                            )}
                            <button
                              className="action min-h-11 justify-self-start"
                              onClick={() =>
                                setP({
                                  ...p,
                                  [k]: rows.filter((_, j) => j !== i),
                                })
                              }
                            >
                              Remove {label}
                            </button>
                          </div>
                        );
                      })}
                      <button
                        className="secondary mb-5"
                        onClick={() =>
                          setP({ ...p, [k]: [...rows, fields[k]] })
                        }
                      >
                        + Add {label}
                      </button>
                    </details>
                  );
                })}
              </div>
              <button
                className="secondary mt-5 w-full"
                disabled={!p.profile.displayName.trim()}
                onClick={() => setExporting(true)}
              >
                Create résumé PDF
              </button>
              <section
                id="share"
                aria-labelledby="share-heading"
                tabIndex={-1}
                className="mt-5 grid min-w-0 scroll-mt-5 gap-4 rounded-2xl border border-[#d3e3d3] bg-[#e5f0e6] p-4 sm:p-6"
              >
                <h2 id="share-heading" className="font-serif text-2xl">
                  Share your work
                </h2>
                {share.notice && (
                  <p
                    role="status"
                    className="text-sm font-semibold text-emerald-900"
                  >
                    {share.notice}
                  </p>
                )}
                {published && <LiveLink key={published} slug={published} />}
                <div className="grid min-w-0 gap-2">
                  <div className="flex flex-wrap items-center justify-between gap-1">
                    <label htmlFor="address">Public address</label>
                    {suggested &&
                      (slug !== suggested ||
                        (!published && editedSlug !== undefined)) && (
                        <button
                          className="action min-h-11"
                          onClick={() =>
                            setShare({
                              editedSlug: published ? suggested : undefined,
                            })
                          }
                        >
                          Use my name
                        </button>
                      )}
                  </div>
                  <div className="relative">
                    <span
                      aria-hidden="true"
                      className="absolute top-1/2 left-3 -translate-y-1/2 text-stone-500"
                    >
                      /p/
                    </span>
                    <input
                      id="address"
                      className="pl-10"
                      placeholder="your-name"
                      autoCapitalize="none"
                      spellCheck={false}
                      aria-invalid={!!addressError}
                      aria-describedby="slug-hint"
                      value={slug}
                      onChange={(e) => setShare({ editedSlug: e.target.value })}
                    />
                  </div>
                  {addressValid && !addressError && slug !== published && (
                    <p className="text-sm [overflow-wrap:anywhere]">
                      {location.origin}/p/{slug}
                    </p>
                  )}
                  <p
                    id="slug-hint"
                    aria-live="polite"
                    aria-atomic="true"
                    className={
                      addressError
                        ? "text-sm text-red-800"
                        : "text-sm text-stone-700"
                    }
                  >
                    {addressError ||
                      (dirty || !draft
                        ? "Save your draft before publishing."
                        : renaming
                          ? "Updating will replace your live link and QR code."
                          : published
                            ? "Edit the address and update your live page to change its link."
                            : "You can edit this address before or after publishing.")}
                  </p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <button
                    className="primary flex-1"
                    disabled={
                      !draft || dirty || !addressValid || !!addressError
                    }
                    onClick={() => publish(true)}
                  >
                    {operation === "Publishing…"
                      ? operation
                      : published
                        ? "Update live page"
                        : "Publish"}
                  </button>
                  {published && (
                    <button
                      className="secondary"
                      disabled={dirty}
                      onClick={() => publish(false)}
                    >
                      {operation === "Unpublishing…" ? operation : "Unpublish"}
                    </button>
                  )}
                </div>
              </section>
              {draft && (
                <button
                  className="mt-3 min-h-11 text-sm font-semibold text-red-800 underline underline-offset-4"
                  onClick={remove}
                >
                  Delete portfolio
                </button>
              )}
            </fieldset>
            <section
              className={
                (preview ? "block" : "hidden") +
                " min-w-0 lg:sticky lg:top-6 lg:block lg:self-start"
              }
            >
              <div className="mb-6 flex h-9 items-center justify-between">
                <h2 className="caption">Private preview</h2>
                <span className="text-sm text-stone-600">
                  Only you can see this
                </span>
              </div>
              <div className="overflow-auto rounded-2xl border border-stone-200 shadow-sm lg:max-h-[80vh]">
                <Book p={p} />
              </div>
            </section>
          </div>
        )}
      </div>
    </main>
  );
}
