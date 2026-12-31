import { useState } from "react";
import type { ResumeData } from "./lib/resumePdf";
import type { Content } from "./lib/api";

function join(parts: string[], separator = " | ") {
  return parts
    .map((s) => s.trim())
    .filter(Boolean)
    .join(separator);
}

function sections(p: Content) {
  const groups = {
    Summary: [["", p.bio]],
    Skills: [["", join(p.skills, ", ")]],
    Experience: p.experience.map((x) => [x.role, join([x.company, x.period])]),
    Education: p.education.map((x) => [
      x.qualification,
      join([x.school, x.period]),
    ]),
    Projects: p.projects.map((x) => [
      x.title,
      join([x.description, x.url], "\n"),
    ]),
    Links: p.links.map((x) => ["", join([x.label, x.url])]),
  };
  return Object.entries(groups)
    .map(([heading, rows]) => ({
      heading,
      rows: rows
        .map((row) => row.map((value) => value.trim()))
        .filter(([title, text]) => title || text),
    }))
    .filter(({ rows }) => rows.length);
}

// Restrict direct export to known Roboto glyphs. Browser printing can use local fallback fonts.
function supported(text: string) {
  return /^[\t\r\n\u0020-\u007e\u00a0-\u017f\u01a0\u01a1\u01af\u01b0\u1ea0-\u1ef9\u2010\u2011\u2013-\u2015\u2018-\u201e\u2022\u2026€]*$/u.test(
    text,
  );
}

export default function Resume({
  p,
  onBack,
}: {
  p: Content;
  onBack: () => void;
}) {
  const [contact, setContact] = useState("");
  const [hidden, setHidden] = useState(["Links"]);
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  const groups = sections(p);
  const selected = groups.filter(({ heading }) => !hidden.includes(heading));
  const data: ResumeData = {
    name: p.profile.displayName.trim(),
    headline: p.profile.headline.trim(),
    contact: contact.trim(),
    sections: selected,
  };
  const direct = [
    data.name,
    data.headline,
    data.contact,
    ...selected.flatMap((s) => s.rows.flat()),
  ].every(supported);
  async function download() {
    setBusy(true);
    setFailed(false);
    try {
      const { downloadResume } = await import("./lib/resumePdf");
      await downloadResume(data);
    } catch {
      setFailed(true);
    } finally {
      setBusy(false);
    }
  }
  return (
    <main className="mx-auto grid max-w-6xl items-start grid-cols-[minmax(0,1fr)] gap-7 px-4 py-8 lg:grid-cols-[18rem_minmax(0,1fr)] print:block print:max-w-none print:p-0">
      <fieldset
        disabled={busy}
        className="panel grid gap-5 p-5 lg:sticky lg:top-6 print:hidden"
      >
        <button
          autoFocus
          className="action min-h-11 justify-self-start"
          onClick={onBack}
        >
          ← Back to editor
        </button>
        <div>
          <h1 className="font-serif text-3xl tracking-tight text-pine">
            Résumé PDF
          </h1>
          <p className="mt-2 text-sm text-muted">
            This private preview includes unsaved edits. Exporting won’t save or
            publish your draft.
          </p>
        </div>
        <label>
          Contact line (optional)
          <input
            placeholder="Email, phone or location"
            autoComplete="off"
            value={contact}
            onChange={(e) => setContact(e.target.value)}
          />
          <span className="text-sm font-normal text-muted">
            Cleared when you return to the editor.
          </span>
        </label>
        {groups.length > 0 && (
          <fieldset>
            <legend className="mb-2 text-sm font-semibold">
              Include sections
            </legend>
            {groups.map(({ heading }) => (
              <label
                className="flex cursor-pointer items-center gap-3 py-1.5 font-normal"
                key={heading}
              >
                <input
                  className="size-4 accent-emerald-800"
                  type="checkbox"
                  checked={!hidden.includes(heading)}
                  onChange={(e) =>
                    setHidden(
                      e.target.checked
                        ? hidden.filter((h) => h !== heading)
                        : [...hidden, heading],
                    )
                  }
                />
                {heading === "Projects" ? "Projects and their URLs" : heading}
              </label>
            ))}
          </fieldset>
        )}
        {direct && (
          <button
            className="primary"
            disabled={!selected.length}
            onClick={download}
          >
            {busy ? "Preparing PDF…" : "Download PDF"}
          </button>
        )}
        {!selected.length ? (
          <p className="text-sm">
            {groups.length
              ? "Select a section to export."
              : "Add a bio, skill or other section in the editor first."}
          </p>
        ) : (
          (!direct || failed) && (
            <>
              <p role="status" className="text-sm">
                {direct
                  ? "The download failed."
                  : "Some characters need fonts on this device."}{" "}
                Choose Save as PDF in the print dialog and turn off headers and
                footers.
              </p>
              <button className="secondary" onClick={() => window.print()}>
                Print to PDF
              </button>
            </>
          )
        )}
      </fieldset>
      <article
        aria-label="Résumé preview"
        className="resume-preview min-w-0 bg-white p-6 font-[Arial,Heiti_SC,Songti_SC,sans-serif] text-[11pt] leading-snug text-stone-900 shadow-panel [overflow-wrap:anywhere] sm:p-14 print:p-0 print:shadow-none"
      >
        <header className="break-inside-avoid border-b-2 border-emerald-900 pb-4">
          <h2 className="text-[24pt] font-bold leading-tight">{data.name}</h2>
          {data.headline && (
            <p className="mt-1 text-[14pt] text-pine">{data.headline}</p>
          )}
          {data.contact && <p className="mt-2">{data.contact}</p>}
        </header>
        {selected.map(({ heading, rows }) => (
          <section key={heading} className="mt-5">
            <h3 className="break-after-avoid border-b border-stone-300 pb-1 text-[13pt] font-bold text-pine">
              {heading}
            </h3>
            {rows.map(([title, text], i) => (
              <div key={i} className="mt-2 break-inside-avoid">
                {title && (
                  <h4 className="break-after-avoid font-bold">{title}</h4>
                )}
                {text && <p className="whitespace-pre-line">{text}</p>}
              </div>
            ))}
          </section>
        ))}
      </article>
    </main>
  );
}
