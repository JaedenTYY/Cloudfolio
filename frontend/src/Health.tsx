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
    <main className="grid min-h-svh grid-cols-[minmax(0,1fr)] place-items-center p-6">
      <section className="panel w-full max-w-xl p-6 sm:p-8">
        <Brand />
        <h1 className="mt-6 font-serif text-3xl tracking-tight text-pine">
          Service status
        </h1>
        <div className="mt-5 rounded-xl bg-canvas p-4" aria-live="polite">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="text-sm font-semibold">
              Backend health (/healthz)
            </span>
            {health.status === "loading" && (
              <span className="text-sm font-medium text-amber-800">
                Checking…
              </span>
            )}
            {health.status === "healthy" && (
              <span className="inline-flex items-center gap-1.5 text-sm font-medium text-leaf">
                <span className="h-2 w-2 rounded-full bg-emerald-700" />
                {health.data.status}
              </span>
            )}
            {health.status === "error" && (
              <span className="inline-flex items-center gap-1.5 text-sm font-medium text-red-800">
                <span className="h-2 w-2 rounded-full bg-red-700" />
                unreachable
              </span>
            )}
          </div>

          {health.status === "healthy" && (
            <dl className="mt-3 grid gap-3 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-muted">Service</dt>
                <dd className="font-mono break-all">{health.data.service}</dd>
              </div>
              <div>
                <dt className="text-muted">Environment</dt>
                <dd className="font-mono break-all">
                  {health.data.environment}
                </dd>
              </div>
            </dl>
          )}

          {health.status === "error" && (
            <p className="mt-2 text-sm text-red-800">{health.message}</p>
          )}
        </div>
      </section>
    </main>
  );
}
