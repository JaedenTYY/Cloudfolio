import { useState } from "react";
import logo from "./cloudfolio.svg";
import { publicLink } from "./lib/portfolio";
import { imagePath, type Content } from "./lib/api";

export function Brand() {
  return (
    <a
      href="/"
      className="inline-flex items-center gap-2 text-xl font-bold tracking-tight"
    >
      <img src={logo} width="34" height="30" alt="" />
      CloudFolio
    </a>
  );
}

function PortfolioText({ children }: { children: string }) {
  if (!children) return null;
  return (
    <p className="prose-copy" data-quoted={/^[“‘"«]/.test(children)}>
      {children}
    </p>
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
    <article className="@container overflow-hidden bg-white text-ink [overflow-wrap:anywhere]">
      <div className="portfolio-cover" aria-hidden="true" />
      <div className="px-[7%] pb-[8%]">
        {imageId && (
          <Photo
            className="-mt-14 relative mb-6 size-24 rounded-full border-4 border-white shadow-panel @lg:size-28 object-cover"
            src={imagePath(imageId, slug)}
            alt=""
          />
        )}
        <header className={imageId ? "" : "pt-[6%]"}>
          <Title className="font-serif text-[clamp(2.25rem,8cqi,4rem)] leading-[1.06] tracking-[-.04em] text-pine">
            {displayName || "Your name"}
          </Title>
          {headline && (
            <p className="mt-2 text-lg font-medium leading-snug text-leaf @lg:text-xl">
              {headline}
            </p>
          )}
          <PortfolioText>{p.bio}</PortfolioText>
          {p.skills.length > 0 && (
            <div className="mt-5 flex flex-wrap gap-2">
              {p.skills.map((s, i) => (
                <span
                  className="rounded-full bg-mist px-3 py-1 text-sm font-semibold text-pine"
                  key={i}
                >
                  {s}
                </span>
              ))}
            </div>
          )}
        </header>
        {p.projects.length > 0 && (
          <section className="mt-10 border-t border-line pt-6">
            <Section className="font-serif text-3xl tracking-tight text-pine">
              Selected projects
            </Section>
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
                <PortfolioText>{x.description}</PortfolioText>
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
              <section className="mt-10 border-t border-line pt-6" key={name}>
                <Section className="font-serif text-3xl tracking-tight text-pine">
                  {name}
                </Section>
                {rows.map(([title, place, time], i) => (
                  <div key={i} className="mt-5">
                    <strong>{title}</strong>
                    <p>{[place, time].filter(Boolean).join(" · ")}</p>
                  </div>
                ))}
              </section>
            ),
        )}
        <footer className="mt-8 flex flex-wrap gap-5 empty:hidden">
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
