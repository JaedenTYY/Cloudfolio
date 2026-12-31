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
      <main className="grid min-h-svh place-items-center p-6">
        <section className="w-full max-w-md rounded-2xl border border-stone-200 bg-white p-8 shadow-sm">
          <Brand />
          <div role="alert">
            <h1 className="my-6 font-serif text-3xl">{error}</h1>
          </div>
          <button className="secondary" onClick={() => location.reload()}>
            Try again
          </button>
        </section>
      </main>
    );
  if (slug && page)
    return (
      <main className="mx-auto max-w-4xl">
        <Book p={page} slug={slug} />
        <footer className="py-8 text-center">
          <Brand />
        </footer>
      </main>
    );
  if (user === undefined)
    return (
      <main className="grid min-h-svh place-content-center justify-items-center gap-3">
        <Brand />
        <p role="status" className="text-sm text-stone-600">
          Opening CloudFolio…
        </p>
      </main>
    );
  if (user) return <Editor session={user} onSession={setUser} />;
  return (
    <main className="grid min-h-svh p-3 md:grid-cols-2 md:p-5">
      <section className="relative flex min-h-36 flex-col overflow-hidden rounded-3xl bg-gradient-to-b from-[#c1ded6] to-[#f9e4c1] px-6 py-5 md:min-h-[660px] md:px-[9%] md:py-10">
        <img
          src={valley}
          alt=""
          className="pointer-events-none absolute inset-x-0 bottom-0 h-full w-full object-cover object-[center_32%] md:h-[62%] md:object-[64%_center]"
        />
        <div className="relative w-fit max-md:-ml-2 max-md:rounded-xl max-md:bg-[#fcfbf6]/90 max-md:p-2">
          <Brand />
        </div>
        <div className="relative mt-[clamp(2rem,8vh,8rem)] hidden md:block">
          <p className="font-serif text-[clamp(2.75rem,min(5vw,8vh),5.8rem)] leading-[1.01] tracking-[-.048em] text-[#113e37]">
            Your work,
            <br />
            <em className="text-[#22634e]">in one place.</em>
          </p>
          <p className="mt-5 max-w-[19rem] text-[1.05rem] leading-relaxed text-[#254f45]">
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
