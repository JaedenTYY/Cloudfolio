import { useEffect, useState } from "react";
import {
  ApiError,
  request,
  message,
  type Session,
  type Content,
} from "./lib/api";
import { Brand, Book } from "./Book";
import valley from "./valley.svg";
import Editor from "./Editor";
import Health from "./Health";

import { Login } from "./Login";
export default function App() {
  const slug = location.pathname.match(/^\/p\/([^/]+)\/?$/)?.[1];
  const [user, setUser] = useState<Session | null>();
  const [page, setPage] = useState<Content>();
  const [error, setError] = useState("");
  const health = location.pathname === "/status";
  useEffect(() => {
    if (health) return;
    let active = true;
    const read = async () => {
      try {
        if (slug) {
          const p = await request<Content>(
            "public/" + encodeURIComponent(slug),
          );
          if (active) setPage(p);
        } else {
          const s = await request<Session>("me");
          if (active) setUser(s);
        }
      } catch (err) {
        if (!active) return;
        if (!slug && err instanceof ApiError && err.code === "unauthenticated")
          setUser(null);
        else
          setError(
            err instanceof ApiError && err.code === "not_found"
              ? "Portfolio unavailable"
              : message(err),
          );
      }
    };
    void read();
    return () => {
      active = false;
    };
  }, [slug, health]);
  if (health) return <Health />;
  if (error)
    return (
      <main className="grid min-h-svh grid-cols-[minmax(0,1fr)] place-items-center p-6">
        <section className="panel w-full max-w-md p-8">
          <Brand />
          <div role="alert">
            <h1 className="my-6 font-serif text-3xl tracking-tight text-pine">
              {error}
            </h1>
          </div>
          <button className="secondary" onClick={() => location.reload()}>
            Try again
          </button>
        </section>
      </main>
    );
  if (slug && page)
    return (
      <main className="mx-auto max-w-4xl sm:px-5 sm:pt-8">
        <div className="sm:overflow-hidden sm:rounded-2xl sm:shadow-panel">
          <Book p={page} slug={slug} />
        </div>
        <footer className="py-8 text-center">
          <Brand />
        </footer>
      </main>
    );
  if (user === undefined)
    return (
      <main className="grid min-h-svh place-content-center justify-items-center gap-3">
        <Brand />
        <p role="status" className="text-sm text-muted">
          Opening CloudFolio…
        </p>
      </main>
    );
  if (user) return <Editor session={user} onSession={setUser} />;
  return (
    <main className="grid min-h-svh bg-paper p-3 md:grid-cols-2 md:p-5">
      <section className="relative flex min-h-36 flex-col overflow-hidden rounded-3xl bg-linear-to-b from-[#c1ded6] via-[#e3e7d2] via-55% to-[#f9e4c1] px-6 py-5 md:min-h-[660px] md:px-[9%] md:py-10">
        <img
          src={valley}
          alt=""
          className="pointer-events-none absolute inset-x-0 bottom-0 h-full w-full object-cover object-[center_32%] md:h-[62%] md:object-[64%_center]"
        />
        <div className="relative w-fit max-md:-ml-2 max-md:rounded-xl max-md:bg-paper/90 max-md:p-2">
          <Brand />
        </div>
        <div className="relative mt-[clamp(2rem,8vh,8rem)] hidden md:block">
          <p className="font-serif text-[clamp(2.75rem,min(5vw,8vh),5.8rem)] leading-[1.01] tracking-[-.048em] text-pine">
            Your work,
            <br />
            <em className="text-leaf">in one place.</em>
          </p>
          <p className="mt-5 max-w-[19rem] text-[1.05rem] leading-relaxed text-pine">
            Build a portfolio you can share with a single link.
          </p>
        </div>
      </section>
      <section className="grid place-items-center px-4 py-7 sm:px-9 md:py-12">
        <Login onLogin={setUser} />
      </section>
    </main>
  );
}
