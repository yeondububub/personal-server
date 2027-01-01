export type AccessTier = 'public' | 'private'

export type FileKind = 'dir' | 'video' | 'audio' | 'image' | 'code' | 'archive' | 'file'

export type ClockFormat = '12h' | '24h'
export type WallpaperMode = 'preset' | 'custom'
export type WallpaperPreset = 'ocean' | 'mist' | 'slate'

export interface AppSettings {
  readonly siteTitle: string
  readonly clockFormat: ClockFormat
  readonly wallpaperMode: WallpaperMode
  readonly wallpaperPreset: WallpaperPreset
  readonly hasCustomWallpaper: boolean
  readonly hasCustomFavicon: boolean
  readonly updatedAt: number
}

export type UserRole = 'admin' | 'user'
export type MountPerm = 'rw' | 'ro' | 'none'

export interface UserInfo {
  readonly id: number
  readonly username: string
  readonly role: UserRole
}

export interface ManagedUser {
  readonly id: number
  readonly username: string
  readonly role: UserRole
  readonly totpEnabled: boolean
  readonly createdAt: number
  readonly permissions: Readonly<Record<string, MountPerm>>
}

export interface NetworkInterfaceInfo {
  readonly name: string
  readonly mac: string
  readonly mtu: number
  readonly up: boolean
  readonly running: boolean
  readonly loopback: boolean
  readonly ipv4: readonly string[]
  readonly ipv6: readonly string[]
  readonly bytesSent: number
  readonly bytesRecv: number
  readonly kind: string
}

export interface VPNStatus {
  readonly name: string
  readonly installed: boolean
  readonly connected: boolean
  readonly state: string
  readonly ips: readonly string[]
  readonly hostname: string
  readonly peers: number
  readonly detail: string
}

export interface NetworkStatusResult {
  readonly hostname: string
  readonly interfaces: readonly NetworkInterfaceInfo[]
  readonly vpns: readonly VPNStatus[]
}

export interface FirewallRule {
  readonly number: number
  readonly to: string
  readonly action: string
  readonly from: string
  readonly comment: string
}

export interface FirewallStatus {
  readonly available: boolean
  readonly active: boolean
  readonly defaultIncoming: string
  readonly defaultOutgoing: string
  readonly rules: readonly FirewallRule[]
  readonly reason: string
}

export interface SystemdUnit {
  readonly unit: string
  readonly load: string
  readonly active: string
  readonly sub: string
  readonly description: string
  readonly important: boolean
  readonly protected: boolean
}

export interface SystemdListResult {
  readonly available: boolean
  readonly units: readonly SystemdUnit[]
  readonly reason: string
}

export interface ServiceLogsResult {
  readonly unit: string
  readonly lines: readonly string[]
}

export type AuthStatus =
  | { readonly kind: 'loading' }
  | { readonly kind: 'unauthenticated'; readonly accessTier: AccessTier }
  | { readonly kind: 'authenticated'; readonly accessTier: AccessTier; readonly user: UserInfo }

export type LoginResult =
  | { readonly kind: 'authenticated'; readonly status: AuthStatus }
  | { readonly kind: 'totp_required'; readonly accessTier: AccessTier }

export interface SessionInfo {
  readonly id: string
  readonly ipAddress: string
  readonly userAgent: string
  readonly deviceLabel: string
  readonly accessTier: AccessTier
  readonly createdAt: number
  readonly lastSeenAt: number
  readonly expiresAt: number
  readonly isCurrent: boolean
}

export interface LoginHistoryEntry {
  readonly id: number
  readonly username: string
  readonly ipAddress: string
  readonly userAgent: string
  readonly deviceLabel: string
  readonly accessTier: AccessTier
  readonly success: boolean
  readonly reason: string
  readonly createdAt: number
}

export interface TotpSetupData {
  readonly secret: string
  readonly otpauthUri: string
  readonly qrSvg: string
}

export type StorageHealth = 'healthy' | 'warning' | 'critical' | 'unknown'

export interface StoragePartitionInfo {
  readonly name: string
  readonly device: string
  readonly sizeBytes: number
  readonly fsType: string
  readonly mountpoint: string
  readonly label: string
  readonly uuid: string
}

export interface StoragePhysicalDrive {
  readonly name: string
  readonly device: string
  readonly model: string
  readonly vendor: string
  readonly serial: string
  readonly firmware: string
  readonly driveType: string
  readonly transport: string
  readonly sizeBytes: number
  readonly removable: boolean
  readonly health: StorageHealth
  readonly temperatureC: number | null
  readonly powerOnHours: number | null
  readonly partitions: readonly StoragePartitionInfo[]
  readonly readBytesPerSec: number
  readonly writeBytesPerSec: number
}

export interface StorageVolumeInfo {
  readonly id: string
  readonly name: string
  readonly device: string
  readonly mountpoint: string
  readonly fsType: string
  readonly readOnly: boolean
  readonly totalBytes: number
  readonly usedBytes: number
  readonly freeBytes: number
  readonly usedPercent: number
  readonly health: StorageHealth
}

export interface StorageSummaryInfo {
  readonly totalCapacityBytes: number
  readonly usedBytes: number
  readonly freeBytes: number
  readonly usedPercent: number
  readonly driveCount: number
  readonly volumeCount: number
  readonly smartctlAvailable: boolean
}

export interface StorageOverview {
  readonly os: string
  readonly hostname: string
  readonly collectedAt: number
  readonly health: StorageHealth
  readonly healthMessage: string
  readonly summary: StorageSummaryInfo
  readonly drives: readonly StoragePhysicalDrive[]
  readonly volumes: readonly StorageVolumeInfo[]
}

export interface SmartAttribute {
  readonly id: number
  readonly name: string
  readonly value: number
  readonly worst: number
  readonly threshold: number
  readonly rawString: string
  readonly status: 'ok' | 'warning' | 'failed'
}

export interface SmartDetail {
  readonly device: string
  readonly available: boolean
  readonly message: string
  readonly model: string
  readonly serial: string
  readonly firmware: string
  readonly protocol: string
  readonly passed: boolean | null
  readonly temperatureC: number | null
  readonly powerOnHours: number | null
  readonly powerCycles: number | null
  readonly percentageUsed: number | null
  readonly attributes: readonly SmartAttribute[]
}

export type NotificationLevel = 'info' | 'warning' | 'critical'
export type NotificationCategory = 'system' | 'security' | 'storage'

export interface NotificationItem {
  readonly id: number
  readonly level: NotificationLevel
  readonly category: NotificationCategory
  readonly title: string
  readonly message: string
  readonly read: boolean
  readonly createdAt: number
}

export interface NotificationsResult {
  readonly notifications: readonly NotificationItem[]
  readonly unreadCount: number
}

export interface FileSearchResult {
  readonly rootId: string
  readonly basePath: string
  readonly entries: readonly FileEntry[]
  readonly truncated: boolean
}

export interface FileStatInfo {
  readonly rootId: string
  readonly rootName: string
  readonly relPath: string
  readonly name: string
  readonly isDir: boolean
  readonly kind: FileKind
  readonly sizeBytes: number
  readonly totalBytes: number
  readonly fileCount: number
  readonly dirCount: number
  readonly modTime: number
  readonly mode: string
  readonly readOnly: boolean
}

export interface DiskUsageChild {
  readonly name: string
  readonly relPath: string
  readonly isDir: boolean
  readonly kind: FileKind
  readonly bytes: number
  readonly fileCount: number
  readonly dirCount: number
  readonly percent: number
}

export interface DiskUsageLargeFile {
  readonly name: string
  readonly relPath: string
  readonly parentRel: string
  readonly kind: FileKind
  readonly bytes: number
  readonly modTime: number
}

export interface DiskUsageKindStat {
  readonly kind: FileKind
  readonly bytes: number
  readonly count: number
  readonly percent: number
}

export interface DiskUsageResponse {
  readonly rootId: string
  readonly rootName: string
  readonly relPath: string
  readonly totalBytes: number
  readonly fileCount: number
  readonly dirCount: number
  readonly scannedMs: number
  readonly truncated: boolean
  readonly children: readonly DiskUsageChild[]
  readonly largestFiles: readonly DiskUsageLargeFile[]
  readonly byKind: readonly DiskUsageKindStat[]
}

export interface DuplicateFileEntry {
  readonly name: string
  readonly relPath: string
  readonly parentRel: string
  readonly kind: FileKind
  readonly modTime: number
}

export interface DuplicateGroup {
  readonly hash: string
  readonly size: number
  readonly count: number
  readonly wastedBytes: number
  readonly files: readonly DuplicateFileEntry[]
}

export interface DuplicatesResponse {
  readonly rootId: string
  readonly rootName: string
  readonly relPath: string
  readonly readOnly: boolean
  readonly scannedFiles: number
  readonly scannedMs: number
  readonly truncated: boolean
  readonly totalGroups: number
  readonly duplicateFiles: number
  readonly reclaimableBytes: number
  readonly groups: readonly DuplicateGroup[]
}

export interface NetworkIfaceInfo {
  readonly name: string
  readonly mac: string
  readonly ipv4: readonly string[]
  readonly isTailscale: boolean
  readonly up: boolean
}

export interface SystemInfo {
  readonly hostname: string
  readonly os: string
  readonly arch: string
  readonly platform: string
  readonly platformVersion: string
  readonly kernelVersion: string
  readonly goVersion: string
  readonly cpuModel: string
  readonly cpuCores: number
  readonly memTotalBytes: number
  readonly memUsedBytes: number
  readonly uptimeSeconds: number
  readonly appUptimeSec: number
  readonly accessTier: AccessTier
  readonly tailscaleIp: string
  readonly publicAddr: string
  readonly privateAddr: string
  readonly interfaces: readonly NetworkIfaceInfo[]
}

export interface AuditLogEntry {
  readonly id: number
  readonly level: string
  readonly category: string
  readonly actor: string
  readonly action: string
  readonly target: string
  readonly detail: string
  readonly createdAt: number
}

export interface SystemLogsResult {
  readonly available: boolean
  readonly source: string
  readonly message: string
  readonly lines: readonly string[]
}

export interface MountRoot {
  readonly id: string
  readonly name: string
  readonly readOnly: boolean
  readonly privateOnly: boolean
}

export interface MountInfo {
  readonly id: string
  readonly name: string
  readonly hostPath: string
  readonly readOnly: boolean
  readonly privateOnly: boolean
  readonly exists: boolean
  readonly createdAt: number
}

export interface HostQuickPath {
  readonly label: string
  readonly path: string
}

export interface HostDirEntry {
  readonly name: string
  readonly path: string
}

export interface HostBrowseResult {
  readonly currentPath: string
  readonly parentPath: string
  readonly quickPaths: readonly HostQuickPath[]
  readonly directories: readonly HostDirEntry[]
}

export interface FileEntry {
  readonly name: string
  readonly relPath: string
  readonly isDir: boolean
  readonly size: number
  readonly modTime: number
  readonly kind: FileKind
}

export interface FileListResult {
  readonly rootId: string
  readonly relPath: string
  readonly readOnly: boolean
  readonly entries: readonly FileEntry[]
}

export interface TextDocument {
  readonly rootId: string
  readonly relPath: string
  readonly name: string
  readonly content: string
  readonly size: number
  readonly modTime: number
  readonly readOnly: boolean
}

export interface SubtitleTrack {
  readonly name: string
  readonly format: string
  readonly relPath: string
}

export type MediaPlaybackMode = 'direct' | 'hls'

export type HlsHwAccel = 'vaapi' | 'software' | 'copy'

export interface MediaInfo {
  readonly name: string
  readonly rootId: string
  readonly relPath: string
  readonly size: number
  readonly positionSec: number
  readonly durationSec: number
  readonly subtitles: readonly SubtitleTrack[]
  readonly playbackMode: MediaPlaybackMode
  readonly videoCodec: string
  readonly audioCodec: string
  readonly ffmpegAvailable: boolean
}

export interface HlsStartResult {
  readonly sessionId: string
  readonly playlistUrl: string
  readonly hwAccel: HlsHwAccel
  readonly startSec: number
}

export type ConvertJobStatus = 'queued' | 'running' | 'done' | 'error' | 'cancelled'

export interface ConvertJob {
  readonly id: string
  readonly rootId: string
  readonly srcRelPath: string
  readonly dstRelPath: string
  readonly fileName: string
  readonly dstFileName: string
  readonly status: ConvertJobStatus
  readonly progress: number
  readonly hwAccel: HlsHwAccel
  readonly durationSec: number
  readonly outTimeSec: number
  readonly replaceOriginal: boolean
  readonly error: string
  readonly createdAt: number
  readonly updatedAt: number
}

export interface ShareItem {
  readonly token: string
  readonly rootId: string
  readonly relPath: string
  readonly name: string
  readonly isDir: boolean
  readonly hasPassword: boolean
  readonly allowDownload: boolean
  readonly expiresAt: number
  readonly createdAt: number
}

export interface SharesListResult {
  readonly shares: readonly ShareItem[]
  readonly publicBaseUrl: string
}

export type PublicShareState =
  | {
      readonly kind: 'locked'
      readonly token: string
      readonly expiresAt: number
    }
  | {
      readonly kind: 'unlocked'
      readonly token: string
      readonly requiresPassword: boolean
      readonly name: string
      readonly isDir: boolean
      readonly size: number
      readonly fileKind: FileKind
      readonly allowDownload: boolean
      readonly expiresAt: number
      readonly subtitles: readonly SubtitleTrack[]
    }

export interface DiskSummary {
  readonly id: string
  readonly name: string
  readonly totalBytes: number
  readonly freeBytes: number
}

export interface SystemSummary {
  readonly accessTier: AccessTier
  readonly goOS: string
  readonly goArch: string
  readonly cpuCores: number
  readonly uptimeSeconds: number
  readonly appMemoryBytes: number
  readonly disks: readonly DiskSummary[]
}

export interface MonitorSnapshot {
  readonly timestamp: number
  readonly hostname: string
  readonly os: string
  readonly platform: string
  readonly cpuTotalPercent: number
  readonly cpuPerCore: readonly number[]
  readonly memTotalBytes: number
  readonly memUsedBytes: number
  readonly memUsedPercent: number
  readonly swapTotalBytes: number
  readonly swapUsedBytes: number
  readonly netRxBytesPerSec: number
  readonly netTxBytesPerSec: number
  readonly uptimeSeconds: number
  readonly disks: readonly DiskSummary[]
}

export type TerminalTargetKind = 'host' | 'docker'

export interface TerminalTarget {
  readonly kind: TerminalTargetKind
  readonly id: string
  readonly label: string
}

export interface UploadInitResult {
  readonly uploadId: string
  readonly chunkSize: number
}

export type WargameMode = 'compose' | 'dockerfile' | 'template'

export type WargameTemplateKind = '' | 'pwn-socat' | 'python-flask' | 'php-apache' | 'node-express'

export type WargameStatus = 'detected' | 'building' | 'running' | 'stopped' | 'failed'

export type WargameConnKind = 'nc' | 'http'

export interface WargamePortBinding {
  readonly service: string
  readonly containerPort: number
  readonly hostPort: number
  readonly protocol: string
  readonly connKind: WargameConnKind
}

export interface WargameInstance {
  readonly id: string
  readonly name: string
  readonly mode: WargameMode
  readonly templateKind: WargameTemplateKind
  readonly entrypointFile: string
  readonly composeFile: string
  readonly relaxSecurity: boolean
  readonly status: WargameStatus
  readonly bindIp: string
  readonly ports: readonly WargamePortBinding[]
  readonly warnings: readonly string[]
  readonly expiresAt: number
  readonly createdAt: number
  readonly lastError: string
}

export interface WargameListResult {
  readonly dockerAvailable: boolean
  readonly dockerError: string
  readonly bindIp: string
  readonly instances: readonly WargameInstance[]
}

export interface WargameLogsResult {
  readonly buildLog: string
  readonly containerLog: string
  readonly status: WargameStatus
}

export interface DockerDiskUsageItem {
  readonly type: string
  readonly totalCount: string
  readonly active: string
  readonly size: string
  readonly reclaimable: string
}

export interface DockerOverview {
  readonly available: boolean
  readonly error: string
  readonly serverVersion: string
  readonly containersRunning: number
  readonly containersStopped: number
  readonly imagesCount: number
  readonly volumesCount: number
  readonly networksCount: number
  readonly diskUsage: readonly DockerDiskUsageItem[]
}

export interface DockerContainer {
  readonly id: string
  readonly name: string
  readonly image: string
  readonly state: string
  readonly status: string
  readonly ports: string
  readonly createdAt: string
  readonly isWargame: boolean
  readonly cpuPercent: string
  readonly memUsage: string
  readonly memPercent: string
}

export interface DockerContainerMount {
  readonly type: string
  readonly source: string
  readonly destination: string
  readonly rw: boolean
}

export interface DockerContainerInspect {
  readonly id: string
  readonly name: string
  readonly image: string
  readonly state: string
  readonly restartPolicy: string
  readonly env: readonly string[]
  readonly mounts: readonly DockerContainerMount[]
  readonly networks: readonly string[]
  readonly ports: readonly string[]
}

export interface DockerImage {
  readonly id: string
  readonly repository: string
  readonly tag: string
  readonly size: string
  readonly createdAt: string
  readonly inUse: boolean
}

export interface DockerStack {
  readonly name: string
  readonly status: string
  readonly servicesCount: number
  readonly runningCount: number
  readonly updatedAt: string
}

export interface DockerStackDetail {
  readonly name: string
  readonly composeYaml: string
  readonly status: string
}

export interface DockerVolume {
  readonly name: string
  readonly driver: string
  readonly mountpoint: string
  readonly createdAt: string
}

export interface DockerNetwork {
  readonly id: string
  readonly name: string
  readonly driver: string
  readonly scope: string
}

// Runtime boundary validators

export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function readString(obj: Record<string, unknown>, key: string, fallback = ''): string {
  const val = obj[key]
  return typeof val === 'string' ? val : fallback
}

function readNumber(obj: Record<string, unknown>, key: string, fallback = 0): number {
  const val = obj[key]
  return typeof val === 'number' && Number.isFinite(val) ? val : fallback
}

function readBoolean(obj: Record<string, unknown>, key: string, fallback = false): boolean {
  const val = obj[key]
  return typeof val === 'boolean' ? val : fallback
}

function parseAccessTier(raw: unknown): AccessTier {
  return raw === 'private' ? 'private' : 'public'
}

function parseFileKind(raw: unknown): FileKind {
  switch (raw) {
    case 'dir':
    case 'video':
    case 'audio':
    case 'image':
    case 'code':
    case 'archive':
    case 'file':
      return raw
    default:
      return 'file'
  }
}

export function extractErrorMessage(payload: unknown, fallback: string): string {
  if (isRecord(payload) && typeof payload.error === 'string' && payload.error.trim() !== '') {
    return payload.error
  }
  return fallback
}

export function parseAppSettings(payload: unknown): AppSettings {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 설정 응답입니다.')
  }
  const rawClock = readString(payload, 'clockFormat', '24h')
  const clockFormat: ClockFormat = rawClock === '12h' ? '12h' : '24h'
  const rawMode = readString(payload, 'wallpaperMode', 'preset')
  const wallpaperMode: WallpaperMode = rawMode === 'custom' ? 'custom' : 'preset'
  const rawPreset = readString(payload, 'wallpaperPreset', 'ocean')
  const wallpaperPreset: WallpaperPreset =
    rawPreset === 'mist' || rawPreset === 'slate' ? rawPreset : 'ocean'

  return {
    siteTitle: readString(payload, 'siteTitle', 'Personal Server') || 'Personal Server',
    clockFormat,
    wallpaperMode,
    wallpaperPreset,
    hasCustomWallpaper: readBoolean(payload, 'hasCustomWallpaper'),
    hasCustomFavicon: readBoolean(payload, 'hasCustomFavicon'),
    updatedAt: readNumber(payload, 'updatedAt'),
  }
}

export function parseAuthStatus(payload: unknown): AuthStatus {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 인증 응답입니다.')
  }
  const accessTier = parseAccessTier(payload.accessTier)
  const authenticated = readBoolean(payload, 'authenticated')
  if (authenticated && isRecord(payload.user)) {
    return {
      kind: 'authenticated',
      accessTier,
      user: {
        id: readNumber(payload.user, 'id'),
        username: readString(payload.user, 'username'),
        role: readString(payload.user, 'role', 'admin') === 'user' ? 'user' : 'admin',
      },
    }
  }
  return {
    kind: 'unauthenticated',
    accessTier,
  }
}

export function parseLoginResult(payload: unknown): LoginResult {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 로그인 응답입니다.')
  }
  const accessTier = parseAccessTier(payload.accessTier)
  if (readBoolean(payload, 'totpRequired')) {
    return { kind: 'totp_required', accessTier }
  }
  return { kind: 'authenticated', status: parseAuthStatus(payload) }
}

export function parseSessionsList(payload: unknown): readonly SessionInfo[] {
  if (!isRecord(payload) || !Array.isArray(payload.sessions)) {
    return []
  }
  const out: SessionInfo[] = []
  for (const item of payload.sessions) {
    if (!isRecord(item)) continue
    const id = readString(item, 'id')
    if (id === '') continue
    out.push({
      id,
      ipAddress: readString(item, 'ipAddress'),
      userAgent: readString(item, 'userAgent'),
      deviceLabel: readString(item, 'deviceLabel', '알 수 없는 기기'),
      accessTier: parseAccessTier(item.accessTier),
      createdAt: readNumber(item, 'createdAt'),
      lastSeenAt: readNumber(item, 'lastSeenAt'),
      expiresAt: readNumber(item, 'expiresAt'),
      isCurrent: readBoolean(item, 'isCurrent'),
    })
  }
  return out
}

export function parseLoginHistory(payload: unknown): readonly LoginHistoryEntry[] {
  if (!isRecord(payload) || !Array.isArray(payload.history)) {
    return []
  }
  const out: LoginHistoryEntry[] = []
  for (const item of payload.history) {
    if (!isRecord(item)) continue
    out.push({
      id: readNumber(item, 'id'),
      username: readString(item, 'username'),
      ipAddress: readString(item, 'ipAddress'),
      userAgent: readString(item, 'userAgent'),
      deviceLabel: readString(item, 'deviceLabel', '알 수 없는 기기'),
      accessTier: parseAccessTier(item.accessTier),
      success: readBoolean(item, 'success'),
      reason: readString(item, 'reason'),
      createdAt: readNumber(item, 'createdAt'),
    })
  }
  return out
}

export function parseTotpStatus(payload: unknown): boolean {
  if (!isRecord(payload)) {
    return false
  }
  return readBoolean(payload, 'enabled')
}

export function parseTotpSetup(payload: unknown): TotpSetupData {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 2단계 인증 설정 응답입니다.')
  }
  return {
    secret: readString(payload, 'secret'),
    otpauthUri: readString(payload, 'otpauthUri'),
    qrSvg: readString(payload, 'qrSvg'),
  }
}

export function parseRevokeSessionResult(payload: unknown): { readonly revokedSelf: boolean } {
  if (!isRecord(payload)) {
    return { revokedSelf: false }
  }
  return { revokedSelf: readBoolean(payload, 'revokedSelf') }
}

export function parseRevokeOthersResult(payload: unknown): { readonly revokedCount: number } {
  if (!isRecord(payload)) {
    return { revokedCount: 0 }
  }
  return { revokedCount: readNumber(payload, 'revokedCount') }
}

function parseStorageHealth(val: unknown): StorageHealth {
  if (val === 'healthy' || val === 'warning' || val === 'critical') {
    return val
  }
  return 'unknown'
}

function readNullableNumber(obj: Record<string, unknown>, key: string): number | null {
  const val = obj[key]
  return typeof val === 'number' && Number.isFinite(val) ? val : null
}

function readNullableBoolean(obj: Record<string, unknown>, key: string): boolean | null {
  const val = obj[key]
  return typeof val === 'boolean' ? val : null
}

export function parseStorageOverview(payload: unknown): StorageOverview {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 스토리지 응답입니다.')
  }
  const rawSummary = isRecord(payload.summary) ? payload.summary : {}
  const drives: StoragePhysicalDrive[] = []
  if (Array.isArray(payload.drives)) {
    for (const item of payload.drives) {
      if (!isRecord(item)) continue
      const partitions: StoragePartitionInfo[] = []
      if (Array.isArray(item.partitions)) {
        for (const p of item.partitions) {
          if (!isRecord(p)) continue
          partitions.push({
            name: readString(p, 'name'),
            device: readString(p, 'device'),
            sizeBytes: readNumber(p, 'sizeBytes'),
            fsType: readString(p, 'fsType'),
            mountpoint: readString(p, 'mountpoint'),
            label: readString(p, 'label'),
            uuid: readString(p, 'uuid'),
          })
        }
      }
      drives.push({
        name: readString(item, 'name'),
        device: readString(item, 'device'),
        model: readString(item, 'model'),
        vendor: readString(item, 'vendor'),
        serial: readString(item, 'serial'),
        firmware: readString(item, 'firmware'),
        driveType: readString(item, 'driveType', 'Disk'),
        transport: readString(item, 'transport'),
        sizeBytes: readNumber(item, 'sizeBytes'),
        removable: readBoolean(item, 'removable'),
        health: parseStorageHealth(item.health),
        temperatureC: readNullableNumber(item, 'temperatureC'),
        powerOnHours: readNullableNumber(item, 'powerOnHours'),
        partitions,
        readBytesPerSec: readNumber(item, 'readBytesPerSec'),
        writeBytesPerSec: readNumber(item, 'writeBytesPerSec'),
      })
    }
  }

  const volumes: StorageVolumeInfo[] = []
  if (Array.isArray(payload.volumes)) {
    for (const item of payload.volumes) {
      if (!isRecord(item)) continue
      volumes.push({
        id: readString(item, 'id'),
        name: readString(item, 'name'),
        device: readString(item, 'device'),
        mountpoint: readString(item, 'mountpoint'),
        fsType: readString(item, 'fsType'),
        readOnly: readBoolean(item, 'readOnly'),
        totalBytes: readNumber(item, 'totalBytes'),
        usedBytes: readNumber(item, 'usedBytes'),
        freeBytes: readNumber(item, 'freeBytes'),
        usedPercent: readNumber(item, 'usedPercent'),
        health: parseStorageHealth(item.health),
      })
    }
  }

  return {
    os: readString(payload, 'os'),
    hostname: readString(payload, 'hostname'),
    collectedAt: readNumber(payload, 'collectedAt'),
    health: parseStorageHealth(payload.health),
    healthMessage: readString(payload, 'healthMessage'),
    summary: {
      totalCapacityBytes: readNumber(rawSummary, 'totalCapacityBytes'),
      usedBytes: readNumber(rawSummary, 'usedBytes'),
      freeBytes: readNumber(rawSummary, 'freeBytes'),
      usedPercent: readNumber(rawSummary, 'usedPercent'),
      driveCount: readNumber(rawSummary, 'driveCount'),
      volumeCount: readNumber(rawSummary, 'volumeCount'),
      smartctlAvailable: readBoolean(rawSummary, 'smartctlAvailable'),
    },
    drives,
    volumes,
  }
}

export function parseSmartDetail(payload: unknown): SmartDetail {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 S.M.A.R.T. 응답입니다.')
  }
  const attributes: SmartAttribute[] = []
  if (Array.isArray(payload.attributes)) {
    for (const item of payload.attributes) {
      if (!isRecord(item)) continue
      const rawStatus = readString(item, 'status', 'ok')
      const status: 'ok' | 'warning' | 'failed' =
        rawStatus === 'failed' || rawStatus === 'warning' ? rawStatus : 'ok'
      attributes.push({
        id: readNumber(item, 'id'),
        name: readString(item, 'name'),
        value: readNumber(item, 'value'),
        worst: readNumber(item, 'worst'),
        threshold: readNumber(item, 'threshold'),
        rawString: readString(item, 'rawString'),
        status,
      })
    }
  }
  return {
    device: readString(payload, 'device'),
    available: readBoolean(payload, 'available'),
    message: readString(payload, 'message'),
    model: readString(payload, 'model'),
    serial: readString(payload, 'serial'),
    firmware: readString(payload, 'firmware'),
    protocol: readString(payload, 'protocol'),
    passed: readNullableBoolean(payload, 'passed'),
    temperatureC: readNullableNumber(payload, 'temperatureC'),
    powerOnHours: readNullableNumber(payload, 'powerOnHours'),
    powerCycles: readNullableNumber(payload, 'powerCycles'),
    percentageUsed: readNullableNumber(payload, 'percentageUsed'),
    attributes,
  }
}

export function parseNotificationsResult(payload: unknown): NotificationsResult {
  if (!isRecord(payload)) {
    return { notifications: [], unreadCount: 0 }
  }
  const items: NotificationItem[] = []
  if (Array.isArray(payload.notifications)) {
    for (const raw of payload.notifications) {
      if (!isRecord(raw)) continue
      const rawLevel = readString(raw, 'level', 'info')
      const level: NotificationLevel =
        rawLevel === 'critical' || rawLevel === 'warning' ? rawLevel : 'info'
      const rawCat = readString(raw, 'category', 'system')
      const category: NotificationCategory =
        rawCat === 'security' || rawCat === 'storage' ? rawCat : 'system'
      items.push({
        id: readNumber(raw, 'id'),
        level,
        category,
        title: readString(raw, 'title'),
        message: readString(raw, 'message'),
        read: readBoolean(raw, 'read'),
        createdAt: readNumber(raw, 'createdAt'),
      })
    }
  }
  return {
    notifications: items,
    unreadCount: readNumber(payload, 'unreadCount'),
  }
}

export function parseFileSearchResult(payload: unknown): FileSearchResult {
  if (!isRecord(payload)) {
    return { rootId: '', basePath: '', entries: [], truncated: false }
  }
  const entries: FileEntry[] = []
  if (Array.isArray(payload.entries)) {
    for (const item of payload.entries) {
      if (!isRecord(item)) continue
      const name = readString(item, 'name')
      if (name === '') continue
      entries.push({
        name,
        relPath: readString(item, 'relPath'),
        isDir: readBoolean(item, 'isDir'),
        size: readNumber(item, 'size'),
        modTime: readNumber(item, 'modTime'),
        kind: parseFileKind(item.kind),
      })
    }
  }
  return {
    rootId: readString(payload, 'rootId'),
    basePath: readString(payload, 'basePath'),
    entries,
    truncated: readBoolean(payload, 'truncated'),
  }
}

export function parseFileStatInfo(payload: unknown): FileStatInfo {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 파일 속성 응답입니다.')
  }
  return {
    rootId: readString(payload, 'rootId'),
    rootName: readString(payload, 'rootName'),
    relPath: readString(payload, 'relPath'),
    name: readString(payload, 'name'),
    isDir: readBoolean(payload, 'isDir'),
    kind: parseFileKind(payload.kind),
    sizeBytes: readNumber(payload, 'sizeBytes'),
    totalBytes: readNumber(payload, 'totalBytes'),
    fileCount: readNumber(payload, 'fileCount'),
    dirCount: readNumber(payload, 'dirCount'),
    modTime: readNumber(payload, 'modTime'),
    mode: readString(payload, 'mode'),
    readOnly: readBoolean(payload, 'readOnly'),
  }
}

export function parseDiskUsageResponse(payload: unknown): DiskUsageResponse {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 용량 분석 응답입니다.')
  }
  const children: DiskUsageChild[] = []
  if (Array.isArray(payload.children)) {
    for (const raw of payload.children) {
      if (!isRecord(raw)) continue
      children.push({
        name: readString(raw, 'name'),
        relPath: readString(raw, 'relPath'),
        isDir: readBoolean(raw, 'isDir'),
        kind: parseFileKind(raw.kind),
        bytes: readNumber(raw, 'bytes'),
        fileCount: readNumber(raw, 'fileCount'),
        dirCount: readNumber(raw, 'dirCount'),
        percent: readNumber(raw, 'percent'),
      })
    }
  }
  const largestFiles: DiskUsageLargeFile[] = []
  if (Array.isArray(payload.largestFiles)) {
    for (const raw of payload.largestFiles) {
      if (!isRecord(raw)) continue
      largestFiles.push({
        name: readString(raw, 'name'),
        relPath: readString(raw, 'relPath'),
        parentRel: readString(raw, 'parentRel'),
        kind: parseFileKind(raw.kind),
        bytes: readNumber(raw, 'bytes'),
        modTime: readNumber(raw, 'modTime'),
      })
    }
  }
  const byKind: DiskUsageKindStat[] = []
  if (Array.isArray(payload.byKind)) {
    for (const raw of payload.byKind) {
      if (!isRecord(raw)) continue
      byKind.push({
        kind: parseFileKind(raw.kind),
        bytes: readNumber(raw, 'bytes'),
        count: readNumber(raw, 'count'),
        percent: readNumber(raw, 'percent'),
      })
    }
  }
  return {
    rootId: readString(payload, 'rootId'),
    rootName: readString(payload, 'rootName'),
    relPath: readString(payload, 'relPath'),
    totalBytes: readNumber(payload, 'totalBytes'),
    fileCount: readNumber(payload, 'fileCount'),
    dirCount: readNumber(payload, 'dirCount'),
    scannedMs: readNumber(payload, 'scannedMs'),
    truncated: readBoolean(payload, 'truncated'),
    children,
    largestFiles,
    byKind,
  }
}

export function parseDuplicatesResponse(payload: unknown): DuplicatesResponse {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 중복 파일 응답입니다.')
  }
  const groups: DuplicateGroup[] = []
  if (Array.isArray(payload.groups)) {
    for (const rawGroup of payload.groups) {
      if (!isRecord(rawGroup)) continue
      const files: DuplicateFileEntry[] = []
      if (Array.isArray(rawGroup.files)) {
        for (const rawFile of rawGroup.files) {
          if (!isRecord(rawFile)) continue
          files.push({
            name: readString(rawFile, 'name'),
            relPath: readString(rawFile, 'relPath'),
            parentRel: readString(rawFile, 'parentRel'),
            kind: parseFileKind(rawFile.kind),
            modTime: readNumber(rawFile, 'modTime'),
          })
        }
      }
      groups.push({
        hash: readString(rawGroup, 'hash'),
        size: readNumber(rawGroup, 'size'),
        count: readNumber(rawGroup, 'count'),
        wastedBytes: readNumber(rawGroup, 'wastedBytes'),
        files,
      })
    }
  }
  return {
    rootId: readString(payload, 'rootId'),
    rootName: readString(payload, 'rootName'),
    relPath: readString(payload, 'relPath'),
    readOnly: readBoolean(payload, 'readOnly'),
    scannedFiles: readNumber(payload, 'scannedFiles'),
    scannedMs: readNumber(payload, 'scannedMs'),
    truncated: readBoolean(payload, 'truncated'),
    totalGroups: readNumber(payload, 'totalGroups'),
    duplicateFiles: readNumber(payload, 'duplicateFiles'),
    reclaimableBytes: readNumber(payload, 'reclaimableBytes'),
    groups,
  }
}

export function parseSystemInfo(payload: unknown): SystemInfo {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 시스템 정보 응답입니다.')
  }
  const interfaces: NetworkIfaceInfo[] = []
  if (Array.isArray(payload.interfaces)) {
    for (const raw of payload.interfaces) {
      if (!isRecord(raw)) continue
      const ipv4: string[] = []
      if (Array.isArray(raw.ipv4)) {
        for (const ip of raw.ipv4) {
          if (typeof ip === 'string' && ip !== '') ipv4.push(ip)
        }
      }
      interfaces.push({
        name: readString(raw, 'name'),
        mac: readString(raw, 'mac'),
        ipv4,
        isTailscale: readBoolean(raw, 'isTailscale'),
        up: readBoolean(raw, 'up'),
      })
    }
  }
  return {
    hostname: readString(payload, 'hostname'),
    os: readString(payload, 'os'),
    arch: readString(payload, 'arch'),
    platform: readString(payload, 'platform'),
    platformVersion: readString(payload, 'platformVersion'),
    kernelVersion: readString(payload, 'kernelVersion'),
    goVersion: readString(payload, 'goVersion'),
    cpuModel: readString(payload, 'cpuModel'),
    cpuCores: readNumber(payload, 'cpuCores'),
    memTotalBytes: readNumber(payload, 'memTotalBytes'),
    memUsedBytes: readNumber(payload, 'memUsedBytes'),
    uptimeSeconds: readNumber(payload, 'uptimeSeconds'),
    appUptimeSec: readNumber(payload, 'appUptimeSec'),
    accessTier: parseAccessTier(payload.accessTier),
    tailscaleIp: readString(payload, 'tailscaleIp'),
    publicAddr: readString(payload, 'publicAddr'),
    privateAddr: readString(payload, 'privateAddr'),
    interfaces,
  }
}

export function parseAuditLogs(payload: unknown): readonly AuditLogEntry[] {
  if (!isRecord(payload) || !Array.isArray(payload.logs)) {
    return []
  }
  const out: AuditLogEntry[] = []
  for (const raw of payload.logs) {
    if (!isRecord(raw)) continue
    out.push({
      id: readNumber(raw, 'id'),
      level: readString(raw, 'level', 'info'),
      category: readString(raw, 'category', 'system'),
      actor: readString(raw, 'actor'),
      action: readString(raw, 'action'),
      target: readString(raw, 'target'),
      detail: readString(raw, 'detail'),
      createdAt: readNumber(raw, 'createdAt'),
    })
  }
  return out
}

export function parseSystemLogsResult(payload: unknown): SystemLogsResult {
  if (!isRecord(payload)) {
    return { available: false, source: '', message: '', lines: [] }
  }
  const lines: string[] = []
  if (Array.isArray(payload.lines)) {
    for (const l of payload.lines) {
      if (typeof l === 'string') lines.push(l)
    }
  }
  return {
    available: readBoolean(payload, 'available'),
    source: readString(payload, 'source'),
    message: readString(payload, 'message'),
    lines,
  }
}

export function parseMountRoots(payload: unknown): readonly MountRoot[] {
  if (!isRecord(payload) || !Array.isArray(payload.roots)) {
    return []
  }
  const out: MountRoot[] = []
  for (const item of payload.roots) {
    if (isRecord(item)) {
      const id = readString(item, 'id')
      const name = readString(item, 'name', id)
      if (id !== '') {
        out.push({
          id,
          name,
          readOnly: readBoolean(item, 'readOnly'),
          privateOnly: readBoolean(item, 'privateOnly'),
        })
      }
    }
  }
  return out
}

export function parseMountsList(payload: unknown): readonly MountInfo[] {
  if (!isRecord(payload) || !Array.isArray(payload.mounts)) {
    return []
  }
  const out: MountInfo[] = []
  for (const item of payload.mounts) {
    if (!isRecord(item)) continue
    out.push({
      id: readString(item, 'id'),
      name: readString(item, 'name'),
      hostPath: readString(item, 'hostPath'),
      readOnly: readBoolean(item, 'readOnly'),
      privateOnly: readBoolean(item, 'privateOnly'),
      exists: readBoolean(item, 'exists'),
      createdAt: readNumber(item, 'createdAt'),
    })
  }
  return out
}

export function parseHostBrowse(payload: unknown): HostBrowseResult {
  if (!isRecord(payload)) {
    throw new Error('호스트 디렉토리 목록 응답이 올바르지 않습니다.')
  }
  const quickRaw = Array.isArray(payload.quickPaths) ? payload.quickPaths : []
  const quickPaths: HostQuickPath[] = []
  for (const q of quickRaw) {
    if (!isRecord(q)) continue
    quickPaths.push({
      label: readString(q, 'label'),
      path: readString(q, 'path'),
    })
  }
  const dirsRaw = Array.isArray(payload.directories) ? payload.directories : []
  const directories: HostDirEntry[] = []
  for (const d of dirsRaw) {
    if (!isRecord(d)) continue
    directories.push({
      name: readString(d, 'name'),
      path: readString(d, 'path'),
    })
  }
  return {
    currentPath: readString(payload, 'currentPath'),
    parentPath: readString(payload, 'parentPath'),
    quickPaths,
    directories,
  }
}

export function parseFileList(payload: unknown): FileListResult {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 파일 목록 응답입니다.')
  }
  const entriesRaw = Array.isArray(payload.entries) ? payload.entries : []
  const entries: FileEntry[] = []
  for (const item of entriesRaw) {
    if (!isRecord(item)) continue
    entries.push({
      name: readString(item, 'name'),
      relPath: readString(item, 'relPath'),
      isDir: readBoolean(item, 'isDir'),
      size: readNumber(item, 'size'),
      modTime: readNumber(item, 'modTime'),
      kind: parseFileKind(item.kind),
    })
  }
  return {
    rootId: readString(payload, 'rootId'),
    relPath: readString(payload, 'relPath'),
    readOnly: readBoolean(payload, 'readOnly'),
    entries,
  }
}

export function parseTextDocument(payload: unknown): TextDocument {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 텍스트 파일 응답입니다.')
  }
  return {
    rootId: readString(payload, 'rootId'),
    relPath: readString(payload, 'relPath'),
    name: readString(payload, 'name'),
    content: readString(payload, 'content'),
    size: readNumber(payload, 'size'),
    modTime: readNumber(payload, 'modTime'),
    readOnly: readBoolean(payload, 'readOnly'),
  }
}

function parseSubtitles(raw: unknown): readonly SubtitleTrack[] {
  if (!Array.isArray(raw)) return []
  const out: SubtitleTrack[] = []
  for (const s of raw) {
    if (!isRecord(s)) continue
    out.push({
      name: readString(s, 'name'),
      format: readString(s, 'format'),
      relPath: readString(s, 'relPath'),
    })
  }
  return out
}

function parseMediaPlaybackMode(raw: unknown): MediaPlaybackMode {
  return raw === 'hls' ? 'hls' : 'direct'
}

function parseHlsHwAccel(raw: unknown): HlsHwAccel {
  if (raw === 'vaapi' || raw === 'copy') return raw
  return 'software'
}

export function parseMediaInfo(payload: unknown): MediaInfo {
  if (!isRecord(payload)) {
    throw new Error('유효하지 않은 미디어 정보 응답입니다.')
  }
  return {
    name: readString(payload, 'name'),
    rootId: readString(payload, 'rootId'),
    relPath: readString(payload, 'relPath'),
    size: readNumber(payload, 'size'),
    positionSec: readNumber(payload, 'positionSec'),
    durationSec: readNumber(payload, 'durationSec'),
    subtitles: parseSubtitles(payload.subtitles),
    playbackMode: parseMediaPlaybackMode(payload.playbackMode),
    videoCodec: readString(payload, 'videoCodec'),
    audioCodec: readString(payload, 'audioCodec'),
    ffmpegAvailable: readBoolean(payload, 'ffmpegAvailable'),
  }
}

export function parseHlsStartResult(payload: unknown): HlsStartResult {
  if (!isRecord(payload)) {
    throw new Error('HLS 트랜스코딩 세션 응답이 올바르지 않습니다.')
  }
  const sessionId = readString(payload, 'sessionId')
  const playlistUrl = readString(payload, 'playlistUrl')
  if (sessionId === '' || playlistUrl === '') {
    throw new Error('HLS 세션 정보가 누락되었습니다.')
  }
  return {
    sessionId,
    playlistUrl,
    hwAccel: parseHlsHwAccel(payload.hwAccel),
    startSec: readNumber(payload, 'startSec', 0),
  }
}

function parseShareItem(raw: Record<string, unknown>): ShareItem {
  return {
    token: readString(raw, 'token'),
    rootId: readString(raw, 'rootId'),
    relPath: readString(raw, 'relPath'),
    name: readString(raw, 'name'),
    isDir: readBoolean(raw, 'isDir'),
    hasPassword: readBoolean(raw, 'hasPassword'),
    allowDownload: readBoolean(raw, 'allowDownload', true),
    expiresAt: readNumber(raw, 'expiresAt'),
    createdAt: readNumber(raw, 'createdAt'),
  }
}

export function parseSharesList(payload: unknown): SharesListResult {
  if (!isRecord(payload)) {
    return { shares: [], publicBaseUrl: '' }
  }
  const listRaw = Array.isArray(payload.shares) ? payload.shares : []
  const shares: ShareItem[] = []
  for (const item of listRaw) {
    if (isRecord(item)) {
      shares.push(parseShareItem(item))
    }
  }
  return {
    shares,
    publicBaseUrl: readString(payload, 'publicBaseUrl'),
  }
}

export function parseCreatedShare(payload: unknown): { readonly share: ShareItem; readonly publicBaseUrl: string } {
  if (!isRecord(payload) || !isRecord(payload.share)) {
    throw new Error('공유 링크 생성 응답이 올바르지 않습니다.')
  }
  return {
    share: parseShareItem(payload.share),
    publicBaseUrl: readString(payload, 'publicBaseUrl'),
  }
}

export function parsePublicShare(payload: unknown): PublicShareState {
  if (!isRecord(payload)) {
    throw new Error('공유 링크 정보를 읽을 수 없습니다.')
  }
  const locked = readBoolean(payload, 'locked')
  const token = readString(payload, 'token')
  const expiresAt = readNumber(payload, 'expiresAt')
  if (locked) {
    return { kind: 'locked', token, expiresAt }
  }
  return {
    kind: 'unlocked',
    token,
    requiresPassword: readBoolean(payload, 'requiresPassword'),
    name: readString(payload, 'name'),
    isDir: readBoolean(payload, 'isDir'),
    size: readNumber(payload, 'size'),
    fileKind: parseFileKind(payload.kind),
    allowDownload: readBoolean(payload, 'allowDownload', true),
    expiresAt,
    subtitles: parseSubtitles(payload.subtitles),
  }
}

function parseDiskSummaries(raw: unknown): readonly DiskSummary[] {
  if (!Array.isArray(raw)) return []
  const disks: DiskSummary[] = []
  for (const d of raw) {
    if (!isRecord(d)) continue
    disks.push({
      id: readString(d, 'id'),
      name: readString(d, 'name'),
      totalBytes: readNumber(d, 'totalBytes'),
      freeBytes: readNumber(d, 'freeBytes'),
    })
  }
  return disks
}

function parseNumberArray(raw: unknown): readonly number[] {
  if (!Array.isArray(raw)) return []
  const out: number[] = []
  for (const item of raw) {
    if (typeof item === 'number' && Number.isFinite(item)) {
      out.push(item)
    }
  }
  return out
}

export function parseSystemSummary(payload: unknown): SystemSummary {
  if (!isRecord(payload)) {
    throw new Error('시스템 요약 응답이 올바르지 않습니다.')
  }
  return {
    accessTier: parseAccessTier(payload.accessTier),
    goOS: readString(payload, 'goOS'),
    goArch: readString(payload, 'goArch'),
    cpuCores: readNumber(payload, 'cpuCores'),
    uptimeSeconds: readNumber(payload, 'uptimeSeconds'),
    appMemoryBytes: readNumber(payload, 'appMemoryBytes'),
    disks: parseDiskSummaries(payload.disks),
  }
}

export function parseMonitorSnapshot(payload: unknown): MonitorSnapshot {
  if (!isRecord(payload)) {
    throw new Error('리소스 모니터 스냅샷 응답이 올바르지 않습니다.')
  }
  return {
    timestamp: readNumber(payload, 'timestamp'),
    hostname: readString(payload, 'hostname'),
    os: readString(payload, 'os'),
    platform: readString(payload, 'platform'),
    cpuTotalPercent: readNumber(payload, 'cpuTotalPercent'),
    cpuPerCore: parseNumberArray(payload.cpuPerCore),
    memTotalBytes: readNumber(payload, 'memTotalBytes'),
    memUsedBytes: readNumber(payload, 'memUsedBytes'),
    memUsedPercent: readNumber(payload, 'memUsedPercent'),
    swapTotalBytes: readNumber(payload, 'swapTotalBytes'),
    swapUsedBytes: readNumber(payload, 'swapUsedBytes'),
    netRxBytesPerSec: readNumber(payload, 'netRxBytesPerSec'),
    netTxBytesPerSec: readNumber(payload, 'netTxBytesPerSec'),
    uptimeSeconds: readNumber(payload, 'uptimeSeconds'),
    disks: parseDiskSummaries(payload.disks),
  }
}

export function parseTerminalTargets(payload: unknown): readonly TerminalTarget[] {
  const listRaw: unknown[] = Array.isArray(payload)
    ? payload
    : isRecord(payload) && Array.isArray(payload.targets)
      ? payload.targets
      : []
  const out: TerminalTarget[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const kind: TerminalTargetKind = item.kind === 'docker' ? 'docker' : 'host'
    const rawId = readString(item, 'id')
    const id = rawId !== '' ? rawId : kind === 'host' ? 'host' : ''
    if (id === '') continue
    const label = readString(item, 'label', kind === 'host' ? '호스트 쉘' : id)
    out.push({ kind, id, label })
  }
  return out
}

export function parseUploadInit(payload: unknown): UploadInitResult {
  if (!isRecord(payload)) {
    throw new Error('업로드 세션 초기화 실패')
  }
  return {
    uploadId: readString(payload, 'uploadId'),
    chunkSize: readNumber(payload, 'chunkSize', 8 * 1024 * 1024),
  }
}

export function parseUploadOffset(payload: unknown): number {
  if (!isRecord(payload)) {
    throw new Error('청크 업로드 응답 오류')
  }
  return readNumber(payload, 'offset')
}

function parseWargameMode(raw: unknown): WargameMode {
  switch (raw) {
    case 'compose':
    case 'dockerfile':
    case 'template':
      return raw
    default:
      return 'template'
  }
}

function parseWargameTemplateKind(raw: unknown): WargameTemplateKind {
  switch (raw) {
    case '':
    case 'pwn-socat':
    case 'python-flask':
    case 'php-apache':
    case 'node-express':
      return raw
    default:
      return ''
  }
}

function parseWargameStatus(raw: unknown): WargameStatus {
  switch (raw) {
    case 'detected':
    case 'building':
    case 'running':
    case 'stopped':
    case 'failed':
      return raw
    default:
      return 'detected'
  }
}

function parseWargameConnKind(raw: unknown): WargameConnKind {
  return raw === 'http' ? 'http' : 'nc'
}

function parseWargamePorts(raw: unknown): readonly WargamePortBinding[] {
  if (!Array.isArray(raw)) return []
  const out: WargamePortBinding[] = []
  for (const item of raw) {
    if (!isRecord(item)) continue
    out.push({
      service: readString(item, 'service'),
      containerPort: readNumber(item, 'containerPort'),
      hostPort: readNumber(item, 'hostPort'),
      protocol: readString(item, 'protocol', 'tcp'),
      connKind: parseWargameConnKind(item.connKind),
    })
  }
  return out
}

function parseStringArray(raw: unknown): readonly string[] {
  if (!Array.isArray(raw)) return []
  const out: string[] = []
  for (const item of raw) {
    if (typeof item === 'string' && item !== '') {
      out.push(item)
    }
  }
  return out
}

function parseWargameInstanceRecord(raw: Record<string, unknown>): WargameInstance {
  return {
    id: readString(raw, 'id'),
    name: readString(raw, 'name'),
    mode: parseWargameMode(raw.mode),
    templateKind: parseWargameTemplateKind(raw.templateKind),
    entrypointFile: readString(raw, 'entrypointFile'),
    composeFile: readString(raw, 'composeFile'),
    relaxSecurity: readBoolean(raw, 'relaxSecurity'),
    status: parseWargameStatus(raw.status),
    bindIp: readString(raw, 'bindIp'),
    ports: parseWargamePorts(raw.ports),
    warnings: parseStringArray(raw.warnings),
    expiresAt: readNumber(raw, 'expiresAt'),
    createdAt: readNumber(raw, 'createdAt'),
    lastError: readString(raw, 'lastError'),
  }
}

export function parseWargameInstance(payload: unknown): WargameInstance {
  if (!isRecord(payload)) {
    throw new Error('워게임 인스턴스 응답이 올바르지 않습니다.')
  }
  const target = isRecord(payload.instance) ? payload.instance : payload
  const instance = parseWargameInstanceRecord(target)
  if (instance.id === '') {
    throw new Error('워게임 인스턴스 ID가 누락되었습니다.')
  }
  return instance
}

export function parseWargameList(payload: unknown): WargameListResult {
  if (!isRecord(payload)) {
    throw new Error('워게임 목록 응답이 올바르지 않습니다.')
  }
  const instancesRaw = Array.isArray(payload.instances) ? payload.instances : []
  const instances: WargameInstance[] = []
  for (const item of instancesRaw) {
    if (!isRecord(item)) continue
    const parsed = parseWargameInstanceRecord(item)
    if (parsed.id !== '') {
      instances.push(parsed)
    }
  }
  return {
    dockerAvailable: readBoolean(payload, 'dockerAvailable'),
    dockerError: readString(payload, 'dockerError'),
    bindIp: readString(payload, 'bindIp'),
    instances,
  }
}

export function parseWargameLogs(payload: unknown): WargameLogsResult {
  if (!isRecord(payload)) {
    throw new Error('워게임 로그 응답이 올바르지 않습니다.')
  }
  return {
    buildLog: readString(payload, 'buildLog'),
    containerLog: readString(payload, 'containerLog'),
    status: parseWargameStatus(payload.status),
  }
}

function readStringOrNumber(obj: Record<string, unknown>, key: string, fallback = ''): string {
  const val = obj[key]
  if (typeof val === 'string') return val
  if (typeof val === 'number' && Number.isFinite(val)) return String(val)
  return fallback
}

function extractListArray(payload: unknown, wrapperKey: string): readonly unknown[] {
  if (Array.isArray(payload)) return payload
  if (isRecord(payload)) {
    const wrapped = payload[wrapperKey]
    if (Array.isArray(wrapped)) return wrapped
  }
  return []
}

export function parseDockerOverview(payload: unknown): DockerOverview {
  if (!isRecord(payload)) {
    throw new Error('Docker 개요 응답이 올바르지 않습니다.')
  }
  const usageRaw = Array.isArray(payload.diskUsage) ? payload.diskUsage : []
  const diskUsage: DockerDiskUsageItem[] = []
  for (const item of usageRaw) {
    if (!isRecord(item)) continue
    diskUsage.push({
      type: readString(item, 'type'),
      totalCount: readStringOrNumber(item, 'totalCount', readStringOrNumber(item, 'count', '0')),
      active: readStringOrNumber(item, 'active', '0'),
      size: readString(item, 'size', '0B'),
      reclaimable: readString(item, 'reclaimable', '0B'),
    })
  }
  return {
    available: readBoolean(payload, 'available'),
    error: readString(payload, 'error'),
    serverVersion: readString(payload, 'serverVersion'),
    containersRunning: readNumber(payload, 'containersRunning'),
    containersStopped: readNumber(payload, 'containersStopped'),
    imagesCount: readNumber(payload, 'imagesCount'),
    volumesCount: readNumber(payload, 'volumesCount'),
    networksCount: readNumber(payload, 'networksCount'),
    diskUsage,
  }
}

export function parseDockerContainers(payload: unknown): readonly DockerContainer[] {
  const listRaw = extractListArray(payload, 'containers')
  const out: DockerContainer[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const id = readString(item, 'id')
    if (id === '') continue
    out.push({
      id,
      name: readString(item, 'name', id.slice(0, 12)),
      image: readString(item, 'image'),
      state: readString(item, 'state'),
      status: readString(item, 'status'),
      ports: readString(item, 'ports'),
      createdAt: readStringOrNumber(item, 'createdAt'),
      isWargame: readBoolean(item, 'isWargame'),
      cpuPercent: readStringOrNumber(item, 'cpuPercent'),
      memUsage: readString(item, 'memUsage'),
      memPercent: readStringOrNumber(item, 'memPercent'),
    })
  }
  return out
}

export function parseDockerContainerInspect(payload: unknown): DockerContainerInspect {
  if (!isRecord(payload)) {
    throw new Error('컨테이너 상세 정보 응답이 올바르지 않습니다.')
  }
  const mountsRaw = Array.isArray(payload.mounts) ? payload.mounts : []
  const mounts: DockerContainerMount[] = []
  for (const m of mountsRaw) {
    if (typeof m === 'string' && m.trim() !== '') {
      mounts.push({ type: 'bind', source: m, destination: '', rw: true })
    } else if (isRecord(m)) {
      mounts.push({
        type: readString(m, 'type', 'bind'),
        source: readString(m, 'source'),
        destination: readString(m, 'destination'),
        rw: readBoolean(m, 'rw', true),
      })
    }
  }
  return {
    id: readString(payload, 'id'),
    name: readString(payload, 'name'),
    image: readString(payload, 'image'),
    state: readString(payload, 'state'),
    restartPolicy: readString(payload, 'restartPolicy'),
    env: parseStringArray(payload.env),
    mounts,
    networks: parseStringArray(payload.networks),
    ports: parseStringArray(payload.ports),
  }
}

export function parseDockerImages(payload: unknown): readonly DockerImage[] {
  const listRaw = extractListArray(payload, 'images')
  const out: DockerImage[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const id = readString(item, 'id')
    if (id === '') continue
    out.push({
      id,
      repository: readString(item, 'repository', '<none>'),
      tag: readString(item, 'tag', '<none>'),
      size: readStringOrNumber(item, 'size'),
      createdAt: readStringOrNumber(item, 'createdAt'),
      inUse: readBoolean(item, 'inUse'),
    })
  }
  return out
}

export function parseDockerStacks(payload: unknown): readonly DockerStack[] {
  const listRaw = extractListArray(payload, 'stacks')
  const out: DockerStack[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const name = readString(item, 'name')
    if (name === '') continue
    out.push({
      name,
      status: readString(item, 'status', 'stopped'),
      servicesCount: readNumber(item, 'servicesCount'),
      runningCount: readNumber(item, 'runningCount'),
      updatedAt: readStringOrNumber(item, 'updatedAt'),
    })
  }
  return out
}

export function parseDockerStackDetail(payload: unknown): DockerStackDetail {
  if (!isRecord(payload)) {
    throw new Error('스택 상세 정보 응답이 올바르지 않습니다.')
  }
  return {
    name: readString(payload, 'name'),
    composeYaml: readString(payload, 'composeYaml'),
    status: readString(payload, 'status'),
  }
}

export function parseDockerVolumes(payload: unknown): readonly DockerVolume[] {
  const listRaw = extractListArray(payload, 'volumes')
  const out: DockerVolume[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const name = readString(item, 'name')
    if (name === '') continue
    out.push({
      name,
      driver: readString(item, 'driver', 'local'),
      mountpoint: readString(item, 'mountpoint'),
      createdAt: readStringOrNumber(item, 'createdAt'),
    })
  }
  return out
}

export function parseDockerNetworks(payload: unknown): readonly DockerNetwork[] {
  const listRaw = extractListArray(payload, 'networks')
  const out: DockerNetwork[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const id = readString(item, 'id')
    const name = readString(item, 'name')
    if (id === '' && name === '') continue
    out.push({
      id: id !== '' ? id : name,
      name: name !== '' ? name : id,
      driver: readString(item, 'driver'),
      scope: readString(item, 'scope', 'local'),
    })
  }
  return out
}

export function parseDockerTextOutput(payload: unknown): string {
  if (typeof payload === 'string') return payload
  if (isRecord(payload)) {
    const logs = payload.logs
    if (typeof logs === 'string') return logs
    const output = payload.output
    if (typeof output === 'string') return output
    const message = payload.message
    if (typeof message === 'string') return message
  }
  return ''
}

function readStringArray(obj: Record<string, unknown>, key: string): string[] {
  const raw = obj[key]
  if (!Array.isArray(raw)) return []
  return raw.filter((v): v is string => typeof v === 'string')
}

export function parseManagedUsers(payload: unknown): readonly ManagedUser[] {
  const listRaw = extractListArray(payload, 'users')
  const out: ManagedUser[] = []
  for (const item of listRaw) {
    if (!isRecord(item)) continue
    const perms: Record<string, MountPerm> = {}
    if (isRecord(item.permissions)) {
      for (const [k, v] of Object.entries(item.permissions)) {
        if (v === 'rw' || v === 'ro' || v === 'none') {
          perms[k] = v
        }
      }
    }
    out.push({
      id: readNumber(item, 'id'),
      username: readString(item, 'username'),
      role: readString(item, 'role', 'user') === 'admin' ? 'admin' : 'user',
      totpEnabled: readBoolean(item, 'totpEnabled'),
      createdAt: readNumber(item, 'createdAt'),
      permissions: perms,
    })
  }
  return out
}

export function parseNetworkStatus(payload: unknown): NetworkStatusResult {
  if (!isRecord(payload)) {
    return { hostname: '', interfaces: [], vpns: [] }
  }
  const ifaces: NetworkInterfaceInfo[] = []
  if (Array.isArray(payload.interfaces)) {
    for (const item of payload.interfaces) {
      if (!isRecord(item)) continue
      ifaces.push({
        name: readString(item, 'name'),
        mac: readString(item, 'mac'),
        mtu: readNumber(item, 'mtu'),
        up: readBoolean(item, 'up'),
        running: readBoolean(item, 'running'),
        loopback: readBoolean(item, 'loopback'),
        ipv4: readStringArray(item, 'ipv4'),
        ipv6: readStringArray(item, 'ipv6'),
        bytesSent: readNumber(item, 'bytesSent'),
        bytesRecv: readNumber(item, 'bytesRecv'),
        kind: readString(item, 'kind', 'other'),
      })
    }
  }
  const vpns: VPNStatus[] = []
  if (Array.isArray(payload.vpns)) {
    for (const item of payload.vpns) {
      if (!isRecord(item)) continue
      vpns.push({
        name: readString(item, 'name'),
        installed: readBoolean(item, 'installed'),
        connected: readBoolean(item, 'connected'),
        state: readString(item, 'state'),
        ips: readStringArray(item, 'ips'),
        hostname: readString(item, 'hostname'),
        peers: readNumber(item, 'peers'),
        detail: readString(item, 'detail'),
      })
    }
  }
  return {
    hostname: readString(payload, 'hostname'),
    interfaces: ifaces,
    vpns,
  }
}

export function parseFirewallStatus(payload: unknown): FirewallStatus {
  if (!isRecord(payload)) {
    return { available: false, active: false, defaultIncoming: '', defaultOutgoing: '', rules: [], reason: '' }
  }
  const rules: FirewallRule[] = []
  if (Array.isArray(payload.rules)) {
    for (const item of payload.rules) {
      if (!isRecord(item)) continue
      rules.push({
        number: readNumber(item, 'number'),
        to: readString(item, 'to'),
        action: readString(item, 'action'),
        from: readString(item, 'from'),
        comment: readString(item, 'comment'),
      })
    }
  }
  return {
    available: readBoolean(payload, 'available'),
    active: readBoolean(payload, 'active'),
    defaultIncoming: readString(payload, 'defaultIncoming'),
    defaultOutgoing: readString(payload, 'defaultOutgoing'),
    rules,
    reason: readString(payload, 'reason'),
  }
}

export function parseSystemdList(payload: unknown): SystemdListResult {
  if (!isRecord(payload)) {
    return { available: false, units: [], reason: '' }
  }
  const units: SystemdUnit[] = []
  if (Array.isArray(payload.units)) {
    for (const item of payload.units) {
      if (!isRecord(item)) continue
      units.push({
        unit: readString(item, 'unit'),
        load: readString(item, 'load'),
        active: readString(item, 'active'),
        sub: readString(item, 'sub'),
        description: readString(item, 'description'),
        important: readBoolean(item, 'important'),
        protected: readBoolean(item, 'protected'),
      })
    }
  }
  return {
    available: readBoolean(payload, 'available'),
    units,
    reason: readString(payload, 'reason'),
  }
}

export function parseServiceLogs(payload: unknown): ServiceLogsResult {
  if (!isRecord(payload)) {
    return { unit: '', lines: [] }
  }
  return {
    unit: readString(payload, 'unit'),
    lines: readStringArray(payload, 'lines'),
  }
}

export function parseConvertJob(item: unknown): ConvertJob | null {
  if (!isRecord(item)) return null
  const id = readString(item, 'id')
  if (id === '') return null
  const rawStatus = readString(item, 'status', 'queued')
  const status: ConvertJobStatus =
    rawStatus === 'running' ||
    rawStatus === 'done' ||
    rawStatus === 'error' ||
    rawStatus === 'cancelled'
      ? rawStatus
      : 'queued'
  const rawAccel = readString(item, 'hwAccel', 'software')
  const hwAccel: HlsHwAccel =
    rawAccel === 'vaapi' || rawAccel === 'copy' ? rawAccel : 'software'
  return {
    id,
    rootId: readString(item, 'rootId'),
    srcRelPath: readString(item, 'srcRelPath'),
    dstRelPath: readString(item, 'dstRelPath'),
    fileName: readString(item, 'fileName'),
    dstFileName: readString(item, 'dstFileName'),
    status,
    progress: readNumber(item, 'progress'),
    hwAccel,
    durationSec: readNumber(item, 'durationSec'),
    outTimeSec: readNumber(item, 'outTimeSec'),
    replaceOriginal: readBoolean(item, 'replaceOriginal'),
    error: readString(item, 'error'),
    createdAt: readNumber(item, 'createdAt'),
    updatedAt: readNumber(item, 'updatedAt'),
  }
}

export function parseConvertJobsList(payload: unknown): readonly ConvertJob[] {
  const listRaw = extractListArray(payload, 'jobs')
  const out: ConvertJob[] = []
  for (const item of listRaw) {
    const parsed = parseConvertJob(item)
    if (parsed) out.push(parsed)
  }
  return out
}
