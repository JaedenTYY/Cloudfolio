import { expect, it, vi } from "vitest";
import { downloadResume } from "./resumePdf";

const { createPdf, download } = vi.hoisted(() => {
  const download = vi.fn();
  return { createPdf: vi.fn(() => ({ download })), download };
});
vi.mock("pdfmake/build/pdfmake", () => ({
  default: { addVirtualFileSystem: vi.fn(), createPdf },
}));
vi.mock("pdfmake/build/vfs_fonts", () => ({ default: {} }));

it("omits empty header lines and keeps a project with its heading while long summaries flow", async () => {
  const summary = "Built and tested services. ".repeat(300).trim();
  const url = "https://example.org/" + "a".repeat(200);
  await downloadResume({
    name: "Ada",
    headline: "",
    contact: "",
    sections: [
      { heading: "Summary", rows: [["", summary]] },
      { heading: "Projects", rows: [["Demo", url]] },
    ],
  });
  const text = (value: string) => expect.objectContaining({ text: value });
  expect(createPdf).toHaveBeenCalledWith(
    expect.objectContaining({
      pageSize: "A4",
      content: [
        text("Ada"),
        expect.objectContaining({ canvas: expect.any(Array) }),
        expect.objectContaining({
          stack: [text("Summary"), text(summary)],
          unbreakable: false,
        }),
        expect.objectContaining({
          stack: [text("Projects"), text("Demo"), text(url)],
          unbreakable: true,
        }),
      ],
    }),
  );
  expect(download).toHaveBeenCalledWith("resume.pdf");
});
