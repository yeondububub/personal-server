import {
  FileCode2,
  FileText,
  Film,
  Folder,
  FolderArchive,
  Image,
  Music,
} from 'lucide-vue-next'
import type { FileEntry, FileKind } from '../../types/api'

export interface ContextMenuState {
  readonly open: boolean
  readonly x: number
  readonly y: number
  readonly mode: 'entry' | 'blank'
}

export type DialogState =
  | { readonly kind: 'none' }
  | { readonly kind: 'mkdir'; value: string }
  | { readonly kind: 'new-file'; value: string }
  | { readonly kind: 'rename'; readonly entry: FileEntry; value: string }
  | { readonly kind: 'delete'; readonly entries: readonly FileEntry[] }

export interface ConvertTarget {
  readonly rootId: string
  readonly relPath: string
  readonly name: string
  readonly videoCodec: string
  readonly audioCodec: string
}

export function fileTypeLabel(entry: FileEntry): string {
  if (entry.isDir) return '폴더'
  const dot = entry.name.lastIndexOf('.')
  if (dot > 0 && dot < entry.name.length - 1) {
    const ext = entry.name.slice(dot + 1).toUpperCase()
    if (ext.length <= 8) {
      return `${ext} 파일`
    }
  }
  switch (entry.kind) {
    case 'video':
      return '동영상 파일'
    case 'audio':
      return '오디오 파일'
    case 'image':
      return '이미지 파일'
    case 'code':
      return '텍스트 파일'
    case 'archive':
      return '압축 파일'
    case 'dir':
      return '폴더'
    case 'file':
      return '파일'
    default: {
      const _exhaustive: never = entry.kind
      return _exhaustive
    }
  }
}

export function iconForKind(kind: FileKind) {
  switch (kind) {
    case 'dir':
      return Folder
    case 'video':
      return Film
    case 'code':
      return FileCode2
    case 'image':
      return Image
    case 'audio':
      return Music
    case 'archive':
      return FolderArchive
    case 'file':
      return FileText
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}

export function iconBadgeClass(kind: FileKind, fileName = ''): string {
  if (kind === 'file' && fileName.toLowerCase().endsWith('.pdf')) {
    return 'rounded-[3px] bg-[#dc2626] p-0.5 text-white'
  }
  switch (kind) {
    case 'dir':
      return 'text-[#f5a623] fill-[#ffd266]'
    case 'audio':
      return 'rounded-[3px] bg-[#16a374] p-0.5 text-white'
    case 'video':
      return 'rounded-[3px] bg-[#e11d48] p-0.5 text-white'
    case 'image':
      return 'rounded-[3px] bg-[#0086e5] p-0.5 text-white'
    case 'code':
      return 'text-[#4b5563]'
    case 'archive':
      return 'text-[#7c3aed]'
    case 'file':
      return 'text-[#8c98a4]'
    default: {
      const _exhaustive: never = kind
      return _exhaustive
    }
  }
}

export function parentRelOf(relPath: string): string {
  const idx = relPath.lastIndexOf('/')
  return idx > 0 ? relPath.slice(0, idx) : ''
}

export function joinRelPath(base: string, name: string): string {
  const cleanName = name.trim().replace(/^\/+|\/+$/g, '')
  return base ? `${base}/${cleanName}` : cleanName
}

export function pickUntitledFolderName(entries: readonly FileEntry[]): string {
  const existing = new Set(entries.map((e) => e.name.toLowerCase()))
  const base = 'untitled folder'
  if (!existing.has(base)) return base
  let n = 1
  while (existing.has(`${base} ${n}`)) {
    n += 1
  }
  return `${base} ${n}`
}
