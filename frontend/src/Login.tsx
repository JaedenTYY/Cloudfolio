import { useState } from "react";
import { request, message, type Session } from "./lib/api";
export function Login({
  onLogin,
  email,
}: {
  onLogin: (s: Session) => void;
  email?: string;
}) {
  const [register, setRegister] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <form
      className="grid w-full max-w-sm gap-5"
      onSubmit={async (e) => {
        e.preventDefault();
        const data = Object.fromEntries(new FormData(e.currentTarget));
        setBusy(true);
        setError("");
        try {
          const preAuth = await request<Pick<Session, "csrfToken">>("csrf");
          if (register) {
            await request("register", "POST", data, preAuth);
            setRegister(false);
          }
          onLogin(await request<Session>("login", "POST", data, preAuth));
        } catch (err) {
          setError(message(err));
        } finally {
          setBusy(false);
        }
      }}
    >
      <h1 className="font-serif text-4xl tracking-tight">
        {email
          ? "Sign in to resume"
          : register
            ? "Create your account"
            : "Welcome back"}
      </h1>
      <p className="text-stone-600">
        {email
          ? "Your unsaved changes are still here."
          : register
            ? "Start a private draft and publish when ready."
            : "Sign in to edit your portfolio."}
      </p>
      <label>
        Email
        <input
          name="email"
          type="email"
          required
          autoComplete="email"
          defaultValue={email}
          readOnly={!!email}
        />
      </label>
      <label>
        Password
        <input
          type="password"
          name="password"
          autoComplete={register ? "new-password" : "current-password"}
          required
          minLength={8}
          placeholder="At least 8 characters"
        />
      </label>
      {error && (
        <p role="alert" className="text-red-800">
          {error}
        </p>
      )}
      <button disabled={busy} className="primary">
        {busy ? "Please wait…" : register ? "Create account" : "Sign in"}
      </button>
      {!email && (
        <p className="text-center text-sm">
          {register ? "Already a member?" : "New to CloudFolio?"}{" "}
          <button
            disabled={busy}
            type="button"
            className="action"
            onClick={() => {
              setRegister(!register);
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
