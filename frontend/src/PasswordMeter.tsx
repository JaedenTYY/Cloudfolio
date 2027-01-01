import type { passwordStrength } from "./lib/password";

export default function PasswordMeter({
  level,
  hint,
}: ReturnType<typeof passwordStrength>) {
  return (
    <div id="password-guidance" className="mt-3 text-sm" aria-live="polite">
      <div className="flex items-center justify-between">
        <span className="text-muted">Password strength</span>
        <strong
          className={
            ["text-muted", "text-red-700", "text-amber-800", "text-leaf"][level]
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
      <p className="min-h-10 text-sm leading-5 text-muted">{hint}</p>
    </div>
  );
}
