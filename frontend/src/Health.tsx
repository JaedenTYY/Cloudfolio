import { useEffect, useState } from "react";
import { fetchHealth, type HealthResponse } from "./lib/health.ts";

type ConnectionState =
  | { status: "loading" }
  | { status: "healthy"; data: HealthResponse }
  | { status: "error"; message: string };

export default function Health() {
  const [health, setHealth] = useState<ConnectionState>({ status: "loading" });

  useEffect(() => {
    const controller = new AbortController();

    fetchHealth(controller.signal)
      .then((data) => {
        setHealth({ status: "healthy", data });
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) {
          return;
        }
        const message =
          err instanceof Error ? err.message : "Unable to reach backend";
        setHealth({ status: "error", message });
      });

    return () => {
      controller.abort();
    };
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 text-slate-100 flex items-center justify-center p-6">
      <section className="w-full max-w-xl rounded-2xl border border-slate-800 bg-slate-900/80 p-8 shadow-xl">
        <div className="flex items-center justify-between gap-4">
          <span className="inline-flex items-center rounded-full bg-sky-500/10 px-3 py-1 text-xs font-medium text-sky-300 ring-1 ring-inset ring-sky-500/30">
            CSC3074 Cloud Computing
          </span>
          <span className="text-xs text-slate-400">Sunway University</span>
        </div>

        <h1 className="mt-5 text-3xl font-semibold tracking-tight text-white">
          CloudFolio
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-slate-300">
          Cloud-based portfolio website builder for creating, previewing,
          publishing, and sharing personal portfolio websites.
        </p>

        <div
          className="mt-6 rounded-xl border border-slate-800 bg-slate-950/70 p-4"
          aria-live="polite"
        >
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium uppercase tracking-wider text-slate-400">
              Backend Health (/healthz)
            </span>
            {health.status === "loading" && (
              <span className="text-xs font-medium text-amber-300">
                Checking...
              </span>
            )}
            {health.status === "healthy" && (
              <span className="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-400">
                <span className="h-2 w-2 rounded-full bg-emerald-400" />
                {health.data.status}
              </span>
            )}
            {health.status === "error" && (
              <span className="inline-flex items-center gap-1.5 text-xs font-medium text-rose-400">
                <span className="h-2 w-2 rounded-full bg-rose-400" />
                unreachable
              </span>
            )}
          </div>

          {health.status === "healthy" && (
            <dl className="mt-3 grid grid-cols-2 gap-2 text-xs text-slate-300">
              <div>
                <dt className="text-slate-500">Service</dt>
                <dd className="font-mono">{health.data.service}</dd>
              </div>
              <div>
                <dt className="text-slate-500">Environment</dt>
                <dd className="font-mono">{health.data.environment}</dd>
              </div>
            </dl>
          )}

          {health.status === "error" && (
            <p className="mt-2 text-xs text-rose-300">{health.message}</p>
          )}
        </div>
      </section>
    </main>
  );
}
