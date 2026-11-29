import { Atom, FileImage, FileSpreadsheet, FileText, Globe, Presentation, FileCode, File } from 'lucide-react'

const icons: Record<string, typeof File> = {
  react: Atom,
  html: FileCode,
  site: Globe,
  markdown: FileText,
  pdf: FileText,
  sheet: FileSpreadsheet,
  slides: Presentation,
  image: FileImage,
}

export function KindIcon({ kind, size = 18 }: { kind: string; size?: number }) {
  const Icon = icons[kind] ?? File
  return <Icon size={size} aria-hidden />
}

export const kindLabels: Record<string, string> = {
  react: 'React app',
  html: 'Web page',
  site: 'Website',
  markdown: 'Document',
  pdf: 'PDF',
  sheet: 'Spreadsheet',
  slides: 'Slides',
  image: 'Image',
}
