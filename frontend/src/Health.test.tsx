import { render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import Health from "./Health.tsx";

describe("App", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("renders CloudFolio heading and displays healthy backend status", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(
      new Response(
        JSON.stringify({
          status: "ok",
          service: "cloudfolio",
          environment: "development",
          timestamp: "2026-01-01T00:00:00Z",
        }),
        {
          status: 200,
          headers: { "Content-Type": "application/json" },
        },
      ),
    );

    render(<Health />);

    expect(
      screen.getByRole("heading", { name: "CloudFolio" }),
    ).toBeInTheDocument();

    await waitFor(() => {
      expect(screen.getByText("ok")).toBeInTheDocument();
    });
    expect(screen.getByText("development")).toBeInTheDocument();
  });

  it("displays an error state when the health check fails", async () => {
    vi.spyOn(globalThis, "fetch").mockRejectedValueOnce(
      new Error("Network offline"),
    );

    render(<Health />);

    await waitFor(() => {
      expect(screen.getByText("unreachable")).toBeInTheDocument();
    });
    expect(screen.getByText("Network offline")).toBeInTheDocument();
  });
});
