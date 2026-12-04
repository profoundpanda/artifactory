import { useRef, useState } from 'react'
import { UploadCloud } from 'lucide-react'
import { filesFromDrop, filesFromInput, type LocalFile } from '../lib/upload'
import { bytes } from '../lib/format'

export function DropZone({ files, onFiles }: { files: LocalFile[]; onFiles: (files: LocalFile[]) => void }) {
  const [over, setOver] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)
  const folderInput = useRef<HTMLInputElement>(null)
  const total = files.reduce((n, f) => n + f.file.size, 0)

  return (
    // biome-ignore lint/a11y/noStaticElementInteractions: a drop target for the mouse; the buttons inside choose files from the keyboard
    <div
      onDragOver={(e) => {
        e.preventDefault()
        setOver(true)
      }}
      onDragLeave={() => setOver(false)}
      onDrop={async (e) => {
        e.preventDefault()
        setOver(false)
        onFiles(await filesFromDrop(e.dataTransfer))
      }}
      className={`rounded-lg border-2 border-dashed px-4 py-8 text-center transition-colors ${over ? 'border-accent bg-accent-soft/50' : 'border-zinc-300 dark:border-zinc-700'}`}
    >
      <UploadCloud className="mx-auto mb-2 text-zinc-400" />
      {files.length ? (
        <p className="text-sm">
          <span className="font-medium">{files.length === 1 ? files[0].path : `${files.length} files`}</span>
          <span className="text-zinc-500"> · {bytes(total)}</span>
        </p>
      ) : (
        <p className="text-sm text-zinc-600 dark:text-zinc-400">Drop a file or folder here</p>
      )}
      <p className="mt-1 text-xs text-zinc-500">
        <button type="button" className="text-accent hover:underline" onClick={() => fileInput.current?.click()}>
          Choose files
        </button>{' '}
        or{' '}
        <button type="button" className="text-accent hover:underline" onClick={() => folderInput.current?.click()}>
          a folder
        </button>
        . HTML, React (.jsx/.tsx), Markdown, PDF, spreadsheets, decks, images or a .zip.
      </p>
      <input ref={fileInput} type="file" multiple hidden onChange={(e) => onFiles(filesFromInput(e.target.files))} />
      <input ref={folderInput} type="file" hidden {...({ webkitdirectory: '' } as object)} onChange={(e) => onFiles(filesFromInput(e.target.files))} />
    </div>
  )
}
