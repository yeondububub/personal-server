import type {
  BackupJobItem,
  BackupMode,
  BackupSnapshotItem,
  FileRequestItem,
  NotificationWebhookConfig,
  PublicRequestState,
  QuickNoteItem,
  QuickNoteKind,
  ScheduledTaskItem,
  ScheduledTaskKind,
  ServiceBookmarkItem,
  WebhookMinLevel,
} from '../types/features'
import {
  extractErrorMessage,
  isRecord,
  parseAppSettings,
  parseAuditLogs,
  parseAuthStatus,
  parseConvertJob,
  parseConvertJobsList,
  parseCreatedShare,
  parseLoginHistory,
  parseLoginResult,
  parseRevokeOthersResult,
  parseRevokeSessionResult,
  parseSessionsList,
  parseTotpSetup,
  parseTotpStatus,
  parseDockerContainerInspect,
  parseDockerContainers,
  parseDockerImages,
  parseDockerNetworks,
  parseDockerOverview,
  parseDockerStackDetail,
  parseDockerStacks,
  parseDockerTextOutput,
  parseDockerVolumes,
  parseDiskUsageResponse,
  parseDuplicatesResponse,
  parseFileList,
  parseFileSearchResult,
  parseFileStatInfo,
  parseFirewallStatus,
  parseHlsStartResult,
  parseHostBrowse,
  parseManagedUsers,
  parseMediaInfo,
  parseMonitorSnapshot,
  parseMountRoots,
  parseMountsList,
  parseNetworkStatus,
  parseNotificationsResult,
  parsePublicShare,
  parseServiceLogs,
  parseSharesList,
  parseSmartDetail,
  parseStorageOverview,
  parseSystemInfo,
  parseSystemLogsResult,
  parseSystemSummary,
  parseSystemdList,
  parseTerminalTargets,
  parseTextDocument,
  parseUploadInit,
  parseUploadOffset,
  parseWargameInstance,
  parseWargameList,
  parseWargameLogs,
  type AppSettings,
  type AuditLogEntry,
  type AuthStatus,
  type ClockFormat,
  type ConvertJob,
  type LoginHistoryEntry,
  type LoginResult,
  type SessionInfo,
  type TotpSetupData,
  type DockerContainer,
  type DockerContainerInspect,
  type DockerImage,
  type DockerNetwork,
  type DockerOverview,
  type DockerStack,
  type DockerStackDetail,
  type DockerVolume,
  type DiskUsageResponse,
  type DuplicatesResponse,
  type FileEntry,
  type FileListResult,
  type FileSearchResult,
  type FileStatInfo,
  type FirewallStatus,
  type HlsStartResult,
  type HostBrowseResult,
  type ManagedUser,
  type MediaInfo,
  type MonitorSnapshot,
  type MountInfo,
  type MountPerm,
  type MountRoot,
  type NetworkStatusResult,
  type NotificationsResult,
  type PublicShareState,
  type ServiceLogsResult,
  type ShareItem,
  type SharesListResult,
  type SmartDetail,
  type StorageOverview,
  type SystemInfo,
  type SystemLogsResult,
  type SystemSummary,
  type SystemdListResult,
  type UserRole,
  type TerminalTarget,
  type TerminalTargetKind,
  type TextDocument,
  type WargameConnKind,
  type WargameInstance,
  type WargameListResult,
  type WargameLogsResult,
  type WargameTemplateKind,
  type WallpaperMode,
  type WallpaperPreset,
} from '../types/api'

function buildWsUrl(path: string, qs?: URLSearchParams): string {
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const query = qs && qs.toString() !== '' ? `?${qs.toString()}` : ''
  return `${proto}//${window.location.host}${path}${query}`
}

async function requestJSON(url: string, init?: RequestInit): Promise<unknown> {
  const res = await fetch(url, {
    credentials: 'same-origin',
    ...init,
  })
  let body: unknown = null
  const contentType = res.headers.get('content-type') ?? ''
  if (contentType.includes('application/json')) {
    body = await res.json()
  }
  if (!res.ok) {
    throw new Error(extractErrorMessage(body, `요청 처리 중 오류가 발생했습니다 (${res.status})`))
  }
  return body
}

async function requestTextOrJSON(url: string, init?: RequestInit): Promise<string> {
  const res = await fetch(url, {
    credentials: 'same-origin',
    ...init,
  })
  const contentType = res.headers.get('content-type') ?? ''
  if (contentType.includes('application/json')) {
    const body: unknown = await res.json()
    if (!res.ok) {
      throw new Error(extractErrorMessage(body, `요청 처리 중 오류가 발생했습니다 (${res.status})`))
    }
    return parseDockerTextOutput(body)
  }
  const text = await res.text()
  if (!res.ok) {
    throw new Error(text.trim() !== '' ? text.trim() : `요청 처리 중 오류가 발생했습니다 (${res.status})`)
  }
  return text
}

export const api = {
  async fetchPublicSettings(): Promise<AppSettings> {
    const raw = await requestJSON('/api/public/settings')
    return parseAppSettings(raw)
  },

  async updateSettings(params: {
    readonly siteTitle?: string
    readonly clockFormat?: ClockFormat
    readonly wallpaperMode?: WallpaperMode
    readonly wallpaperPreset?: WallpaperPreset
  }): Promise<AppSettings> {
    const raw = await requestJSON('/api/settings', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    return parseAppSettings(raw)
  },

  async uploadFavicon(file: File): Promise<AppSettings> {
    const fd = new FormData()
    fd.append('file', file)
    const raw = await requestJSON('/api/settings/favicon', {
      method: 'POST',
      body: fd,
    })
    return parseAppSettings(raw)
  },

  async deleteFavicon(): Promise<AppSettings> {
    const raw = await requestJSON('/api/settings/favicon', { method: 'DELETE' })
    return parseAppSettings(raw)
  },

  async uploadWallpaper(file: File): Promise<AppSettings> {
    const fd = new FormData()
    fd.append('file', file)
    const raw = await requestJSON('/api/settings/wallpaper', {
      method: 'POST',
      body: fd,
    })
    return parseAppSettings(raw)
  },

  async deleteWallpaper(): Promise<AppSettings> {
    const raw = await requestJSON('/api/settings/wallpaper', { method: 'DELETE' })
    return parseAppSettings(raw)
  },

  customFaviconUrl(version: number): string {
    return `/api/public/settings/favicon?v=${encodeURIComponent(String(version))}`
  },

  customWallpaperUrl(version: number): string {
    return `/api/public/settings/wallpaper?v=${encodeURIComponent(String(version))}`
  },

  async fetchMe(): Promise<AuthStatus> {
    const raw = await requestJSON('/api/auth/me')
    return parseAuthStatus(raw)
  },

  async login(params: {
    readonly username: string
    readonly password: string
    readonly totpCode?: string
  }): Promise<LoginResult> {
    const raw = await requestJSON('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    return parseLoginResult(raw)
  },

  async logout(): Promise<void> {
    await requestJSON('/api/auth/logout', { method: 'POST' })
  },

  async changePassword(params: { readonly currentPassword: string; readonly newPassword: string }): Promise<void> {
    await requestJSON('/api/auth/password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async fetchSessions(): Promise<readonly SessionInfo[]> {
    const raw = await requestJSON('/api/auth/sessions')
    return parseSessionsList(raw)
  },

  async revokeSession(id: string): Promise<{ readonly revokedSelf: boolean }> {
    const raw = await requestJSON(`/api/auth/sessions/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
    return parseRevokeSessionResult(raw)
  },

  async revokeOtherSessions(): Promise<{ readonly revokedCount: number }> {
    const raw = await requestJSON('/api/auth/sessions', {
      method: 'DELETE',
    })
    return parseRevokeOthersResult(raw)
  },

  async fetchLoginHistory(): Promise<readonly LoginHistoryEntry[]> {
    const raw = await requestJSON('/api/auth/login-history')
    return parseLoginHistory(raw)
  },

  async fetchTotpStatus(): Promise<boolean> {
    const raw = await requestJSON('/api/auth/totp')
    return parseTotpStatus(raw)
  },

  async setupTotp(): Promise<TotpSetupData> {
    const raw = await requestJSON('/api/auth/totp/setup', { method: 'POST' })
    return parseTotpSetup(raw)
  },

  async enableTotp(code: string): Promise<boolean> {
    const raw = await requestJSON('/api/auth/totp/enable', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ code }),
    })
    return parseTotpStatus(raw)
  },

  async disableTotp(currentPassword: string): Promise<boolean> {
    const raw = await requestJSON('/api/auth/totp/disable', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ currentPassword }),
    })
    return parseTotpStatus(raw)
  },

  async fetchRoots(): Promise<readonly MountRoot[]> {
    const raw = await requestJSON('/api/files/roots')
    return parseMountRoots(raw)
  },

  async listFiles(params: { readonly rootId: string; readonly relPath: string }): Promise<FileListResult> {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    const raw = await requestJSON(`/api/files/list?${qs.toString()}`)
    return parseFileList(raw)
  },

  async mkdir(params: { readonly rootId: string; readonly relPath: string }): Promise<void> {
    await requestJSON('/api/files/mkdir', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async renameEntry(params: {
    readonly rootId: string
    readonly fromRel: string
    readonly toRel: string
  }): Promise<void> {
    await requestJSON('/api/files/rename', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async moveEntry(params: {
    readonly fromRootId: string
    readonly fromRel: string
    readonly toRootId: string
    readonly toDirRel: string
  }): Promise<void> {
    await requestJSON('/api/files/move', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async deleteEntry(params: {
    readonly rootId: string
    readonly relPath: string
    readonly permanent?: boolean
  }): Promise<void> {
    await requestJSON('/api/files/delete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async searchFiles(params: {
    readonly rootId: string
    readonly basePath?: string
    readonly keyword?: string
    readonly kind?: string
    readonly minSizeMB?: string
    readonly maxSizeMB?: string
    readonly fromDate?: string
    readonly toDate?: string
    readonly recursive?: boolean
  }): Promise<FileSearchResult> {
    const qs = new URLSearchParams({ root: params.rootId })
    if (params.basePath) qs.set('path', params.basePath)
    if (params.keyword) qs.set('q', params.keyword)
    if (params.kind && params.kind !== 'all') qs.set('kind', params.kind)
    if (params.minSizeMB) qs.set('minSizeMB', params.minSizeMB)
    if (params.maxSizeMB) qs.set('maxSizeMB', params.maxSizeMB)
    if (params.fromDate) qs.set('fromDate', params.fromDate)
    if (params.toDate) qs.set('toDate', params.toDate)
    if (params.recursive === false) qs.set('recursive', 'false')
    const raw = await requestJSON(`/api/files/search?${qs.toString()}`)
    return parseFileSearchResult(raw)
  },

  async copyEntry(params: {
    readonly fromRootId: string
    readonly fromRel: string
    readonly toRootId: string
    readonly toDirRel: string
  }): Promise<void> {
    await requestJSON('/api/files/copy', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async extractZip(params: {
    readonly rootId: string
    readonly relPath: string
    readonly toDirRel?: string
  }): Promise<void> {
    await requestJSON('/api/files/extract', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async statFile(params: { readonly rootId: string; readonly relPath: string }): Promise<FileStatInfo> {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    const raw = await requestJSON(`/api/files/stat?${qs.toString()}`)
    return parseFileStatInfo(raw)
  },

  async fetchDiskUsage(params: {
    readonly rootId: string
    readonly relPath?: string
    readonly top?: number
    readonly signal?: AbortSignal
  }): Promise<DiskUsageResponse> {
    const qs = new URLSearchParams({ root: params.rootId })
    if (params.relPath) qs.set('path', params.relPath)
    if (params.top && params.top > 0) qs.set('top', String(params.top))
    const raw = await requestJSON(`/api/files/usage?${qs.toString()}`, {
      signal: params.signal,
    })
    return parseDiskUsageResponse(raw)
  },

  async fetchDuplicates(params: {
    readonly rootId: string
    readonly relPath?: string
    readonly minSizeKB?: number
    readonly maxGroups?: number
    readonly signal?: AbortSignal
  }): Promise<DuplicatesResponse> {
    const qs = new URLSearchParams({ root: params.rootId })
    if (params.relPath) qs.set('path', params.relPath)
    if (params.minSizeKB !== undefined) qs.set('minSizeKB', String(params.minSizeKB))
    if (params.maxGroups && params.maxGroups > 0) qs.set('maxGroups', String(params.maxGroups))
    const raw = await requestJSON(`/api/files/duplicates?${qs.toString()}`, {
      signal: params.signal,
    })
    return parseDuplicatesResponse(raw)
  },

  async restoreFromRecycle(params: { readonly rootId: string; readonly relPath: string }): Promise<void> {
    await requestJSON('/api/files/recycle/restore', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async emptyRecycle(rootId: string): Promise<void> {
    await requestJSON('/api/files/recycle/empty', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ rootId }),
    })
  },

  async fetchSystemInfo(): Promise<SystemInfo> {
    const raw = await requestJSON('/api/system/info')
    return parseSystemInfo(raw)
  },

  async fetchAuditLogs(params?: { readonly category?: string; readonly q?: string }): Promise<readonly AuditLogEntry[]> {
    const qs = new URLSearchParams()
    if (params?.category && params.category !== 'all') qs.set('category', params.category)
    if (params?.q) qs.set('q', params.q)
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const raw = await requestJSON(`/api/logs/audit${suffix}`)
    return parseAuditLogs(raw)
  },

  async clearAuditLogs(): Promise<void> {
    await requestJSON('/api/logs/audit', { method: 'DELETE' })
  },

  async fetchSystemLogs(params?: { readonly lines?: number; readonly q?: string }): Promise<SystemLogsResult> {
    const qs = new URLSearchParams()
    if (params?.lines) qs.set('lines', String(params.lines))
    if (params?.q) qs.set('q', params.q)
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const raw = await requestJSON(`/api/logs/system${suffix}`)
    return parseSystemLogsResult(raw)
  },

  async readTextFile(params: { readonly rootId: string; readonly relPath: string }): Promise<TextDocument> {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    const raw = await requestJSON(`/api/files/text?${qs.toString()}`)
    return parseTextDocument(raw)
  },

  async writeTextFile(params: {
    readonly rootId: string
    readonly relPath: string
    readonly content: string
  }): Promise<void> {
    await requestJSON('/api/files/text', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  downloadUrl(params: { readonly rootId: string; readonly relPath: string }): string {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    return `/api/files/download?${qs.toString()}`
  },

  async downloadBatchZip(params: {
    readonly rootId: string
    readonly relPaths: readonly string[]
  }): Promise<void> {
    const res = await fetch('/api/files/download-zip', {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    if (!res.ok) {
      let msg = `압축 다운로드에 실패했습니다 (${res.status})`
      try {
        const body: unknown = await res.json()
        msg = extractErrorMessage(body, msg)
      } catch {
        // ignore
      }
      throw new Error(msg)
    }
    const blob = await res.blob()
    const blobUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = blobUrl
    a.download = 'selected-files.zip'
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(blobUrl), 5000)
  },

  rawFileUrl(params: { readonly rootId: string; readonly relPath: string }): string {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    return `/api/files/raw?${qs.toString()}`
  },

  async uploadFileChunked(params: {
    readonly rootId: string
    readonly dirPath: string
    readonly file: File
    readonly signal?: AbortSignal
    readonly onProgress?: (uploadedBytes: number, totalBytes: number) => void
  }): Promise<void> {
    if (params.signal?.aborted) {
      throw new DOMException('업로드가 취소되었습니다.', 'AbortError')
    }
    const initRaw = await requestJSON('/api/files/upload/init', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      signal: params.signal,
      body: JSON.stringify({
        rootId: params.rootId,
        dirPath: params.dirPath,
        fileName: params.file.name,
        totalSize: params.file.size,
      }),
    })
    const { uploadId, chunkSize } = parseUploadInit(initRaw)

    let offset = 0
    try {
      while (offset < params.file.size) {
        if (params.signal?.aborted) {
          throw new DOMException('업로드가 취소되었습니다.', 'AbortError')
        }
        const end = Math.min(offset + chunkSize, params.file.size)
        const slice = params.file.slice(offset, end)
        const chunkRaw = await requestJSON(`/api/files/upload/${encodeURIComponent(uploadId)}`, {
          method: 'PATCH',
          headers: {
            'Content-Type': 'application/octet-stream',
            'X-Upload-Offset': String(offset),
          },
          signal: params.signal,
          body: slice,
        })
        offset = parseUploadOffset(chunkRaw)
        params.onProgress?.(offset, params.file.size)
      }

      if (params.signal?.aborted) {
        throw new DOMException('업로드가 취소되었습니다.', 'AbortError')
      }
      await requestJSON(`/api/files/upload/${encodeURIComponent(uploadId)}/complete`, {
        method: 'POST',
        signal: params.signal,
      })
      params.onProgress?.(params.file.size, params.file.size)
    } catch (err) {
      if (params.signal?.aborted) {
        void fetch(`/api/files/upload/${encodeURIComponent(uploadId)}`, {
          method: 'DELETE',
          credentials: 'same-origin',
        }).catch(() => undefined)
      }
      throw err
    }
  },

  async fetchMediaInfo(params: { readonly rootId: string; readonly relPath: string }): Promise<MediaInfo> {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    const raw = await requestJSON(`/api/media/info?${qs.toString()}`)
    return parseMediaInfo(raw)
  },

  mediaStreamUrl(params: { readonly rootId: string; readonly relPath: string }): string {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    return `/api/media/stream?${qs.toString()}`
  },

  mediaSubtitleUrl(params: { readonly rootId: string; readonly relPath: string }): string {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    return `/api/media/subtitle?${qs.toString()}`
  },

  mediaThumbnailUrl(params: { readonly rootId: string; readonly relPath: string }): string {
    const qs = new URLSearchParams({ root: params.rootId, path: params.relPath })
    return `/api/media/thumbnail?${qs.toString()}`
  },

  async fetchMediaCacheStats(): Promise<{
    readonly thumbFiles: number
    readonly thumbBytes: number
    readonly hlsBytes: number
  }> {
    const raw = await requestJSON('/api/media/cache')
    if (!isRecord(raw)) {
      return { thumbFiles: 0, thumbBytes: 0, hlsBytes: 0 }
    }
    return {
      thumbFiles: typeof raw.thumbFiles === 'number' ? raw.thumbFiles : 0,
      thumbBytes: typeof raw.thumbBytes === 'number' ? raw.thumbBytes : 0,
      hlsBytes: typeof raw.hlsBytes === 'number' ? raw.hlsBytes : 0,
    }
  },

  async clearThumbnailCache(): Promise<{
    readonly deletedFiles: number
    readonly freedBytes: number
  }> {
    const raw = await requestJSON('/api/media/cache/thumbs', { method: 'DELETE' })
    if (!isRecord(raw)) {
      return { deletedFiles: 0, freedBytes: 0 }
    }
    return {
      deletedFiles: typeof raw.deletedFiles === 'number' ? raw.deletedFiles : 0,
      freedBytes: typeof raw.freedBytes === 'number' ? raw.freedBytes : 0,
    }
  },

  async saveMediaProgress(params: {
    readonly rootId: string
    readonly relPath: string
    readonly positionSec: number
    readonly durationSec: number
  }): Promise<void> {
    await requestJSON('/api/media/progress', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async startMediaHls(params: {
    readonly rootId: string
    readonly relPath: string
    readonly startSec?: number
  }): Promise<HlsStartResult> {
    const raw = await requestJSON('/api/media/hls/start', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    return parseHlsStartResult(raw)
  },

  async stopMediaHls(sessionId: string): Promise<void> {
    await fetch(`/api/media/hls/${encodeURIComponent(sessionId)}`, {
      method: 'DELETE',
      credentials: 'same-origin',
      keepalive: true,
    })
  },

  async listShares(): Promise<SharesListResult> {
    const raw = await requestJSON('/api/shares')
    return parseSharesList(raw)
  },

  async createShare(params: {
    readonly rootId: string
    readonly relPath: string
    readonly password: string
    readonly expiresHours: number
    readonly allowDownload: boolean
  }): Promise<{ readonly share: ShareItem; readonly publicBaseUrl: string }> {
    const raw = await requestJSON('/api/shares', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    return parseCreatedShare(raw)
  },

  async deleteShare(token: string): Promise<void> {
    await requestJSON(`/api/shares/${encodeURIComponent(token)}`, {
      method: 'DELETE',
    })
  },

  async fetchPublicShare(token: string): Promise<PublicShareState> {
    const raw = await requestJSON(`/api/public/shares/${encodeURIComponent(token)}`)
    return parsePublicShare(raw)
  },

  async unlockPublicShare(params: { readonly token: string; readonly password: string }): Promise<void> {
    await requestJSON(`/api/public/shares/${encodeURIComponent(params.token)}/unlock`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ password: params.password }),
    })
  },

  async listPublicShareDir(params: {
    readonly token: string
    readonly path?: string
  }): Promise<{ readonly relPath: string; readonly entries: readonly FileEntry[] }> {
    const qs = new URLSearchParams()
    if (params.path) qs.set('path', params.path)
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const raw = await requestJSON(`/api/public/shares/${encodeURIComponent(params.token)}/list${suffix}`)
    if (!isRecord(raw) || !Array.isArray(raw.entries)) {
      return { relPath: '', entries: [] }
    }
    const entries: FileEntry[] = []
    for (const item of raw.entries) {
      if (!isRecord(item)) continue
      const name = typeof item.name === 'string' ? item.name : ''
      const relPath = typeof item.relPath === 'string' ? item.relPath : ''
      const isDir = typeof item.isDir === 'boolean' ? item.isDir : false
      const size = typeof item.size === 'number' ? item.size : 0
      const modTime = typeof item.modTime === 'number' ? item.modTime : 0
      const rawKind = typeof item.kind === 'string' ? item.kind : 'file'
      const kind: FileEntry['kind'] =
        rawKind === 'dir' ||
        rawKind === 'video' ||
        rawKind === 'audio' ||
        rawKind === 'image' ||
        rawKind === 'code' ||
        rawKind === 'archive'
          ? rawKind
          : 'file'
      entries.push({ name, relPath, isDir, size, modTime, kind })
    }
    return {
      relPath: typeof raw.relPath === 'string' ? raw.relPath : '',
      entries,
    }
  },

  publicShareDownloadUrl(token: string, subPath?: string): string {
    const base = `/api/public/shares/${encodeURIComponent(token)}/download`
    if (!subPath) return base
    const qs = new URLSearchParams({ path: subPath })
    return `${base}?${qs.toString()}`
  },

  publicShareStreamUrl(token: string, subPath?: string): string {
    const base = `/api/public/shares/${encodeURIComponent(token)}/stream`
    if (!subPath) return base
    const qs = new URLSearchParams({ path: subPath })
    return `${base}?${qs.toString()}`
  },

  publicShareSubtitleUrl(params: { readonly token: string; readonly relPath: string }): string {
    const qs = new URLSearchParams({ path: params.relPath })
    return `/api/public/shares/${encodeURIComponent(params.token)}/subtitle?${qs.toString()}`
  },

  async fetchSystemSummary(): Promise<SystemSummary> {
    const raw = await requestJSON('/api/system/summary')
    return parseSystemSummary(raw)
  },

  async fetchMonitorSnapshot(): Promise<MonitorSnapshot> {
    const raw = await requestJSON('/api/monitor/snapshot')
    return parseMonitorSnapshot(raw)
  },

  async fetchStorageOverview(): Promise<StorageOverview> {
    const raw = await requestJSON('/api/storage/overview')
    return parseStorageOverview(raw)
  },

  async fetchStorageSmart(device: string): Promise<SmartDetail> {
    const qs = new URLSearchParams({ device })
    const raw = await requestJSON(`/api/storage/smart?${qs.toString()}`)
    return parseSmartDetail(raw)
  },

  async fetchNotifications(): Promise<NotificationsResult> {
    const raw = await requestJSON('/api/notifications')
    return parseNotificationsResult(raw)
  },

  async markAllNotificationsRead(): Promise<void> {
    await requestJSON('/api/notifications/read-all', { method: 'POST' })
  },

  async markNotificationRead(id: number): Promise<void> {
    await requestJSON(`/api/notifications/${encodeURIComponent(String(id))}/read`, { method: 'POST' })
  },

  async deleteNotification(id: number): Promise<void> {
    await requestJSON(`/api/notifications/${encodeURIComponent(String(id))}`, { method: 'DELETE' })
  },

  async clearNotifications(): Promise<void> {
    await requestJSON('/api/notifications', { method: 'DELETE' })
  },

  monitorWsUrl(): string {
    return buildWsUrl('/api/monitor/ws')
  },

  async listTerminalTargets(): Promise<readonly TerminalTarget[]> {
    const raw = await requestJSON('/api/terminal/targets')
    return parseTerminalTargets(raw)
  },

  terminalWsUrl(params: {
    readonly target: TerminalTargetKind
    readonly container?: string
    readonly cols: number
    readonly rows: number
  }): string {
    const qs = new URLSearchParams({
      target: params.target,
      cols: String(params.cols),
      rows: String(params.rows),
    })
    if (params.container && params.container !== '') {
      qs.set('container', params.container)
    }
    return buildWsUrl('/api/terminal/ws', qs)
  },

  async listMounts(): Promise<readonly MountInfo[]> {
    const raw = await requestJSON('/api/mounts')
    return parseMountsList(raw)
  },

  async createMount(params: {
    readonly name: string
    readonly hostPath: string
    readonly readOnly: boolean
    readonly privateOnly: boolean
  }): Promise<void> {
    await requestJSON('/api/mounts', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async updateMount(params: {
    readonly id: string
    readonly name: string
    readonly readOnly: boolean
    readonly privateOnly: boolean
  }): Promise<void> {
    await requestJSON(`/api/mounts/${encodeURIComponent(params.id)}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: params.name,
        readOnly: params.readOnly,
        privateOnly: params.privateOnly,
      }),
    })
  },

  async deleteMount(id: string): Promise<void> {
    await requestJSON(`/api/mounts/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  async browseHostDir(params: { readonly path?: string; readonly showHidden?: boolean }): Promise<HostBrowseResult> {
    const qs = new URLSearchParams()
    if (params.path) qs.set('path', params.path)
    if (params.showHidden) qs.set('hidden', '1')
    const raw = await requestJSON(`/api/mounts/browse-host?${qs.toString()}`)
    return parseHostBrowse(raw)
  },

  async listWargames(): Promise<WargameListResult> {
    const raw = await requestJSON('/api/wargames')
    return parseWargameList(raw)
  },

  async prepareWargameUpload(params: {
    readonly file: File
    readonly name?: string
  }): Promise<WargameInstance> {
    const form = new FormData()
    form.append('file', params.file)
    if (params.name && params.name.trim() !== '') {
      form.append('name', params.name.trim())
    }
    const raw = await requestJSON('/api/wargames/prepare/upload', {
      method: 'POST',
      body: form,
    })
    return parseWargameInstance(raw)
  },

  async prepareWargameMount(params: {
    readonly rootId: string
    readonly relPath: string
    readonly name?: string
  }): Promise<WargameInstance> {
    const raw = await requestJSON('/api/wargames/prepare/mount', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        rootId: params.rootId,
        relPath: params.relPath,
        name: params.name ?? '',
      }),
    })
    return parseWargameInstance(raw)
  },

  async startWargame(params: {
    readonly id: string
    readonly name: string
    readonly templateKind: WargameTemplateKind
    readonly containerPort: number
    readonly connKind: WargameConnKind
    readonly relaxSecurity: boolean
  }): Promise<WargameInstance> {
    const raw = await requestJSON(`/api/wargames/${encodeURIComponent(params.id)}/start`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: params.name,
        templateKind: params.templateKind,
        containerPort: params.containerPort,
        connKind: params.connKind,
        relaxSecurity: params.relaxSecurity,
      }),
    })
    return parseWargameInstance(raw)
  },

  async resetWargame(id: string): Promise<WargameInstance> {
    const raw = await requestJSON(`/api/wargames/${encodeURIComponent(id)}/reset`, {
      method: 'POST',
    })
    return parseWargameInstance(raw)
  },

  async stopWargame(id: string): Promise<WargameInstance> {
    const raw = await requestJSON(`/api/wargames/${encodeURIComponent(id)}/stop`, {
      method: 'POST',
    })
    return parseWargameInstance(raw)
  },

  async deleteWargame(id: string): Promise<void> {
    await requestJSON(`/api/wargames/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  async extendWargame(id: string): Promise<WargameInstance> {
    const raw = await requestJSON(`/api/wargames/${encodeURIComponent(id)}/extend`, {
      method: 'POST',
    })
    return parseWargameInstance(raw)
  },

  async fetchWargameLogs(id: string): Promise<WargameLogsResult> {
    const raw = await requestJSON(`/api/wargames/${encodeURIComponent(id)}/logs`)
    return parseWargameLogs(raw)
  },

  wargameSourceUrl(id: string): string {
    return `/api/wargames/${encodeURIComponent(id)}/source`
  },

  async fetchDockerOverview(): Promise<DockerOverview> {
    const raw = await requestJSON('/api/docker/overview')
    return parseDockerOverview(raw)
  },

  async listDockerContainers(): Promise<readonly DockerContainer[]> {
    const raw = await requestJSON('/api/docker/containers')
    return parseDockerContainers(raw)
  },

  async controlDockerContainer(params: {
    readonly id: string
    readonly action: 'start' | 'stop' | 'restart'
  }): Promise<void> {
    await requestJSON(`/api/docker/containers/${encodeURIComponent(params.id)}/${params.action}`, {
      method: 'POST',
    })
  },

  async deleteDockerContainer(params: { readonly id: string; readonly force?: boolean }): Promise<void> {
    const qs = params.force ? '?force=1' : ''
    await requestJSON(`/api/docker/containers/${encodeURIComponent(params.id)}${qs}`, {
      method: 'DELETE',
    })
  },

  async fetchDockerContainerLogs(params: { readonly id: string; readonly tail?: number }): Promise<string> {
    const tail = params.tail ?? 300
    const qs = new URLSearchParams({ tail: String(tail) })
    return requestTextOrJSON(`/api/docker/containers/${encodeURIComponent(params.id)}/logs?${qs.toString()}`)
  },

  async inspectDockerContainer(id: string): Promise<DockerContainerInspect> {
    const raw = await requestJSON(`/api/docker/containers/${encodeURIComponent(id)}/inspect`)
    return parseDockerContainerInspect(raw)
  },

  async listDockerImages(): Promise<readonly DockerImage[]> {
    const raw = await requestJSON('/api/docker/images')
    return parseDockerImages(raw)
  },

  async pullDockerImage(image: string): Promise<string> {
    return requestTextOrJSON('/api/docker/images/pull', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ image }),
    })
  },

  async deleteDockerImage(params: { readonly id: string; readonly force?: boolean }): Promise<void> {
    const qs = new URLSearchParams({ force: params.force ? '1' : '0' })
    await requestJSON(`/api/docker/images/${encodeURIComponent(params.id)}?${qs.toString()}`, {
      method: 'DELETE',
    })
  },

  async pruneDockerImages(): Promise<string> {
    return requestTextOrJSON('/api/docker/images/prune', {
      method: 'POST',
    })
  },

  async listDockerStacks(): Promise<readonly DockerStack[]> {
    const raw = await requestJSON('/api/docker/stacks')
    return parseDockerStacks(raw)
  },

  async fetchDockerStack(name: string): Promise<DockerStackDetail> {
    const raw = await requestJSON(`/api/docker/stacks/${encodeURIComponent(name)}`)
    return parseDockerStackDetail(raw)
  },

  async saveDockerStack(params: { readonly name: string; readonly composeYaml: string }): Promise<void> {
    await requestJSON(`/api/docker/stacks/${encodeURIComponent(params.name)}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ composeYaml: params.composeYaml }),
    })
  },

  async controlDockerStack(params: {
    readonly name: string
    readonly action: 'up' | 'down' | 'recreate'
  }): Promise<string> {
    return requestTextOrJSON(`/api/docker/stacks/${encodeURIComponent(params.name)}/${params.action}`, {
      method: 'POST',
    })
  },

  async fetchDockerStackLogs(params: { readonly name: string; readonly tail?: number }): Promise<string> {
    const qs = params.tail ? `?tail=${String(params.tail)}` : ''
    return requestTextOrJSON(`/api/docker/stacks/${encodeURIComponent(params.name)}/logs${qs}`)
  },

  async deleteDockerStack(name: string): Promise<void> {
    await requestJSON(`/api/docker/stacks/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    })
  },

  async listDockerVolumes(): Promise<readonly DockerVolume[]> {
    const raw = await requestJSON('/api/docker/volumes')
    return parseDockerVolumes(raw)
  },

  async deleteDockerVolume(name: string): Promise<void> {
    await requestJSON(`/api/docker/volumes/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    })
  },

  async listDockerNetworks(): Promise<readonly DockerNetwork[]> {
    const raw = await requestJSON('/api/docker/networks')
    return parseDockerNetworks(raw)
  },

  async deleteDockerNetwork(id: string): Promise<void> {
    await requestJSON(`/api/docker/networks/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    })
  },

  async listUsers(): Promise<readonly ManagedUser[]> {
    const raw = await requestJSON('/api/users')
    return parseManagedUsers(raw)
  },

  async createUser(params: {
    readonly username: string
    readonly password: string
    readonly role: UserRole
    readonly permissions?: Readonly<Record<string, MountPerm>>
  }): Promise<void> {
    await requestJSON('/api/users', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async updateUser(
    id: number,
    params: { readonly role?: UserRole; readonly password?: string },
  ): Promise<void> {
    await requestJSON(`/api/users/${encodeURIComponent(String(id))}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async setUserPermissions(
    id: number,
    permissions: Readonly<Record<string, MountPerm>>,
  ): Promise<void> {
    await requestJSON(`/api/users/${encodeURIComponent(String(id))}/permissions`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ permissions }),
    })
  },

  async deleteUser(id: number): Promise<void> {
    await requestJSON(`/api/users/${encodeURIComponent(String(id))}`, {
      method: 'DELETE',
    })
  },

  async fetchNetworkStatus(): Promise<NetworkStatusResult> {
    const raw = await requestJSON('/api/sysadmin/network')
    return parseNetworkStatus(raw)
  },

  async fetchFirewallStatus(): Promise<FirewallStatus> {
    const raw = await requestJSON('/api/sysadmin/firewall')
    return parseFirewallStatus(raw)
  },

  async toggleFirewall(enable: boolean): Promise<FirewallStatus> {
    const raw = await requestJSON('/api/sysadmin/firewall/toggle', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enable }),
    })
    return parseFirewallStatus(raw)
  },

  async addFirewallRule(params: {
    readonly action: 'allow' | 'deny' | 'reject'
    readonly port: string
    readonly protocol: 'tcp' | 'udp' | 'any'
    readonly from?: string
    readonly comment?: string
  }): Promise<FirewallStatus> {
    const raw = await requestJSON('/api/sysadmin/firewall/rules', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    return parseFirewallStatus(raw)
  },

  async deleteFirewallRule(ruleNumber: number): Promise<FirewallStatus> {
    const raw = await requestJSON(`/api/sysadmin/firewall/rules/${encodeURIComponent(String(ruleNumber))}`, {
      method: 'DELETE',
    })
    return parseFirewallStatus(raw)
  },

  async listSystemdServices(params?: {
    readonly q?: string
    readonly onlyActive?: boolean
  }): Promise<SystemdListResult> {
    const qs = new URLSearchParams()
    if (params?.q) qs.set('q', params.q)
    if (params?.onlyActive) qs.set('onlyActive', 'true')
    const suffix = qs.toString() ? `?${qs.toString()}` : ''
    const raw = await requestJSON(`/api/sysadmin/services${suffix}`)
    return parseSystemdList(raw)
  },

  async controlSystemdService(
    unit: string,
    action: 'start' | 'stop' | 'restart' | 'reload',
  ): Promise<void> {
    await requestJSON(`/api/sysadmin/services/${encodeURIComponent(unit)}/action`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action }),
    })
  },

  async fetchSystemdLogs(unit: string, lines = 120): Promise<ServiceLogsResult> {
    const raw = await requestJSON(
      `/api/sysadmin/services/${encodeURIComponent(unit)}/logs?lines=${encodeURIComponent(String(lines))}`,
    )
    return parseServiceLogs(raw)
  },

  async startVideoConvert(params: {
    readonly rootId: string
    readonly relPath: string
    readonly replaceOriginal?: boolean
  }): Promise<ConvertJob> {
    const raw = await requestJSON('/api/media/convert', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    const parsed = isRecord(raw) ? parseConvertJob(raw.job) : parseConvertJob(raw)
    if (!parsed) {
      throw new Error('변환 작업 응답이 올바르지 않습니다.')
    }
    return parsed
  },

  async listVideoConverts(): Promise<readonly ConvertJob[]> {
    const raw = await requestJSON('/api/media/convert')
    return parseConvertJobsList(raw)
  },

  async cancelVideoConvert(id: string): Promise<void> {
    await requestJSON(`/api/media/convert/${encodeURIComponent(id)}/cancel`, {
      method: 'POST',
    })
  },

  // --- File Requests (Upload-only share links) ---
  async listFileRequests(): Promise<{ readonly requests: readonly FileRequestItem[]; readonly publicBaseUrl: string }> {
    const raw = await requestJSON('/api/shares/requests')
    if (!isRecord(raw)) return { requests: [], publicBaseUrl: '' }
    const list = Array.isArray(raw.requests) ? raw.requests : []
    const requests: FileRequestItem[] = []
    for (const item of list) {
      if (!isRecord(item)) continue
      requests.push({
        token: typeof item.token === 'string' ? item.token : '',
        rootId: typeof item.rootId === 'string' ? item.rootId : '',
        relPath: typeof item.relPath === 'string' ? item.relPath : '',
        title: typeof item.title === 'string' ? item.title : '',
        hasPassword: Boolean(item.hasPassword),
        maxBytes: typeof item.maxBytes === 'number' ? item.maxBytes : 0,
        expiresAt: typeof item.expiresAt === 'number' ? item.expiresAt : 0,
        uploadCount: typeof item.uploadCount === 'number' ? item.uploadCount : 0,
        createdAt: typeof item.createdAt === 'number' ? item.createdAt : 0,
      })
    }
    return {
      requests,
      publicBaseUrl: typeof raw.publicBaseUrl === 'string' ? raw.publicBaseUrl : '',
    }
  },

  async createFileRequest(params: {
    readonly rootId: string
    readonly relPath: string
    readonly title: string
    readonly password: string
    readonly expiresHours: number
    readonly maxMB: number
  }): Promise<{ readonly request: FileRequestItem; readonly publicBaseUrl: string }> {
    const raw = await requestJSON('/api/shares/requests', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
    if (!isRecord(raw) || !isRecord(raw.request)) {
      throw new Error('파일 요청 생성 응답이 올바르지 않습니다.')
    }
    const r = raw.request
    return {
      request: {
        token: typeof r.token === 'string' ? r.token : '',
        rootId: typeof r.rootId === 'string' ? r.rootId : '',
        relPath: typeof r.relPath === 'string' ? r.relPath : '',
        title: typeof r.title === 'string' ? r.title : '',
        hasPassword: Boolean(r.hasPassword),
        maxBytes: typeof r.maxBytes === 'number' ? r.maxBytes : 0,
        expiresAt: typeof r.expiresAt === 'number' ? r.expiresAt : 0,
        uploadCount: typeof r.uploadCount === 'number' ? r.uploadCount : 0,
        createdAt: typeof r.createdAt === 'number' ? r.createdAt : 0,
      },
      publicBaseUrl: typeof raw.publicBaseUrl === 'string' ? raw.publicBaseUrl : '',
    }
  },

  async deleteFileRequest(token: string): Promise<void> {
    await requestJSON(`/api/shares/requests/${encodeURIComponent(token)}`, { method: 'DELETE' })
  },

  async fetchPublicRequest(token: string): Promise<PublicRequestState> {
    const raw = await requestJSON(`/api/public/requests/${encodeURIComponent(token)}`)
    if (!isRecord(raw)) throw new Error('응답 형식이 올바르지 않습니다.')
    const title = typeof raw.title === 'string' ? raw.title : '파일 업로드 요청'
    const expiresAt = typeof raw.expiresAt === 'number' ? raw.expiresAt : 0
    if (raw.locked === true) {
      return { kind: 'locked', token, title, expiresAt }
    }
    return {
      kind: 'unlocked',
      token,
      title,
      maxBytes: typeof raw.maxBytes === 'number' ? raw.maxBytes : 0,
      expiresAt,
      uploadCount: typeof raw.uploadCount === 'number' ? raw.uploadCount : 0,
    }
  },

  async unlockPublicRequest(params: { readonly token: string; readonly password: string }): Promise<void> {
    await requestJSON(`/api/public/requests/${encodeURIComponent(params.token)}/unlock`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ password: params.password }),
    })
  },

  async uploadToPublicRequest(params: {
    readonly token: string
    readonly files: readonly File[]
  }): Promise<readonly string[]> {
    const fd = new FormData()
    for (const f of params.files) {
      fd.append('files', f, f.name)
    }
    const raw = await requestJSON(`/api/public/requests/${encodeURIComponent(params.token)}/upload`, {
      method: 'POST',
      body: fd,
    })
    if (isRecord(raw) && Array.isArray(raw.uploaded)) {
      return raw.uploaded.filter((x): x is string => typeof x === 'string')
    }
    return []
  },

  // --- Automation: Scheduled Tasks ---
  async listScheduledTasks(): Promise<readonly ScheduledTaskItem[]> {
    const raw = await requestJSON('/api/automation/tasks')
    if (!isRecord(raw) || !Array.isArray(raw.tasks)) return []
    const out: ScheduledTaskItem[] = []
    for (const t of raw.tasks) {
      if (!isRecord(t)) continue
      const k = t.kind === 'backup' || t.kind === 'shell' ? t.kind : 'recycle_cleanup'
      out.push({
        id: typeof t.id === 'number' ? t.id : 0,
        name: typeof t.name === 'string' ? t.name : '',
        kind: k,
        schedule: typeof t.schedule === 'string' ? t.schedule : '',
        configJson: typeof t.configJson === 'string' ? t.configJson : '{}',
        enabled: Boolean(t.enabled),
        lastRunAt: typeof t.lastRunAt === 'number' ? t.lastRunAt : 0,
        lastStatus: typeof t.lastStatus === 'string' ? t.lastStatus : '',
        lastOutput: typeof t.lastOutput === 'string' ? t.lastOutput : '',
        createdAt: typeof t.createdAt === 'number' ? t.createdAt : 0,
      })
    }
    return out
  },

  async createScheduledTask(params: {
    readonly name: string
    readonly kind: ScheduledTaskKind
    readonly schedule: string
    readonly config: Record<string, unknown>
    readonly enabled?: boolean
  }): Promise<void> {
    await requestJSON('/api/automation/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async updateScheduledTask(id: number, params: { readonly enabled?: boolean; readonly schedule?: string }): Promise<void> {
    await requestJSON(`/api/automation/tasks/${id}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async deleteScheduledTask(id: number): Promise<void> {
    await requestJSON(`/api/automation/tasks/${id}`, { method: 'DELETE' })
  },

  async runScheduledTask(id: number): Promise<{ readonly ok: boolean; readonly output: string; readonly error: string }> {
    const raw = await requestJSON(`/api/automation/tasks/${id}/run`, { method: 'POST' })
    if (!isRecord(raw)) return { ok: false, output: '', error: '응답 오류' }
    return {
      ok: Boolean(raw.ok),
      output: typeof raw.output === 'string' ? raw.output : '',
      error: typeof raw.error === 'string' ? raw.error : '',
    }
  },

  // --- Automation: Backup Jobs & Snapshots ---
  async listBackupJobs(): Promise<readonly BackupJobItem[]> {
    const raw = await requestJSON('/api/automation/backups')
    if (!isRecord(raw) || !Array.isArray(raw.backups)) return []
    const out: BackupJobItem[] = []
    for (const b of raw.backups) {
      if (!isRecord(b)) continue
      const mode: BackupMode = b.mode === 'mirror' ? 'mirror' : 'archive'
      out.push({
        id: typeof b.id === 'number' ? b.id : 0,
        name: typeof b.name === 'string' ? b.name : '',
        srcRootId: typeof b.srcRootId === 'string' ? b.srcRootId : '',
        srcRelPath: typeof b.srcRelPath === 'string' ? b.srcRelPath : '',
        dstRootId: typeof b.dstRootId === 'string' ? b.dstRootId : '',
        dstRelPath: typeof b.dstRelPath === 'string' ? b.dstRelPath : '',
        mode,
        keepCount: typeof b.keepCount === 'number' ? b.keepCount : 5,
        lastRunAt: typeof b.lastRunAt === 'number' ? b.lastRunAt : 0,
        lastStatus: typeof b.lastStatus === 'string' ? b.lastStatus : '',
        lastError: typeof b.lastError === 'string' ? b.lastError : '',
        createdAt: typeof b.createdAt === 'number' ? b.createdAt : 0,
      })
    }
    return out
  },

  async createBackupJob(params: {
    readonly name: string
    readonly srcRootId: string
    readonly srcRelPath: string
    readonly dstRootId: string
    readonly dstRelPath: string
    readonly mode: BackupMode
    readonly keepCount: number
  }): Promise<void> {
    await requestJSON('/api/automation/backups', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async deleteBackupJob(id: number): Promise<void> {
    await requestJSON(`/api/automation/backups/${id}`, { method: 'DELETE' })
  },

  async runBackupJob(id: number): Promise<string> {
    const raw = await requestJSON(`/api/automation/backups/${id}/run`, { method: 'POST' })
    return isRecord(raw) && typeof raw.summary === 'string' ? raw.summary : '백업 완료'
  },

  async listBackupSnapshots(id: number): Promise<readonly BackupSnapshotItem[]> {
    const raw = await requestJSON(`/api/automation/backups/${id}/snapshots`)
    if (!isRecord(raw) || !Array.isArray(raw.snapshots)) return []
    const out: BackupSnapshotItem[] = []
    for (const s of raw.snapshots) {
      if (!isRecord(s)) continue
      out.push({
        name: typeof s.name === 'string' ? s.name : '',
        size: typeof s.size === 'number' ? s.size : 0,
        createdAt: typeof s.createdAt === 'number' ? s.createdAt : 0,
      })
    }
    return out
  },

  async restoreBackupSnapshot(id: number, archiveName: string): Promise<number> {
    const raw = await requestJSON(`/api/automation/backups/${id}/restore`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ archiveName }),
    })
    return isRecord(raw) && typeof raw.restoredCount === 'number' ? raw.restoredCount : 0
  },

  // --- Workspace: Quick Drop Notes & Clipboard ---
  async listQuickNotes(): Promise<readonly QuickNoteItem[]> {
    const raw = await requestJSON('/api/notes')
    if (!isRecord(raw) || !Array.isArray(raw.notes)) return []
    const out: QuickNoteItem[] = []
    for (const n of raw.notes) {
      if (!isRecord(n)) continue
      const kind: QuickNoteKind = n.kind === 'note' || n.kind === 'link' ? n.kind : 'clip'
      out.push({
        id: typeof n.id === 'number' ? n.id : 0,
        title: typeof n.title === 'string' ? n.title : '',
        content: typeof n.content === 'string' ? n.content : '',
        kind,
        pinned: Boolean(n.pinned),
        createdAt: typeof n.createdAt === 'number' ? n.createdAt : 0,
        updatedAt: typeof n.updatedAt === 'number' ? n.updatedAt : 0,
      })
    }
    return out
  },

  async createQuickNote(params: {
    readonly title: string
    readonly content: string
    readonly kind?: QuickNoteKind
    readonly pinned?: boolean
  }): Promise<void> {
    await requestJSON('/api/notes', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async updateQuickNote(
    id: number,
    params: { readonly title?: string; readonly content?: string; readonly kind?: QuickNoteKind; readonly pinned?: boolean },
  ): Promise<void> {
    await requestJSON(`/api/notes/${id}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async deleteQuickNote(id: number): Promise<void> {
    await requestJSON(`/api/notes/${id}`, { method: 'DELETE' })
  },

  // --- Workspace: External Service Bookmarks ---
  async listServiceBookmarks(): Promise<readonly ServiceBookmarkItem[]> {
    const raw = await requestJSON('/api/bookmarks')
    if (!isRecord(raw) || !Array.isArray(raw.bookmarks)) return []
    const out: ServiceBookmarkItem[] = []
    for (const b of raw.bookmarks) {
      if (!isRecord(b)) continue
      out.push({
        id: typeof b.id === 'number' ? b.id : 0,
        name: typeof b.name === 'string' ? b.name : '',
        url: typeof b.url === 'string' ? b.url : '',
        description: typeof b.description === 'string' ? b.description : '',
        category: typeof b.category === 'string' ? b.category : '일반',
        iconColor: typeof b.iconColor === 'string' ? b.iconColor : '#0086e5',
        sortOrder: typeof b.sortOrder === 'number' ? b.sortOrder : 0,
        createdAt: typeof b.createdAt === 'number' ? b.createdAt : 0,
      })
    }
    return out
  },

  async createServiceBookmark(params: {
    readonly name: string
    readonly url: string
    readonly description: string
    readonly category: string
    readonly iconColor: string
  }): Promise<void> {
    await requestJSON('/api/bookmarks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async updateServiceBookmark(
    id: number,
    params: {
      readonly name: string
      readonly url: string
      readonly description: string
      readonly category: string
      readonly iconColor: string
    },
  ): Promise<void> {
    await requestJSON(`/api/bookmarks/${id}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    })
  },

  async deleteServiceBookmark(id: number): Promise<void> {
    await requestJSON(`/api/bookmarks/${id}`, { method: 'DELETE' })
  },

  // --- Notifications: External Push Webhooks (Discord / Telegram) ---
  async fetchNotificationWebhooks(): Promise<NotificationWebhookConfig> {
    const raw = await requestJSON('/api/notifications/webhooks')
    if (!isRecord(raw)) {
      return {
        enabled: false,
        minLevel: 'warning',
        discordEnabled: false,
        discordWebhookUrl: '',
        telegramEnabled: false,
        telegramBotToken: '',
        telegramChatId: '',
      }
    }
    const minLevel: WebhookMinLevel =
      raw.minLevel === 'info' || raw.minLevel === 'critical' ? raw.minLevel : 'warning'
    return {
      enabled: Boolean(raw.enabled),
      minLevel,
      discordEnabled: Boolean(raw.discordEnabled),
      discordWebhookUrl: typeof raw.discordWebhookUrl === 'string' ? raw.discordWebhookUrl : '',
      telegramEnabled: Boolean(raw.telegramEnabled),
      telegramBotToken: typeof raw.telegramBotToken === 'string' ? raw.telegramBotToken : '',
      telegramChatId: typeof raw.telegramChatId === 'string' ? raw.telegramChatId : '',
    }
  },

  async saveNotificationWebhooks(cfg: NotificationWebhookConfig): Promise<NotificationWebhookConfig> {
    const raw = await requestJSON('/api/notifications/webhooks', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(cfg),
    })
    if (!isRecord(raw)) return cfg
    const minLevel: WebhookMinLevel =
      raw.minLevel === 'info' || raw.minLevel === 'critical' ? raw.minLevel : 'warning'
    return {
      enabled: Boolean(raw.enabled),
      minLevel,
      discordEnabled: Boolean(raw.discordEnabled),
      discordWebhookUrl: typeof raw.discordWebhookUrl === 'string' ? raw.discordWebhookUrl : '',
      telegramEnabled: Boolean(raw.telegramEnabled),
      telegramBotToken: typeof raw.telegramBotToken === 'string' ? raw.telegramBotToken : '',
      telegramChatId: typeof raw.telegramChatId === 'string' ? raw.telegramChatId : '',
    }
  },

  async testNotificationWebhooks(cfg: NotificationWebhookConfig): Promise<void> {
    await requestJSON('/api/notifications/webhooks/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(cfg),
    })
  },
}
