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
    .mockResolvedValueOnce(json({ csrfToken: "pre-auth" }))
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
    "/api/v1/csrf",
    "/api/v1/register",
    "/api/v1/login",
    "/api/v1/portfolio",
  ]);
  for (const index of [2, 3]) {
    expect(
      new Headers(mock.mock.calls[index][1]?.headers).get("X-CSRF-Token"),
    ).toBe("pre-auth");
  }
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

it("validates, previews and replaces images before saving the final ID", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ imageId: "first" }, 201))
    .mockResolvedValueOnce(json({ imageId: "pic" }, 201))
    .mockResolvedValueOnce(new Response(null, { status: 204 }))
    .mockResolvedValueOnce(json({ ...draft, revision: 2 }));
  render(<App />);
  const upload = await screen.findByLabelText("Upload image");
  const tooLarge = new File([new Uint8Array(2097153)], "large.png", {
    type: "image/png",
  });
  fireEvent.change(upload, { target: { files: [tooLarge] } });
  expect(await screen.findByRole("alert")).toHaveTextContent("2 MB");
  expect(mock).toHaveBeenCalledTimes(2);
  const file = new File(["example"], "avatar.png", { type: "image/png" });
  fireEvent.change(await screen.findByLabelText("Upload image"), {
    target: { files: [file] },
  });
  await screen.findByText("Replace image");
  expect(mock.mock.calls[2][1]?.body).toBe(file);
  expect(screen.getByAltText("Current upload")).toHaveAttribute(
    "src",
    "/api/v1/images/first",
  );
  fireEvent.change(upload, {
    target: {
      files: [new File(["replacement"], "new.png", { type: "image/png" })],
    },
  });
  await waitFor(() =>
    expect(screen.getByAltText("Current upload")).toHaveAttribute(
      "src",
      "/api/v1/images/pic",
    ),
  );
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByText("Draft saved.");
  expect(mock.mock.calls[4][0]).toBe("/api/v1/images/first");
  expect(mock.mock.calls[4][1]?.method).toBe("DELETE");
  expect(String(mock.mock.calls[5][1]?.body)).toContain('"imageId":"pic"');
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

it("keeps the edited public address when saving a draft", async () => {
  const old = { ...draft, publishedSlug: "older-name" };
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(old))
    .mockResolvedValueOnce(json({ ...old, revision: 2 }));
  render(<App />);
  const address = await screen.findByLabelText("Public address");
  fireEvent.change(address, { target: { value: "new-name" } });
  fireEvent.change(screen.getByLabelText("Display name"), {
    target: { value: "Grace" },
  });
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByText("Draft saved.");
  expect(address).toHaveValue("new-name");
  expect(screen.getByText(/View \/p/)).toHaveAttribute("href", "/p/older-name");
});

it("ends an expired local session without asking for a password", async () => {
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ code: "unauthenticated" }, 401));
  render(<App />);
  await screen.findByLabelText("Display name");
  fireEvent.click(screen.getByLabelText("Account"));
  fireEvent.click(screen.getByText("Sign out"));
  expect(await screen.findByText("Welcome back")).toBeInTheDocument();
});
