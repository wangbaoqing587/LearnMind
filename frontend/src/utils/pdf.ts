// Adapted from the upstream project frontend/src/components/source-preview/PdfSourceViewer.vue.
import { loadPdfJs } from './pdfjsLoader'
export async function openPDF(file: Blob) {
  const lib = await loadPdfJs()
  const base = '/assets/pdfjs/'
  return lib.getDocument({
    data: new Uint8Array(await file.arrayBuffer()),
    cMapUrl: base + 'cmaps/',
    cMapPacked: true,
    standardFontDataUrl: base + 'standard_fonts/',
    wasmUrl: base + 'wasm/',
  }).promise
}
export async function pages(file: File) {
  const pdf = await openPDF(file)
  try {
    const result: string[] = []
    if (pdf.numPages > 5000) throw new Error('页数过多，请按章节拆分')
    for (let i = 1; i <= pdf.numPages; i++) {
      const page = await pdf.getPage(i)
      const text = await page.getTextContent()
      result.push(text.items.map((v) => ('str' in v ? v.str + (v.hasEOL ? '\n' : '') : '')).join(''))
      page.cleanup()
    }
    return JSON.stringify(result)
  } finally {
    await pdf.loadingTask.destroy()
  }
}
