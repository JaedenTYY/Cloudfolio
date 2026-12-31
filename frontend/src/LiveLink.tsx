import { useEffect, useRef, useState } from "react";
import { QRCodeCanvas } from "qrcode.react";

export default function LiveLink({ slug }: { slug: string }) {
  const path = "/p/" + slug;
  const url = location.origin + path;
  const qr = useRef<HTMLCanvasElement>(null);
  const [copied, setCopied] = useState<boolean>();
  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(undefined), 3500);
    return () => window.clearTimeout(timer);
  }, [copied]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }

  function download() {
    if (!qr.current) return;
    const link = document.createElement("a");
    link.href = qr.current.toDataURL("image/png");
    link.download = slug + "-qr.png";
    link.click();
  }

  return (
    <div className="reveal @container min-w-0 rounded-xl border border-line bg-white p-4 shadow-panel">
      <div className="flex items-center gap-2 text-sm font-semibold text-pine">
        <span className="size-2 rounded-full bg-emerald-600" />
        Live portfolio
      </div>
      <a
        className="action mt-1 block [overflow-wrap:anywhere]"
        target="_blank"
        rel="noreferrer"
        href={path}
      >
        {url} <span aria-hidden="true">↗</span>
      </a>
      <div className="mt-3 grid items-center gap-3 @min-[19rem]:grid-cols-[9rem_1fr]">
        <QRCodeCanvas
          ref={qr}
          role="img"
          aria-label={"QR code for " + url}
          value={url}
          size={512}
          level="M"
          marginSize={4}
          style={{ width: "100%", maxWidth: "10rem", height: "auto" }}
          className="justify-self-center"
        />
        <div className="grid gap-2">
          <button className="primary px-3" onClick={copy}>
            Copy live link
          </button>
          <button className="secondary px-3" onClick={download}>
            Download QR
          </button>
        </div>
      </div>
      {copied !== undefined && (
        <p role="status" className="mt-2 text-sm text-pine">
          {copied
            ? "Live link copied."
            : "Select and copy the live link below."}
        </p>
      )}
      {copied === false && (
        <input
          className="mt-1"
          readOnly
          aria-label="Live link"
          value={url}
          onFocus={(e) => e.target.select()}
        />
      )}
    </div>
  );
}
