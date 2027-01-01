import { useState } from "react";
import { ApiError, message, request, type Session } from "./lib/api";
import { passwordStrength } from "./lib/password";
import PasswordMeter from "./PasswordMeter";

export default function ChangePassword({
  session,
  onChanged,
  onExpired,
  onBack,
}: {
  session: Session;
  onChanged: (s: Session) => void;
  onExpired: () => void;
  onBack: () => void;
}) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [repeat, setRepeat] = useState("");
  const [visible, setVisible] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);
  const strength = passwordStrength(next, session.email);
  const same = !!next && next === current;
  const mismatch = !!repeat && repeat !== next;
  const ready = !!current && strength.level >= 2 && !same && repeat === next;
  const type = visible ? "text" : "password";
  const problem = same
    ? "Choose a password that is different from your current one."
    : mismatch
      ? "The new passwords don’t match."
      : error;

  if (done)
    return (
      <section role="status" className="w-full max-w-[25rem] text-pine">
        <h1 className="font-serif text-[clamp(2.45rem,3.7vw,3.4rem)] leading-[1.06] tracking-[-.045em]">
          Password changed
        </h1>
        <p className="mt-3 mb-8 text-muted">
          Your other devices are signed out. Use the new password next time.
        </p>
        <button autoFocus className="primary h-[3.25rem]" onClick={onBack}>
          Back to editor
        </button>
      </section>
    );

  return (
    <form
      className="w-full max-w-[25rem] text-pine"
      onSubmit={async (e) => {
        e.preventDefault();
        if (busy || !ready) return;
        setBusy(true);
        setError("");
        try {
          onChanged(
            await request<Session>(
              "password",
              "POST",
              { currentPassword: current, newPassword: next },
              session,
            ),
          );
          setDone(true);
        } catch (err) {
          setBusy(false);
          if (
            err instanceof ApiError &&
            ["unauthenticated", "csrf_failed", "account_changed"].includes(
              err.code,
            )
          )
            onExpired();
          else setError(message(err));
        }
      }}
    >
      <h1 className="font-serif text-[clamp(2.45rem,3.7vw,3.4rem)] leading-[1.06] tracking-[-.045em]">
        Change password
      </h1>
      <p className="mt-3 text-muted">
        You stay signed in here. Every other device is signed out.
      </p>
      {/* Lets password managers update the right account. */}
      <input
        className="hidden"
        name="username"
        autoComplete="username"
        value={session.email}
        readOnly
      />
      <fieldset disabled={busy} className="mt-8 grid min-w-0 gap-5">
        <label>
          Current password
          <input
            autoFocus
            type={type}
            autoComplete="current-password"
            required
            value={current}
            onChange={(e) => {
              setCurrent(e.target.value);
              setError("");
            }}
          />
        </label>
        <div>
          <label>
            New password
            <input
              type={type}
              autoComplete="new-password"
              required
              aria-describedby="password-guidance"
              value={next}
              onChange={(e) => {
                setNext(e.target.value);
                setError("");
              }}
            />
          </label>
          <PasswordMeter {...strength} />
        </div>
        <label>
          Repeat new password
          <input
            type={type}
            autoComplete="new-password"
            required
            aria-invalid={mismatch}
            value={repeat}
            onChange={(e) => {
              setRepeat(e.target.value);
              setError("");
            }}
          />
        </label>
        <button
          type="button"
          className="action justify-self-start"
          onClick={() => setVisible(!visible)}
        >
          {visible ? "Hide passwords" : "Show passwords"}
        </button>
        {problem && (
          <p
            role="alert"
            className="rounded-lg bg-red-50 p-3 text-sm text-red-800"
          >
            {problem}
          </p>
        )}
        <button className="primary h-[3.25rem]" disabled={busy || !ready}>
          {busy ? "Please wait…" : "Change password"}
        </button>
        <button type="button" className="action" onClick={onBack}>
          Back to editor
        </button>
      </fieldset>
    </form>
  );
}
