import {
  act,
  render,
  screen,
  fireEvent,
  cleanup,
  waitFor,
  within,
} from "@testing-library/react";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import App from "./App";
import { suggestedSlug, validSlug } from "./lib/portfolio";
import { downloadResume } from "./lib/resumePdf";

vi.mock("./lib/resumePdf", () => ({ downloadResume: vi.fn() }));

beforeEach(() => {
  // jsdom has no canvas. The browser walkthrough decodes the exported PNG.
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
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
  const field = screen.getByLabelText("Password");
  const submit = screen.getByRole("button", { name: "Create account" });
  const meter = screen.getByRole("meter", { name: "Password strength" });
  expect(meter).toHaveAttribute("aria-valuenow", "0");
  for (const value of [
    "maple42",
    "Password12345678!",
    user.email,
    "abcdeabcdeabcde",
    "🍏".repeat(65),
  ]) {
    fireEvent.change(field, { target: { value } });
    expect(screen.getByText("Weak")).toBeInTheDocument();
    expect(submit).toBeDisabled();
  }
  expect(mock).toHaveBeenCalledTimes(1);
  fireEvent.click(screen.getByRole("button", { name: "Show password" }));
  expect(field).toHaveAttribute("type", "text");
  fireEvent.click(screen.getByRole("button", { name: "Hide password" }));
  expect(field).toHaveAttribute("type", "password");
  fireEvent.change(field, { target: { value: "maple-42" } });
  expect(screen.getByText("Fair")).toBeInTheDocument();
  expect(submit).toBeEnabled();
  fireEvent.change(field, { target: { value: "maple-orbit-forest-739" } });
  expect(screen.getByText("Strong")).toBeInTheDocument();
  expect(meter).toHaveAttribute("aria-valuenow", "3");
  fireEvent.click(submit);
  expect(await screen.findByLabelText("Bio")).toHaveValue("");
  expect(screen.queryByText("New draft")).toBeNull();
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

it("locks at expiry and preserves edits even on a device two hours fast", async () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date("2026-12-31T02:00:00Z"));
  const expiresAt = Date.parse("2026-12-31T01:00:00Z") / 1000;
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json({ ...user, expiresAt, expiresIn: 3600 }))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ csrfToken: "pre-auth" }))
    .mockResolvedValueOnce(
      json({ ...user, expiresAt: expiresAt + 3600, expiresIn: 3600 }),
    );
  await act(async () => {
    render(<App />);
  });
  fireEvent.change(screen.getByLabelText("Display name"), {
    target: { value: "Unsaved name" },
  });
  const localEnd = new Date(Date.now() + 3600000).toLocaleTimeString([], {
    hour: "numeric",
    minute: "2-digit",
  });
  expect(screen.getByText(/Session ends at/).textContent).toContain(localEnd);
  await act(() => vi.advanceTimersByTimeAsync(3599999));
  expect(screen.getByDisplayValue("Unsaved name")).toBeInTheDocument();
  await act(() => vi.advanceTimersByTimeAsync(1));
  expect(screen.queryByLabelText("Display name")).toBeNull();
  expect(screen.getByText("Sign in to resume")).toBeInTheDocument();
  expect(screen.getByLabelText("Email")).toHaveAttribute("readonly");
  expect(screen.getByLabelText("Password")).toHaveFocus();
  expect(screen.queryByRole("meter")).toBeNull();
  fireEvent.change(screen.getByLabelText("Password"), {
    target: { value: "oldpass1" },
  });
  await act(async () => {
    fireEvent.click(screen.getByText("Sign in"));
  });
  expect(screen.getByLabelText("Display name")).toHaveValue("Unsaved name");
  expect(mock).toHaveBeenCalledTimes(4);
  vi.spyOn(window, "confirm")
    .mockReturnValueOnce(false)
    .mockReturnValueOnce(true);
  await act(() => vi.advanceTimersByTimeAsync(3600000));
  fireEvent.click(screen.getByText("Back to sign in"));
  expect(screen.getByText("Sign in to resume")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Back to sign in"));
  expect(screen.getByText("Welcome back")).toBeInTheDocument();
});

it("locks a suspended résumé preview and restores it after sign-in", async () => {
  const now = Date.now();
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json({ ...user, expiresIn: 30 }))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ csrfToken: "pre-auth" }))
    .mockResolvedValueOnce(json({ ...user, userId: "other" }))
    .mockResolvedValueOnce(json({ csrfToken: "pre-auth" }))
    .mockResolvedValueOnce(json({ ...user, expiresIn: 3600 }));
  render(<App />);
  fireEvent.click(await screen.findByText("Create résumé PDF"));
  fireEvent.change(screen.getByLabelText(/Contact line/), {
    target: { value: "Work phone" },
  });
  vi.spyOn(Date, "now").mockReturnValue(now + 60000);
  fireEvent(document, new Event("visibilitychange"));
  expect(screen.getByText("Sign in to resume")).toBeInTheDocument();
  expect(screen.queryByRole("article")).toBeNull();
  fireEvent.change(screen.getByLabelText("Password"), {
    target: { value: "oldpass1" },
  });
  fireEvent.click(screen.getByText("Sign in"));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "original account",
  );
  expect(screen.queryByRole("article")).toBeNull();
  fireEvent.click(screen.getByText("Sign in"));
  expect(await screen.findByRole("article")).toHaveTextContent("Work phone");
});

it("keeps revision numbers private and saves multiline bios and project descriptions", async () => {
  const bio = "First paragraph.\n\nSecond paragraph.";
  const description = "First line.\nSecond line.";
  const project = { title: "Reader", description: "", url: "", imageId: null };
  const portfolio = { ...p, projects: [project] };
  const saved = { ...p, bio, projects: [{ ...project, description }] };
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json({ ...draft, revision: 4, portfolio }))
    .mockResolvedValueOnce(json({ ...draft, revision: 5, portfolio: saved }));
  render(<App />);
  const field = await screen.findByLabelText("Bio");
  expect(screen.queryByText(/\bv4\b/i)).toBeNull();
  expect(
    screen.getByRole("region", { name: "Private preview" }),
  ).toHaveAttribute("tabindex", "0");
  fireEvent.click(screen.getByText("projects", { selector: "summary" }));
  const details = screen.getByLabelText("Description");
  for (const input of [field, details]) {
    expect(input.tagName).toBe("TEXTAREA");
    expect(input).toHaveClass("resize-none", "field-sizing-content");
  }
  fireEvent.change(field, { target: { value: bio } });
  fireEvent.change(details, { target: { value: description } });
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByText("Draft saved.");
  expect(JSON.parse(String(mock.mock.calls[2][1]?.body))).toEqual({
    draftId: "d",
    revision: 4,
    portfolio: saved,
  });
  expect(screen.queryByText(/\bv5\b/i)).toBeNull();
  fireEvent.change(field, { target: { value: "New bio" } });
  expect(screen.queryByText("Draft saved.")).toBeNull();
  expect(screen.getByText("Unsaved")).toBeInTheDocument();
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
  // The replacement renders before the cleanup effect sends its request.
  await waitFor(() =>
    expect(mock.mock.calls[4]?.[0]).toBe("/api/v1/images/first"),
  );
  expect(mock.mock.calls[4][1]?.method).toBe("DELETE");
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByText("Draft saved.");
  expect(String(mock.mock.calls[5][1]?.body)).toContain('"imageId":"pic"');
});

it("suggests valid addresses for short, accented and non-Latin names", () => {
  expect(suggestedSlug("  ")).toBe("");
  expect(suggestedSlug("  Zoë O’Neill – Lim ")).toBe("zoe-oneill-lim");
  expect(suggestedSlug("Li")).toBe("li-portfolio");
  expect(suggestedSlug("Łukasz Straße")).toBe("lukasz-strasse");
  for (const name of [
    "蔡伟明",
    "مريم",
    "x".repeat(39) + " y",
    "A".repeat(80),
  ]) {
    expect(validSlug(suggestedSlug(name))).toBe(true);
  }
});

it("follows display name edits until the owner chooses an address", async () => {
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft));
  render(<App />);
  const name = await screen.findByLabelText("Display name");
  const address = screen.getByLabelText("Public address");
  fireEvent.change(name, { target: { value: "Ada Lim" } });
  expect(address).toHaveValue("ada-lim");
  fireEvent.change(address, { target: { value: "custom" } });
  fireEvent.change(name, { target: { value: "Grace Lim" } });
  expect(address).toHaveValue("custom");
  fireEvent.click(screen.getByText("Use my name"));
  expect(address).toHaveValue("grace-lim");
  fireEvent.change(name, { target: { value: "Grace Tan" } });
  expect(address).toHaveValue("grace-tan");
});

it("keeps the live link on a cancelled or taken rename, then changes and removes sharing", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json({ ...draft, publishedSlug: "original" }))
    .mockResolvedValueOnce(json({ code: "slug_taken", error: "Taken" }, 409))
    .mockResolvedValueOnce(
      json({ ...draft, revision: 2, publishedSlug: "updated" }),
    )
    .mockResolvedValueOnce(json({ ...draft, revision: 3 }));
  vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValue(true);
  render(<App />);
  const address = await screen.findByLabelText("Public address");
  const update = screen.getByText("Update live page");
  expect(address).toHaveValue("original");
  fireEvent.change(address, { target: { value: "taken" } });
  fireEvent.click(update);
  expect(mock).toHaveBeenCalledTimes(2);
  fireEvent.click(update);
  expect(await screen.findByText(/address is taken/)).toHaveAttribute(
    "aria-live",
    "polite",
  );
  expect(
    screen.getByRole("img", { name: /QR code.*original/ }),
  ).toBeInTheDocument();
  fireEvent.change(address, { target: { value: "updated" } });
  fireEvent.click(update);
  expect(
    await screen.findByRole("img", { name: /QR code.*updated/ }),
  ).toBeInTheDocument();
  expect(screen.queryByRole("link", { name: /original/ })).toBeNull();
  fireEvent.click(screen.getByText("Unpublish"));
  await screen.findByText("Portfolio unpublished.");
  expect(screen.queryByRole("img", { name: /QR code/ })).toBeNull();
  expect(screen.queryByText("Copy live link")).toBeNull();
});

it("keeps toolbar controls named and returns focus when dismissing the account menu", async () => {
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft));
  render(<App />);
  expect(await screen.findByRole("link", { name: "Share" })).toHaveAttribute(
    "href",
    "#share",
  );
  expect(
    screen.getByRole("button", { name: "Create résumé PDF" }),
  ).toBeEnabled();
  const account = screen.getByLabelText("Account");
  fireEvent.click(account);
  const logout = screen.getByRole("button", { name: "Sign out" });
  logout.focus();
  fireEvent.keyDown(logout, { key: "Escape" });
  expect(account).toHaveFocus();
  expect(account.closest("details")).not.toHaveAttribute("open");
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
  expect(await screen.findByLabelText("Public address")).toHaveValue("ada");
  expect(screen.queryByRole("img", { name: /QR code/ })).toBeNull();
  fireEvent.click(screen.getByText("Publish"));
  await waitFor(() =>
    expect(screen.getByRole("link", { name: /\/p\// })).toHaveAttribute(
      "href",
      "/p/ada",
    ),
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

it("changes the password, keeps unsaved edits and uses the new session", async () => {
  const renewed = { ...user, csrfToken: "renewed" };
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(
      json(
        {
          code: "wrong_password",
          error: "Your current password is incorrect.",
        },
        400,
      ),
    )
    .mockResolvedValueOnce(json(renewed))
    .mockResolvedValueOnce(json({ ...draft, revision: 2 }));
  render(<App />);
  fireEvent.change(await screen.findByLabelText("Display name"), {
    target: { value: "Unsaved name" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Change password" }));
  const type = (label: string, value: string) =>
    fireEvent.change(screen.getByLabelText(label), { target: { value } });
  const submit = screen.getByRole("button", { name: "Change password" });
  expect(screen.getByLabelText("Current password")).toHaveFocus();
  type("Current password", "maple-42");
  type("New password", "maple-42");
  type("Repeat new password", "maple-42");
  expect(screen.getByRole("alert")).toHaveTextContent("different");
  expect(submit).toBeDisabled();
  type("New password", "short");
  type("Repeat new password", "short");
  expect(submit).toBeDisabled();
  type("New password", "river-stone-77");
  expect(screen.getByRole("alert")).toHaveTextContent("match");
  expect(submit).toBeDisabled();
  type("Repeat new password", "river-stone-77");
  expect(screen.queryByRole("alert")).toBeNull();
  expect(mock).toHaveBeenCalledTimes(2);
  fireEvent.click(submit);
  expect(await screen.findByText(/password is incorrect/)).toBeInTheDocument();
  fireEvent.click(submit);
  expect(await screen.findByText("Password changed")).toBeInTheDocument();
  expect(screen.queryByLabelText("New password")).toBeNull();
  fireEvent.click(screen.getByText("Back to editor"));
  expect(mock.mock.calls[3][0]).toBe("/api/v1/password");
  expect(JSON.parse(String(mock.mock.calls[3][1]?.body))).toEqual({
    currentPassword: "maple-42",
    newPassword: "river-stone-77",
  });
  expect(screen.getByLabelText("Display name")).toHaveValue("Unsaved name");
  fireEvent.click(screen.getByText("Save draft"));
  await waitFor(() => expect(mock).toHaveBeenCalledTimes(5));
  expect(new Headers(mock.mock.calls[4][1]?.headers).get("X-CSRF-Token")).toBe(
    "renewed",
  );
});

it("asks for sign-in when the session ends while changing the password", async () => {
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ code: "unauthenticated" }, 401));
  render(<App />);
  await screen.findByLabelText("Display name");
  fireEvent.click(screen.getByRole("button", { name: "Change password" }));
  for (const [label, value] of [
    ["Current password", "maple-42"],
    ["New password", "river-stone-77"],
    ["Repeat new password", "river-stone-77"],
  ])
    fireEvent.change(screen.getByLabelText(label), { target: { value } });
  fireEvent.click(screen.getByRole("button", { name: "Change password" }));
  expect(await screen.findByText("Sign in to resume")).toBeInTheDocument();
  expect(screen.queryByLabelText("New password")).toBeNull();
});

it("keeps the edited public address when saving a draft", async () => {
  const old = { ...draft, publishedSlug: "older-name" };
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(old))
    .mockResolvedValueOnce(json({ ...old, revision: 2 }));
  render(<App />);
  const address = await screen.findByLabelText("Public address");
  fireEvent.change(screen.getByLabelText("Display name"), {
    target: { value: "Grace" },
  });
  expect(address).toHaveValue("older-name");
  fireEvent.change(address, { target: { value: "new-name" } });
  fireEvent.click(screen.getByText("Save draft"));
  await screen.findByText("Draft saved.");
  expect(address).toHaveValue("new-name");
  expect(screen.getByRole("link", { name: /\/p\// })).toHaveAttribute(
    "href",
    "/p/older-name",
  );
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

it("saves ordered months and an ongoing education in the existing period fields", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft))
    .mockResolvedValueOnce(json({ ...draft, revision: 2 }));
  render(<App />);
  await screen.findByLabelText("Display name");
  const click = (name: string | RegExp) =>
    fireEvent.click(screen.getByRole("button", { name }));
  const add = (label: string) => {
    fireEvent.click(screen.getByText(label, { selector: "summary" }));
    click("+ Add " + label);
    const row = within(screen.getByRole("group", { name: label + " 1" }));
    const start = row.getByRole("button", { name: /^Start date/ });
    const end = row.getByRole("button", { name: /^End date/ });
    expect(end).toBeDisabled();
    fireEvent.click(start);
    if (label === "education") {
      click("Next year");
      click("Jan");
      fireEvent.click(end);
      expect(screen.getByText("Present")).toBeDisabled();
      fireEvent.click(start);
    }
    fireEvent.change(screen.getByLabelText("Start year"), {
      target: { value: "2024" },
    });
    click("Apr");
    expect(start).toHaveFocus();
    expect(start).toHaveTextContent("Apr 2024");
    fireEvent.click(end);
  };
  add("experience");
  expect(screen.getByText("Mar")).toBeDisabled();
  expect(screen.getByLabelText("Previous year")).toBeDisabled();
  expect(screen.getByText("Apr")).toBeEnabled();
  click("Next year");
  click("Feb");
  click(/^Start date/);
  click("Next year");
  expect(screen.getByText("Mar")).toBeDisabled();
  fireEvent.keyDown(screen.getByLabelText("Start year"), { key: "Escape" });
  expect(screen.queryByLabelText("Start year")).toBeNull();
  add("education");
  click("Present");
  expect(screen.getByRole("article")).toHaveTextContent("Apr 2024 – Present");
  click("Save draft");
  await screen.findByText("Draft saved.");
  const saved = JSON.parse(String(mock.mock.calls[2][1]?.body)).portfolio;
  expect(saved.experience[0].period).toBe("Apr 2024 – Feb 2025");
  expect(saved.education[0].period).toBe("Apr 2024 – Present");
});

it("keeps legacy periods until explicitly changed and can clear either a range or its end", async () => {
  const portfolio = {
    ...p,
    experience: [
      { role: "Writer", company: "Press", period: "Summer placement" },
    ],
    education: [
      { school: "Sunway", qualification: "BSc", period: "2024–2027" },
    ],
  };
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json({ ...draft, portfolio }));
  render(<App />);
  await screen.findByLabelText("Display name");
  fireEvent.click(screen.getByText("education", { selector: "summary" }));
  fireEvent.click(screen.getByRole("button", { name: /End date 2027/ }));
  expect(screen.getByLabelText("End year")).toHaveValue("2027");
  expect(screen.getByText("Save draft")).toBeDisabled();
  fireEvent.click(screen.getByText("Clear end"));
  expect(screen.getByRole("article")).toHaveTextContent("Sunway · 2024");
  fireEvent.click(screen.getByRole("button", { name: /Start date 2024/ }));
  fireEvent.click(screen.getByText("Clear dates"));
  expect(screen.getByRole("article")).not.toHaveTextContent("2024");
  expect(screen.getByRole("article")).toHaveTextContent("Summer placement");
});

it("exports only selected draft text and discards contact details on return", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(
      json({
        ...draft,
        portfolio: {
          ...p,
          links: [{ label: "GitHub", url: "https://example.org/ada" }],
          experience: [
            {
              role: "Engineer",
              company: "Example Labs",
              period: "Jan 2024 - May 2026",
            },
          ],
          projects: [
            { title: " ", description: "", url: "", imageId: "private" },
          ],
        },
      }),
    );
  const print = vi.spyOn(window, "print").mockImplementation(() => {});
  render(<App />);
  fireEvent.change(await screen.findByLabelText("Display name"), {
    target: { value: "Grace" },
  });
  fireEvent.click(screen.getByText("Create résumé PDF"));
  const preview = screen.getByRole("article", { name: "Résumé preview" });
  expect(preview).toHaveTextContent("Grace");
  expect(preview).toHaveTextContent("Jan 2024 - May 2026");
  expect(preview).not.toHaveTextContent(user.email);
  expect(preview).not.toHaveTextContent(/GitHub|Projects|Education/);
  expect(preview.querySelector("img")).toBeNull();
  fireEvent.click(screen.getByLabelText("Skills"));
  fireEvent.click(screen.getByLabelText("Links"));
  fireEvent.change(screen.getByLabelText(/Contact line/), {
    target: { value: "work@example.com" },
  });
  expect(preview).not.toHaveTextContent("Go");
  expect(preview).toHaveTextContent("https://example.org/ada");
  expect(preview).toHaveTextContent("work@example.com");
  fireEvent.click(screen.getByText("Download PDF"));
  await waitFor(() => expect(downloadResume).toHaveBeenCalledOnce());
  expect(downloadResume).toHaveBeenCalledWith({
    name: "Grace",
    headline: "Developer",
    contact: "work@example.com",
    sections: [
      { heading: "Summary", rows: [["", "Hello"]] },
      {
        heading: "Experience",
        rows: [["Engineer", "Example Labs | Jan 2024 - May 2026"]],
      },
      { heading: "Links", rows: [["", "GitHub | https://example.org/ada"]] },
    ],
  });
  expect(print).not.toHaveBeenCalled();
  fireEvent.change(screen.getByLabelText(/Contact line/), {
    target: { value: "林" },
  });
  expect(screen.queryByText("Download PDF")).toBeNull();
  fireEvent.click(screen.getByText("Print to PDF"));
  expect(print).toHaveBeenCalledOnce();
  fireEvent.click(screen.getByText(/Back to editor/));
  expect(screen.getByLabelText("Display name")).toHaveValue("Grace");
  fireEvent.click(screen.getByText("Create résumé PDF"));
  expect(screen.getByLabelText(/Contact line/)).toHaveValue("");
  for (const name of ["Skills", "Summary", "Experience"])
    fireEvent.click(screen.getByLabelText(name));
  expect(screen.getByText("Download PDF")).toBeDisabled();
  expect(mock).toHaveBeenCalledTimes(2);
});

it("keeps the preview and offers printing if PDF generation fails", async () => {
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft));
  vi.mocked(downloadResume).mockRejectedValueOnce(new Error("unavailable"));
  render(<App />);
  fireEvent.click(await screen.findByText("Create résumé PDF"));
  fireEvent.click(screen.getByText("Download PDF"));
  expect(await screen.findByText("Print to PDF")).toBeEnabled();
  expect(
    screen.getByRole("article", { name: "Résumé preview" }),
  ).toHaveTextContent("Ada");
});

it("identifies the field preventing a save or publication before sending a request", async () => {
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json(draft));
  render(<App />);
  const address = await screen.findByLabelText("Public address");
  fireEvent.change(address, { target: { value: "bad--address" } });
  expect(address).toHaveAttribute("aria-invalid", "true");
  expect(screen.getByText("Publish")).toBeDisabled();
  const name = screen.getByLabelText("Display name");
  fireEvent.change(name, { target: { value: " " } });
  expect(name).toHaveAccessibleDescription("Enter a display name in Profile.");
  const save = screen.getByText("Save draft");
  expect(save).toBeDisabled();
  fireEvent.change(name, { target: { value: "Maya" } });
  fireEvent.click(screen.getByText("+ Add project"));
  expect(save).toBeEnabled();
  const url = screen.getByLabelText("URL");
  for (const value of [
    "javascript:bad",
    "https://name@example.org",
    "https://",
  ]) {
    fireEvent.change(url, { target: { value } });
    expect(url).toHaveAttribute("aria-invalid", "true");
    expect(save).toBeDisabled();
  }
  fireEvent.change(url, { target: { value: "https://example.org/project" } });
  expect(save).toBeEnabled();
  fireEvent.click(screen.getByText("+ Add link"));
  expect(screen.getByText(/address for link 1/)).toBeInTheDocument();
  expect(save).toBeDisabled();
  expect(mock).toHaveBeenCalledTimes(2);
});

it("shares only the published slug while its replacement is being typed", async () => {
  const image = vi
    .spyOn(HTMLCanvasElement.prototype, "toDataURL")
    .mockReturnValue("data:image/png;base64,AA==");
  const download = vi
    .spyOn(HTMLAnchorElement.prototype, "click")
    .mockImplementation(() => {});
  vi.spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(json(user))
    .mockResolvedValueOnce(json({ ...draft, publishedSlug: "original" }));
  const writeText = vi.fn().mockResolvedValue(undefined);
  vi.stubGlobal("navigator", { clipboard: { writeText } });
  try {
    render(<App />);
    fireEvent.change(await screen.findByLabelText("Public address"), {
      target: { value: "replacement" },
    });
    fireEvent.click(screen.getByText("Download QR"));
    expect(image).toHaveBeenCalledWith("image/png");
    expect(download.mock.contexts[0]).toHaveProperty(
      "download",
      "original-qr.png",
    );
    fireEvent.click(screen.getByText("Copy live link"));
    await screen.findByText("Live link copied.");
    expect(writeText).toHaveBeenCalledWith(location.origin + "/p/original");
    writeText.mockRejectedValueOnce(new Error("denied"));
    fireEvent.click(screen.getByText("Copy live link"));
    expect(await screen.findByLabelText("Live link")).toHaveValue(
      location.origin + "/p/original",
    );
  } finally {
    vi.unstubAllGlobals();
  }
});

it("replaces a failed public image without requesting a private image", async () => {
  history.replaceState(null, "", "/p/ada");
  const mock = vi
    .spyOn(globalThis, "fetch")
    .mockResolvedValueOnce(
      json({ ...p, profile: { ...p.profile, imageId: "img1" } }),
    );
  render(<App />);
  const image = within(await screen.findByRole("article")).getByAltText("");
  expect(image).toHaveAttribute("src", "/api/v1/public/ada/images/img1");
  fireEvent.error(image);
  expect(screen.getByText("Image unavailable")).toBeInTheDocument();
  expect(screen.getByText("Ada")).toBeInTheDocument();
  expect(mock).toHaveBeenCalledTimes(1);
});
