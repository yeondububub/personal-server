export interface FileRequestItem {
  readonly token: string
  readonly rootId: string
  readonly relPath: string
  readonly title: string
  readonly hasPassword: boolean
  readonly maxBytes: number
  readonly expiresAt: number
  readonly uploadCount: number
  readonly createdAt: number
}

export type PublicRequestState =
  | {
      readonly kind: 'locked'
      readonly token: string
      readonly title: string
      readonly expiresAt: number
    }
  | {
      readonly kind: 'unlocked'
      readonly token: string
      readonly title: string
      readonly maxBytes: number
      readonly expiresAt: number
      readonly uploadCount: number
    }

export type ScheduledTaskKind = 'recycle_cleanup' | 'backup' | 'shell'

export interface ScheduledTaskItem {
  readonly id: number
  readonly name: string
  readonly kind: ScheduledTaskKind
  readonly schedule: string
  readonly configJson: string
  readonly enabled: boolean
  readonly lastRunAt: number
  readonly lastStatus: string
  readonly lastOutput: string
  readonly createdAt: number
}

export type BackupMode = 'archive' | 'mirror'

export interface BackupJobItem {
  readonly id: number
  readonly name: string
  readonly srcRootId: string
  readonly srcRelPath: string
  readonly dstRootId: string
  readonly dstRelPath: string
  readonly mode: BackupMode
  readonly keepCount: number
  readonly lastRunAt: number
  readonly lastStatus: string
  readonly lastError: string
  readonly createdAt: number
}

export interface BackupSnapshotItem {
  readonly name: string
  readonly size: number
  readonly createdAt: number
}

export type QuickNoteKind = 'note' | 'clip' | 'link'

export interface QuickNoteItem {
  readonly id: number
  readonly title: string
  readonly content: string
  readonly kind: QuickNoteKind
  readonly pinned: boolean
  readonly createdAt: number
  readonly updatedAt: number
}

export interface ServiceBookmarkItem {
  readonly id: number
  readonly name: string
  readonly url: string
  readonly description: string
  readonly category: string
  readonly iconColor: string
  readonly sortOrder: number
  readonly createdAt: number
}

export type WebhookMinLevel = 'info' | 'warning' | 'critical'

export interface NotificationWebhookConfig {
  readonly enabled: boolean
  readonly minLevel: WebhookMinLevel
  readonly discordEnabled: boolean
  readonly discordWebhookUrl: string
  readonly telegramEnabled: boolean
  readonly telegramBotToken: string
  readonly telegramChatId: string
}

