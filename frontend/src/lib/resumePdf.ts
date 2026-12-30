import pdfMake from "pdfmake/build/pdfmake";
import fonts from "pdfmake/build/vfs_fonts";
import type { Content } from "pdfmake/interfaces";

pdfMake.addVirtualFileSystem(fonts);

export interface ResumeData {
  name: string;
  headline: string;
  contact: string;
  sections: { heading: string; rows: string[][] }[];
}

export function downloadResume({
  name,
  headline,
  contact,
  sections,
}: ResumeData) {
  const green = "#164c3d";
  const content: Content[] = [{ text: name, fontSize: 23, bold: true }];
  if (headline) content.push({ text: headline, fontSize: 14, color: green });
  if (contact) content.push({ text: contact, marginTop: 4 });
  content.push({
    canvas: [
      {
        type: "line",
        x1: 0,
        y1: 0,
        x2: 503,
        y2: 0,
        lineWidth: 1,
        lineColor: green,
      },
    ],
    marginTop: 9,
  });
  for (const { heading, rows } of sections) {
    rows.forEach(([title, text], index) => {
      const stack: Content[] = [];
      if (index === 0)
        stack.push({
          text: heading,
          fontSize: 14,
          bold: true,
          color: green,
          margin: [0, 12, 0, 4],
        });
      if (title) stack.push({ text: title, bold: true });
      if (text) stack.push({ text });
      content.push({
        stack,
        unbreakable: heading !== "Summary",
        marginBottom: 5,
      });
    });
  }
  return pdfMake
    .createPdf({
      pageSize: "A4",
      pageMargins: 46,
      defaultStyle: { fontSize: 11, lineHeight: 1.15, color: "#1c1917" },
      content,
    })
    .download("resume.pdf");
}
