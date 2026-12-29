import { useEffect, useState } from "react";
import {
  ApiError,
  request,
  message,
  type Session,
  type Content,
} from "./lib/api";
import { Brand, Landscape, Book } from "./Book";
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
      <main className="m-auto max-w-md p-10">
        <Brand />
        <p role="alert" className="my-8">
          {error}
        </p>
        <button className="secondary" onClick={() => location.reload()}>
          Try again
        </button>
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
      <main className="grid min-h-screen place-items-center" role="status">
        Opening CloudFolio…
      </main>
    );
  if (user) return <Editor session={user} onSession={setUser} />;
  return (
    <main className="grid min-h-screen md:grid-cols-2">
      <section className="relative flex flex-col overflow-hidden bg-[#cddfcc] px-[10%] pt-8 md:pt-12">
        <Brand />
        <div className="z-10 mt-9 md:mt-[15%]">
          <h2 className="font-serif text-[clamp(2.6rem,5.4vw,6rem)] leading-[.99] tracking-[-.05em]">
            Your work,
            <br />
            <em>in one place.</em>
          </h2>
          <p className="mt-6 max-w-sm text-lg">
            Build a portfolio you can share with a single link.
          </p>
        </div>
        <div className="-mx-[13%] mt-auto h-[135px] md:h-[40vh]">
          <Landscape />
        </div>
      </section>
      <section className="grid place-items-center bg-[#fffdf7] px-7 py-12">
        <Login onLogin={setUser} />
      </section>
    </main>
  );
}
