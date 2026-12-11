import { saveAs } from 'file-saver'

/** 解析 Content-Disposition 中的文件名（RFC 5987 优先） */
export function pickFilename(disposition: unknown): string {
  if (typeof disposition !== 'string') return 'download'
  const star = /filename\*=(?:UTF-8'')?([^;]+)/i.exec(disposition)
  if (star) {
    try {
      return decodeURIComponent(star[1].replace(/["']/g, '').trim())
    } catch {
      /* fallthrough */
    }
  }
  const plain = /filename="?([^";]+)"?/i.exec(disposition)
  return plain ? plain[1] : 'download'
}

export function saveBlob(blob: Blob, filename: string) {
  saveAs(blob, filename)
}
