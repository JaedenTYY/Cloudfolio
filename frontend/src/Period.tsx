import { useRef, useState } from "react";
import { Icon } from "./Icon";

const months = "Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec".split(" ");
const date = `(?:(?:${months.join("|")}) )?[1-9][0-9]{3}`;
const range = new RegExp(`^(${date})(?: *[-–—] *(${date}|Present))?$`);

// Legacy portfolios can specify just a year. Don't invent a month for display.
function boundary(value: string, last: boolean) {
  const month = months.indexOf(value.slice(0, 3));
  return Number(value.slice(-4)) * 12 + (month < 0 ? (last ? 11 : 0) : month);
}

export default function Period({
  value,
  change,
}: {
  value: string;
  change: (value: string) => void;
}) {
  const [open, setOpen] = useState<"Start" | "End">();
  const [year, setYear] = useState(0);
  const trigger = useRef<HTMLButtonElement>(null);
  const [, start = "", end = ""] = value.trim().match(range) ?? [];
  const now = new Date();
  const current = now.getFullYear();
  const today = current * 12 + now.getMonth();
  const startMonth = start ? boundary(start, false) : 0;
  const endMonth =
    end === "Present" ? today : end ? boundary(end, true) : Infinity;
  const first = open === "End" ? startMonth : 0;
  const last = open === "Start" ? endMonth : Infinity;
  const min = Math.max(Math.min(current - 100, year), Math.floor(first / 12));
  const max = Math.min(Math.max(current + 15, year), Math.floor(last / 12));

  function close() {
    setOpen(undefined);
    trigger.current?.focus();
  }

  function choose(month: string) {
    if (open === "End") change(month ? start + " – " + month : start);
    else change(month && end ? month + " – " + end : month);
    close();
  }

  return (
    <div
      className="grid min-w-0 grid-cols-2 gap-3 text-sm tabular-nums"
      onKeyDown={(e) => {
        if (open && e.key === "Escape") close();
      }}
    >
      {value && !start && (
        <p className="col-span-2 text-muted [overflow-wrap:anywhere]">
          Saved as “{value}”. Select a start date to replace it.{" "}
          <button className="action" onClick={() => change("")}>
            Clear
          </button>
        </p>
      )}
      {(["Start", "End"] as const).map((field) => {
        const selected = field === "Start" ? start : end;
        return (
          <button
            key={field}
            disabled={field === "End" && !start}
            className="grid gap-1.5 rounded-md text-left font-semibold"
            aria-expanded={open === field}
            onClick={(e) => {
              if (open === field) return close();
              trigger.current = e.currentTarget;
              const from = Math.floor(startMonth / 12) || current;
              const to = end ? Math.floor(endMonth / 12) : from;
              setYear(
                field === "Start" ? Math.min(from, to) : Math.max(from, to),
              );
              setOpen(field);
            }}
          >
            {field} date
            <span
              className={`flex min-h-11 items-center justify-between gap-1 rounded-md border bg-white px-2.5 font-normal ${open === field ? "border-leaf ring-1 ring-leaf" : "border-[#b7cac1]"} ${selected ? "text-ink" : "text-muted"}`}
            >
              {selected || "Month, year"}
              <Icon name="calendar" />
            </span>
          </button>
        );
      })}
      {open && (
        <div
          className="reveal col-span-2 rounded-lg border border-line bg-white px-2 pb-2 shadow-panel"
          role="group"
          aria-label={open + " month and year"}
        >
          <div className="flex items-center justify-between border-b border-line py-1">
            <button
              className="year-step"
              aria-label="Previous year"
              disabled={year <= min}
              onClick={() => setYear(year - 1)}
            >
              <Icon name="previous" />
            </button>
            <select
              autoFocus
              aria-label={open + " year"}
              className="h-11 cursor-pointer rounded-md px-3 text-base font-semibold"
              value={year}
              onChange={(e) => setYear(Number(e.target.value))}
            >
              {Array.from({ length: max - min + 1 }, (_, i) => (
                <option key={max - i}>{max - i}</option>
              ))}
            </select>
            <button
              className="year-step rotate-180"
              aria-label="Next year"
              disabled={year >= max}
              onClick={() => setYear(year + 1)}
            >
              <Icon name="previous" />
            </button>
          </div>
          <div className="grid grid-cols-4 gap-1 py-1.5">
            {months.map((month, i) => {
              const label = month + " " + year;
              const key = year * 12 + i;
              return (
                <button
                  key={month}
                  className="min-h-11 rounded-md font-medium enabled:hover:bg-mist aria-pressed:bg-pine aria-pressed:text-white aria-pressed:enabled:hover:bg-leaf disabled:opacity-40"
                  aria-pressed={label === (open === "Start" ? start : end)}
                  disabled={key < first || key > last}
                  onClick={() => choose(label)}
                >
                  {month}
                </button>
              );
            })}
          </div>
          {(open === "End" || start) && (
            <div className="flex items-center justify-between border-t border-line px-2">
              {open === "End" && (
                <button
                  className="action min-h-11"
                  disabled={startMonth > today}
                  onClick={() => choose("Present")}
                >
                  Present
                </button>
              )}
              {(open === "Start" || end) && (
                <button
                  className="ml-auto min-h-11 font-medium text-muted"
                  onClick={() => choose("")}
                >
                  {open === "End" ? "Clear end" : "Clear dates"}
                </button>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
