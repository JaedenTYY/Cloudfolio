import { useEffect, useState } from "react";
import { Brand } from "./Book";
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
    <main className="grid min-h-svh place-items-center p-6">
      <section className="w-full max-w-xl rounded-2xl border border-stone-200 bg-white p-6 shadow-sm sm:p-8">
        <Brand />
        <h1 className="mt-6 font-serif text-3xl">Service status</h1>
        <div className="mt-5 rounded-xl bg-stone-50 p-4" aria-live="polite">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="text-sm font-semibold">
              Backend health (/healthz)
            </span>
            {health.status === "loading" && (
              <span className="text-xs font-medium text-amber-800">
                Checking…
              </span>
            )}
            {health.status === "healthy" && (
              <span className="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-800">
                <span className="h-2 w-2 rounded-full bg-emerald-700" />
                {health.data.status}
              </span>
            )}
            {health.status === "error" && (
              <span className="inline-flex items-center gap-1.5 text-xs font-medium text-red-800">
                <span className="h-2 w-2 rounded-full bg-red-700" />
                unreachable
              </span>
            )}
          </div>

          {health.status === "healthy" && (
            <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-stone-600">Service</dt>
                <dd className="font-mono break-all">{health.data.service}</dd>
              </div>
              <div>
                <dt className="text-stone-600">Environment</dt>
                <dd className="font-mono break-all">
                  {health.data.environment}
                </dd>
              </div>
            </dl>
          )}

          {health.status === "error" && (
            <p className="mt-2 text-xs text-red-800">{health.message}</p>
          )}
        </div>
      </section>
    </main>
  );
}
