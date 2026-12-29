import {
  render,
  screen,
  fireEvent,
  cleanup,
  waitFor,
} from "@testing-library/react";
import { afterEach, it, expect, vi } from "vitest";
import App from "./App";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  history.replaceState(null, "", "/");
});
const user = { email: "ada@example.org", userId: "ada", csrfToken: "token" };
const p = {
  profile: { displayName: "Ada", headline: "Developer", imageId: null },
  skills: ["Go"],
  bio: "Hello",
  projects: [],
  links: [],
  education: [],
  experience: [],
};
const draft = { draftId: "d", revision: 1, portfolio: p, publishedSlug: null };
const json = (data: unknown, status = 200) => Response.json(data, { status });

it("registers then signs in and opens a blank editor", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json({ code: "unauthenticated" }, 401))
    .mockResolvedValueOnce(json(user, 201))
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json({ code: "not_found" }, 404));
  render(<App />);
  fireEvent.click(await screen.findByText("Create account"));
  fireEvent.change(screen.getByLabelText("Email"), {
    target: { value: user.email },
  });
  fireEvent.change(screen.getByLabelText("Password"), {
    target: { value: "example-only" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Create account" }));
  expect(await screen.findByText("New draft")).toBeInTheDocument();
  expect(mock.mock.calls.map((c) => c[0])).toEqual([
    "/api/v1/me",
    "/api/v1/register",
    "/api/v1/login",
    "/api/v1/portfolio",
  ]);
});

it("previews edits and preserves them on revision conflict", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(
      json({ code: "revision_conflict", error: "Conflict" }, 409),
    );
  render(<App />);
  const field = await screen.findByLabelText("Display name");
  fireEvent.change(field, { target: { value: "Grace" } });
  expect(screen.getByText("Grace")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByRole("alert");
  expect(field).toHaveValue("Grace");
  expect(new Headers(mock.mock.calls[2][1]?.headers).get("X-CSRF-Token")).toBe(
    "token",
  );
});

it("uploads the original file then saves only its ID", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ imageId: "pic" }, 201))
    .mockResolvedValueOnce(json({ ...draft, revision: 2 }));
  render(<App />);
  const file = new File(["example"], "avatar.png", { type: "image/png" });
  fireEvent.change(await screen.findByLabelText("Upload image"), {
    target: { files: [file] },
  });
  await screen.findByText("Replace image");
  expect(mock.mock.calls[2][1]?.body).toBe(file);
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByText("Draft saved.");
  expect(String(mock.mock.calls[3][1]?.body)).toContain('"imageId":"pic"');
});

it("publishes the current version and links the public page", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(
      json({ ...draft, revision: 2, publishedSlug: "ada" }),
    );
  render(<App />);
  fireEvent.change(await screen.findByLabelText("Public address"), {
    target: { value: "ada" },
  });
  fireEvent.click(screen.getByText("Publish"));
  await waitFor(() =>
    expect(screen.getByText(/View \/p/)).toHaveAttribute("href", "/p/ada"),
  );
  expect(mock.mock.calls[2][0]).toBe("/api/v1/portfolio/publish");
});

it("fetches only public data on a direct visit", async () => {
  history.replaceState(null, "", "/p/ada");
  const mock = vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(json(p));
  render(<App />);
  expect(await screen.findByText("Ada")).toBeInTheDocument();
  expect(mock.mock.calls.map((c) => c[0])).toEqual(["/api/v1/public/ada"]);
});
