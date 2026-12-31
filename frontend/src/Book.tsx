import { useState } from "react";
import { publicLink } from "./lib/portfolio";
import { imagePath, type Content } from "./lib/api";

export function Brand() {
  return (
    <a
      href="/"
      className="inline-flex items-center gap-2 text-xl font-bold tracking-tight"
    >
      <svg
        width="34"
        height="30"
        viewBox="0 0 34 30"
        fill="none"
        aria-hidden="true"
      >
        <path
          d="M2 25V15a10 10 0 0 1 20 0v10"
          stroke="#166047"
          strokeWidth="5"
        />
        <path
          d="M12 25V15a10 10 0 0 1 20 0v10"
          stroke="#df713f"
          strokeWidth="4"
        />
      </svg>
      CloudFolio
    </a>
  );
}

export function Landscape() {
  return (
    <svg
      aria-hidden="true"
      className="w-full h-full"
      viewBox="0 0 600 320"
      preserveAspectRatio="xMidYMax slice"
    >
      <rect width="600" height="320" fill="#cddfcc" />
      <circle cx="389" cy="129" r="77" fill="#f7955b" />
      <path d="M-40 134Q44 46 176 143T660 94V340H-40" fill="#87aa91" />
      <path d="M-30 220Q95 122 220 178T620 147V320H-30" fill="#477f6a" />
      <path d="M-10 141Q90 105 261 227T630 200V325H-10" fill="#1f5849" />
      <path d="M0 306Q300 266 422 201T630 184V330H0" fill="#0f392f" />
      {Array.from({ length: 12 }, (_, i) => (
        <path
          key={i}
          d={`M-10 ${160 + i * 11} Q90 ${125 + i * 10} 255 ${244 + i * 8} T630 ${225 + i * 8}`}
          stroke="#e5dfa0"
          opacity=".37"
          fill="none"
        />
      ))}
      <path
        d="M102 72q15 -6 26 5 5 -14 23 -17m-2 35q10 -5 18 2 5 -10 16 -10"
        fill="none"
        stroke="#184b3e"
        strokeWidth="3"
        strokeLinecap="round"
      />
    </svg>
  );
}
function Photo({
  src,
  alt,
  className,
}: {
  src: string;
  alt: string;
  className: string;
}) {
  const [failed, setFailed] = useState("");
  return failed === src ? (
    <p className="my-4 text-sm">Image unavailable</p>
  ) : (
    <img
      src={src}
      alt={alt}
      className={className}
      onError={() => setFailed(src)}
    />
  );
}
export function Book({ p, slug }: { p: Content; slug?: string }) {
  const { displayName, headline, imageId } = p.profile;
  const Title = slug ? "h1" : "h2";
  const Section = slug ? "h2" : "h3";
  return (
    <article className="overflow-hidden bg-[#fffdf7] text-[#163d32] [overflow-wrap:anywhere]">
      <div className="h-40 sm:h-52">
        <Landscape />
      </div>
      <div className="px-[8%] pb-14">
        {imageId && (
          <Photo
            className="-mt-14 relative mb-6 size-28 rounded-full border-4 border-[#fffdf7] object-cover"
            src={imagePath(imageId, slug)}
            alt=""
          />
        )}
        <header className={imageId ? "" : "pt-10"}>
          <Title className="font-serif text-5xl tracking-tight sm:text-6xl">
            {displayName || "Your name"}
          </Title>
          <p className="mt-3 text-xl text-[#976039]">{headline}</p>
          <p className="mt-6 whitespace-pre-wrap leading-7">{p.bio}</p>
          <div className="mt-5 flex flex-wrap gap-2">
            {p.skills.map((s, i) => (
              <span
                className="rounded-full bg-[#e2ecde] px-3 py-1 text-sm"
                key={i}
              >
                {s}
              </span>
            ))}
          </div>
        </header>
        {p.projects.length > 0 && (
          <section className="mt-10 border-t border-stone-300 pt-6">
            <Section className="font-serif text-3xl">Selected projects</Section>
            {p.projects.map((x, i) => (
              <div key={i} className="mt-6">
                {x.imageId && (
                  <Photo
                    src={imagePath(x.imageId, slug)}
                    className="mb-4 w-full rounded-lg"
                    alt={x.title}
                  />
                )}
                <a href={publicLink(x.url)} className="text-lg font-semibold">
                  {x.title}
                  {publicLink(x.url) && " ↗"}
                </a>
                <p className="whitespace-pre-wrap">{x.description}</p>
              </div>
            ))}
          </section>
        )}
        {[
          {
            name: "Experience",
            rows: p.experience.map((x) => [x.role, x.company, x.period]),
          },
          {
            name: "Education",
            rows: p.education.map((x) => [x.qualification, x.school, x.period]),
          },
        ].map(
          ({ name, rows }) =>
            rows.length > 0 && (
              <section
                className="mt-10 border-t border-stone-300 pt-6"
                key={name}
              >
                <Section className="font-serif text-3xl">{name}</Section>
                {rows.map(([title, place, time], i) => (
                  <div key={i} className="mt-5">
                    <strong>{title}</strong>
                    <p>{[place, time].filter(Boolean).join(" · ")}</p>
                  </div>
                ))}
              </section>
            ),
        )}
        <footer className="mt-8 flex flex-wrap gap-5">
          {p.links.map((x, i) => (
            <a key={i} className="action" href={publicLink(x.url)}>
              {x.label || x.url} ↗
            </a>
          ))}
        </footer>
      </div>
    </article>
  );
}
