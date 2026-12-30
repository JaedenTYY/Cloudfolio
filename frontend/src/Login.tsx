import { useState } from "react";
import { request, message, type Session } from "./lib/api";
import { passwordStrength } from "./lib/password";

function Icon({ name }: { name: "mail" | "lock" | "show" | "hide" | "arrow" }) {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {name === "mail" && (
        <>
          <rect x="2" y="4.5" width="20" height="15" rx="3" />
          <path d="m3 6 9 7 9-7" />
        </>
      )}
      {name === "lock" && (
        <>
          <rect x="4" y="10" width="16" height="11" rx="2.5" />
          <path d="M7.5 10V7a4.5 4.5 0 1 1 9 0v3M12 15v2" />
        </>
      )}
      {name === "arrow" && <path d="M4 12h16m-6-6 6 6-6 6" />}
      {(name === "show" || name === "hide") && (
        <>
          <path d="M2 12S6 5 12 5s10 7 10 7-4 7-10 7S2 12 2 12Z" />
          <circle cx="12" cy="12" r="3" />
          {name === "hide" && <path d="M3 3l18 18" />}
        </>
      )}
    </svg>
  );
}

function Meter({ level, hint }: ReturnType<typeof passwordStrength>) {
  return (
    <div id="password-guidance" className="mt-3 text-sm" aria-live="polite">
      <div className="flex items-center justify-between">
        <span className="text-stone-600">Password strength</span>
        <strong
          className={
            [
              "text-stone-500",
              "text-red-700",
              "text-amber-800",
              "text-emerald-800",
            ][level]
          }
        >
          {["", "Weak", "Fair", "Strong"][level]}
        </strong>
      </div>
      <div
        className="my-2 flex gap-1.5"
        role="meter"
        aria-label="Password strength"
        aria-valuemin={0}
        aria-valuemax={3}
        aria-valuenow={level}
      >
        {[1, 2, 3].map((step) => (
          <span
            key={step}
            className={
              "h-1.5 flex-1 rounded-full " +
              (step > level
                ? "bg-stone-200"
                : ["", "bg-red-500", "bg-amber-500", "bg-emerald-600"][level])
            }
          />
        ))}
      </div>
      <p className="min-h-10 text-[.82rem] leading-5 text-stone-600">{hint}</p>
    </div>
  );
}

export function Login({
  onLogin,
  resume,
  onCancel,
}: {
  onLogin: (s: Session) => void;
  resume?: Session;
  onCancel?: () => void;
}) {
  const email = resume?.email;
  const [register, setRegister] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [visible, setVisible] = useState(false);
  const [address, setAddress] = useState(email ?? "");
  const [password, setPassword] = useState("");
  const strength = register ? passwordStrength(password, address) : null;

  return (
    <form
      className="w-full max-w-[25rem] text-[#153d34]"
      onSubmit={async (e) => {
        e.preventDefault();
        if (busy || (strength && strength.level < 2)) return;
        const data = { email: address, password };
        setBusy(true);
        setError("");
        try {
          const preAuth = await request<Pick<Session, "csrfToken">>("csrf");
          if (register) {
            await request("register", "POST", data, preAuth);
            setRegister(false);
          }
          const session = await request<Session>(
            "login",
            "POST",
            data,
            preAuth,
          );
          if (resume && resume.userId !== session.userId) {
            setError("Only the original account can resume this draft.");
            return;
          }
          onLogin(session);
        } catch (err) {
          setError(message(err));
        } finally {
          setBusy(false);
          setVisible(false);
        }
      }}
    >
      <h1 className="font-serif text-[clamp(2.45rem,3.7vw,3.4rem)] leading-[1.06] tracking-[-.045em]">
        {email
          ? "Sign in to resume"
          : register
            ? "Join CloudFolio"
            : "Welcome back"}
      </h1>
      <p className="mt-3 text-stone-600">
        {email
          ? "Your session ended. Your unsaved edits are still here."
          : register
            ? "Start with a private portfolio draft."
            : "Sign in to manage your portfolio."}
      </p>
      <fieldset disabled={busy} className="mt-8 grid min-w-0 gap-5">
        <div>
          <label htmlFor="auth-email">Email</label>
          <div className="relative mt-2">
            <span className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-stone-500">
              <Icon name="mail" />
            </span>
            <input
              id="auth-email"
              name="email"
              type="email"
              required
              autoComplete="email"
              placeholder="you@example.com"
              value={address}
              onChange={(e) => {
                setAddress(e.target.value);
                setError("");
              }}
              readOnly={!!email}
              className="h-[3.25rem] rounded-xl pl-12 read-only:bg-stone-100"
            />
          </div>
        </div>
        <div>
          <label htmlFor="auth-password">Password</label>
          <div className="relative mt-2">
            <span className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-stone-500">
              <Icon name="lock" />
            </span>
            <input
              id="auth-password"
              autoFocus={!!email}
              type={visible ? "text" : "password"}
              name="password"
              autoComplete={register ? "new-password" : "current-password"}
              required
              aria-describedby={register ? "password-guidance" : undefined}
              value={password}
              onChange={(e) => {
                setPassword(e.target.value);
                setError("");
              }}
              placeholder={
                register ? "Create a password" : "Enter your password"
              }
              className="h-[3.25rem] rounded-xl px-12"
            />
            <button
              className="absolute top-1/2 right-1 grid size-11 -translate-y-1/2 place-items-center rounded-lg text-stone-500 hover:text-emerald-900"
              type="button"
              aria-label={visible ? "Hide password" : "Show password"}
              onClick={() => setVisible(!visible)}
            >
              <Icon name={visible ? "hide" : "show"} />
            </button>
          </div>
          {strength && <Meter {...strength} />}
        </div>
        {error && (
          <p
            role="alert"
            className="rounded-lg bg-red-50 p-3 text-sm text-red-800"
          >
            {error}
          </p>
        )}
        <button
          className="primary mt-1 flex h-[3.25rem] items-center justify-center gap-3 rounded-xl text-base"
          disabled={busy || (!!strength && strength.level < 2)}
        >
          {busy ? "Please wait…" : register ? "Create account" : "Sign in"}
          {!busy && <Icon name="arrow" />}
        </button>
      </fieldset>
      <p className="mt-3 text-center text-xs text-stone-600">
        Sessions expire after one hour.
      </p>
      {onCancel ? (
        <button
          type="button"
          disabled={busy}
          onClick={onCancel}
          className="action mx-auto mt-6 block"
        >
          Back to sign in
        </button>
      ) : (
        <p className="mt-7 border-t border-stone-200 pt-6 text-center text-sm text-stone-600">
          {register ? "Already have an account?" : "New to CloudFolio?"}{" "}
          <button
            type="button"
            disabled={busy}
            className="action"
            onClick={() => {
              setRegister(!register);
              setPassword("");
              setVisible(false);
              setError("");
            }}
          >
            {register ? "Sign in" : "Create account"}
          </button>
        </p>
      )}
    </form>
  );
}
