<script setup lang="ts">
import type { AppId } from '../../stores/desktop'

withDefaults(
  defineProps<{
    readonly appId: AppId
    readonly size?: 'xs' | 'sm' | 'md' | 'lg'
  }>(),
  {
    size: 'md',
  },
)

function sizeClass(size: 'xs' | 'sm' | 'md' | 'lg'): string {
  switch (size) {
    case 'xs':
      return 'h-4 w-4'
    case 'sm':
      return 'h-5 w-5'
    case 'md':
      return 'h-10 w-10'
    case 'lg':
      return 'h-14 w-14'
    default: {
      const _exhaustive: never = size
      return _exhaustive
    }
  }
}
</script>

<template>
  <div class="inline-flex shrink-0 select-none items-center justify-center" :class="sizeClass(size)">
    <!-- File Station: SF Symbols `folder.fill` on macOS Blue squircle -->
    <svg v-if="appId === 'file-station'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-file-station" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#38B6FF" />
          <stop offset="100%" stop-color="#007AFF" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-file-station)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <!-- Back folder tab (hierarchical secondary) -->
      <path
        d="M15 21.5a4.5 4.5 0 0 1 4.5-4.5h8.2c1.4 0 2.7.65 3.55 1.75l1.6 2.05c.55.7 1.4 1.1 2.3 1.1H44.5A4.5 4.5 0 0 1 49 26.4V31H15v-9.5z"
        fill="rgba(255,255,255,0.58)"
      />
      <!-- Front folder sheet (hierarchical primary) -->
      <rect x="15" y="25" width="34" height="22" rx="4.5" fill="#FFFFFF" />
    </svg>

    <!-- Mount Manager: SF Symbols `externaldrive.connected.to.line.below.fill` -->
    <svg v-else-if="appId === 'mounts'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-mounts" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#64748B" />
          <stop offset="100%" stop-color="#334155" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-mounts)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.24)" stroke-width="1" />
      <!-- Drive body -->
      <path
        d="M19.5 16h25a4 4 0 0 1 3.9 3.1l2.1 9.4H13.5l2.1-9.4A4 4 0 0 1 19.5 16z"
        fill="rgba(255,255,255,0.52)"
      />
      <rect x="13.5" y="27.5" width="37" height="11.5" rx="3.5" fill="#FFFFFF" />
      <circle cx="43.5" cy="33.25" r="2" fill="#334155" />
      <!-- Connection stem & line below -->
      <path d="M32 39v8" stroke="rgba(255,255,255,0.75)" stroke-width="2.6" stroke-linecap="round" />
      <path d="M19 47h26" stroke="#FFFFFF" stroke-width="2.6" stroke-linecap="round" />
      <circle cx="32" cy="47" r="3" fill="#FFFFFF" />
    </svg>

    <!-- Docker Manager: SF Symbols `shippingbox.fill` / `square.stack.3d.up.fill` -->
    <svg v-else-if="appId === 'docker'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-docker" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#32ADE6" />
          <stop offset="100%" stop-color="#0070E0" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-docker)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <!-- Bottom 3D stack layer -->
      <path
        d="M15.5 39.2L32 48l16.5-8.8a1.4 1.4 0 0 0 0-2.46L32 28l-16.5 8.74a1.4 1.4 0 0 0 0 2.46z"
        fill="rgba(255,255,255,0.42)"
      />
      <!-- Middle 3D stack layer -->
      <path
        d="M15.5 32.7L32 41.5l16.5-8.8a1.4 1.4 0 0 0 0-2.46L32 21.5l-16.5 8.74a1.4 1.4 0 0 0 0 2.46z"
        fill="rgba(255,255,255,0.72)"
      />
      <!-- Top 3D stack layer -->
      <path
        d="M15.5 26.2L32 35l16.5-8.8a1.4 1.4 0 0 0 0-2.46L32 15l-16.5 8.74a1.4 1.4 0 0 0 0 2.46z"
        fill="#FFFFFF"
      />
    </svg>

    <!-- Wargame Runner: SF Symbols `shield.lefthalf.filled` / `flag.fill` -->
    <svg v-else-if="appId === 'wargame'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-wargame" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#7B79FF" />
          <stop offset="100%" stop-color="#5856D6" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-wargame)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.26)" stroke-width="1" />
      <!-- SF Flagpole -->
      <path d="M21 16v32" stroke="#FFFFFF" stroke-width="3.2" stroke-linecap="round" />
      <!-- SF Waving Flag (hierarchical) -->
      <path
        d="M22.5 18.5c4.5-2.4 9.5-2.4 14 0 3.8 2 7.5 1.9 10.5.3v16.4c-3 1.6-6.7 1.7-10.5-.3-4.5-2.4-9.5-2.4-14 0V18.5z"
        fill="rgba(255,255,255,0.45)"
      />
      <path
        d="M22.5 18.5c4.5-2.4 9.5-2.4 14 0v16.4c-4.5-2.4-9.5-2.4-14 0V18.5z"
        fill="#FFFFFF"
      />
    </svg>

    <!-- Resource Monitor: SF Symbols `gauge.with.dots.needle.67percent` -->
    <svg v-else-if="appId === 'monitor'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-monitor" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#34D399" />
          <stop offset="100%" stop-color="#059669" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-monitor)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <!-- Outer gauge arc -->
      <path
        d="M17.5 43.5a18 18 0 1 1 29 0"
        fill="none"
        stroke="rgba(255,255,255,0.42)"
        stroke-width="3.6"
        stroke-linecap="round"
      />
      <!-- Active gauge arc -->
      <path
        d="M17.5 43.5A18 18 0 0 1 44.8 22.8"
        fill="none"
        stroke="#FFFFFF"
        stroke-width="3.6"
        stroke-linecap="round"
      />
      <!-- Needle & hub -->
      <path d="M32 36l9.5-10" stroke="#FFFFFF" stroke-width="3.2" stroke-linecap="round" />
      <circle cx="32" cy="36" r="4" fill="#FFFFFF" />
    </svg>

    <!-- Storage Manager: SF Symbols `internaldrive.fill` -->
    <svg v-else-if="appId === 'storage-manager'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-storage" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#2DD4BF" />
          <stop offset="100%" stop-color="#0F766E" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-storage)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <!-- Drive top chassis -->
      <rect x="14" y="18" width="36" height="28" rx="6" fill="rgba(255,255,255,0.45)" />
      <!-- Lower faceplate (hierarchical primary) -->
      <rect x="14" y="33" width="36" height="13" rx="5" fill="#FFFFFF" />
      <rect x="20" y="38.2" width="14" height="2.6" rx="1.3" fill="#0F766E" opacity="0.55" />
      <circle cx="43.5" cy="39.5" r="2.2" fill="#0F766E" />
    </svg>

    <!-- Log Center: SF Symbols `list.bullet.rectangle.portrait.fill` -->
    <svg v-else-if="appId === 'log-center'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-log-center" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#A78BFA" />
          <stop offset="100%" stop-color="#6D28D9" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-log-center)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <!-- Portrait sheet -->
      <rect x="17" y="13" width="30" height="38" rx="5.5" fill="#FFFFFF" />
      <!-- Bullet list items -->
      <circle cx="24" cy="23.5" r="2" fill="#6D28D9" />
      <rect x="29" y="22.1" width="12.5" height="2.8" rx="1.4" fill="#6D28D9" opacity="0.85" />
      <circle cx="24" cy="32" r="2" fill="#6D28D9" opacity="0.7" />
      <rect x="29" y="30.6" width="12.5" height="2.8" rx="1.4" fill="#6D28D9" opacity="0.58" />
      <circle cx="24" cy="40.5" r="2" fill="#6D28D9" opacity="0.45" />
      <rect x="29" y="39.1" width="9.5" height="2.8" rx="1.4" fill="#6D28D9" opacity="0.4" />
    </svg>

    <!-- Web Terminal: SF Symbols `apple.terminal.fill` -->
    <svg v-else-if="appId === 'terminal'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.25)]">
      <defs>
        <linearGradient id="sf-terminal" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#3F4754" />
          <stop offset="100%" stop-color="#171B22" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-terminal)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.22)" stroke-width="1" />
      <!-- Terminal rounded inner frame -->
      <rect x="13" y="16" width="38" height="32" rx="6" fill="rgba(255,255,255,0.1)" stroke="rgba(255,255,255,0.24)" stroke-width="1.5" />
      <!-- SF >_ prompt -->
      <path d="M21 26l7.5 6-7.5 6" fill="none" stroke="#FFFFFF" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round" />
      <path d="M32.5 38h10" stroke="rgba(255,255,255,0.75)" stroke-width="3.4" stroke-linecap="round" />
    </svg>

    <!-- Media Player: SF Symbols `play.circle.fill` -->
    <svg v-else-if="appId === 'video-player'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-video" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#FF5E7E" />
          <stop offset="100%" stop-color="#E11D48" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-video)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <circle cx="32" cy="32" r="18" fill="rgba(255,255,255,0.26)" />
      <path
        d="M27.2 22.8c0-1.35 1.48-2.18 2.64-1.48l14.6 8.84a1.72 1.72 0 0 1 0 2.94l-14.6 8.84c-1.16.7-2.64-.13-2.64-1.48V22.8z"
        fill="#FFFFFF"
      />
    </svg>

    <!-- Audio Player: SF Symbols `music.note` -->
    <svg v-else-if="appId === 'audio-player'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-audio" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#FF4F7B" />
          <stop offset="100%" stop-color="#FA233B" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-audio)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <path
        d="M26 42.5V22.4c0-1.2.84-2.24 2.02-2.49l15.5-3.28A2.2 2.2 0 0 1 46.2 18.8v19.8"
        fill="none"
        stroke="#FFFFFF"
        stroke-width="3.6"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <ellipse cx="21.5" cy="43.5" rx="5.2" ry="4.2" transform="rotate(-14 21.5 43.5)" fill="#FFFFFF" />
      <ellipse cx="41.5" cy="39.5" rx="5.2" ry="4.2" transform="rotate(-14 41.5 39.5)" fill="#FFFFFF" />
    </svg>

    <!-- Image Viewer: SF Symbols `photo.fill` -->
    <svg v-else-if="appId === 'image-viewer'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-image" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#5AC8FA" />
          <stop offset="100%" stop-color="#007AFF" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-image)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <rect x="13" y="16" width="38" height="32" rx="6" fill="rgba(255,255,255,0.34)" />
      <circle cx="23.5" cy="25" r="3.6" fill="#FFFFFF" />
      <path
        d="M15.5 44.5l10.2-12.2a2.2 2.2 0 0 1 3.38 0l5.4 6.5 4.2-4.8a2.2 2.2 0 0 1 3.36.06L48.5 44.5a2 2 0 0 1-1.56 3.25H17.06a2 2 0 0 1-1.56-3.25z"
        fill="#FFFFFF"
      />
    </svg>

    <!-- PDF Viewer: SF Symbols `doc.richtext.fill` -->
    <svg v-else-if="appId === 'pdf-viewer'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-pdf" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#FF5A4E" />
          <stop offset="100%" stop-color="#D70015" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-pdf)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <path
        d="M19.5 13h16.2a3 3 0 0 1 2.12.88l8.3 8.3a3 3 0 0 1 .88 2.12V46a5 5 0 0 1-5 5h-22.5a5 5 0 0 1-5-5V18a5 5 0 0 1 5-5z"
        fill="#FFFFFF"
      />
      <path d="M36.5 13.5V22a2.5 2.5 0 0 0 2.5 2.5h8.5" fill="none" stroke="#D70015" stroke-width="1.8" opacity="0.28" />
      <rect x="21" y="31" width="22" height="11" rx="3" fill="#D70015" />
      <text x="32" y="39.2" text-anchor="middle" font-size="8.5" font-weight="700" fill="#FFFFFF" font-family="-apple-system, BlinkMacSystemFont, sans-serif">PDF</text>
    </svg>

    <!-- Quick Drop: SF Symbols `doc.on.clipboard.fill` -->
    <svg v-else-if="appId === 'quick-drop'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-quickdrop" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#FFD426" />
          <stop offset="100%" stop-color="#F59E0B" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-quickdrop)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <rect x="17" y="16" width="30" height="35" rx="5.5" fill="#FFFFFF" />
      <rect x="24" y="12.5" width="16" height="6.5" rx="3.2" fill="#FFF7D6" stroke="#F59E0B" stroke-width="1.6" />
      <line x1="23" y1="27" x2="41" y2="27" stroke="#F59E0B" stroke-width="2.6" stroke-linecap="round" />
      <line x1="23" y1="34" x2="41" y2="34" stroke="#F59E0B" stroke-width="2.6" stroke-linecap="round" opacity="0.72" />
      <line x1="23" y1="41" x2="34" y2="41" stroke="#F59E0B" stroke-width="2.6" stroke-linecap="round" opacity="0.52" />
    </svg>

    <!-- Service Hub: SF Symbols `safari.fill` / `square.grid.2x2.fill` -->
    <svg v-else-if="appId === 'service-hub'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-servicehub" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#818CF8" />
          <stop offset="100%" stop-color="#4F46E5" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-servicehub)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <rect x="15" y="15" width="15" height="15" rx="4" fill="#FFFFFF" />
      <rect x="34" y="15" width="15" height="15" rx="4" fill="rgba(255,255,255,0.72)" />
      <rect x="15" y="34" width="15" height="15" rx="4" fill="rgba(255,255,255,0.72)" />
      <rect x="34" y="34" width="15" height="15" rx="4" fill="#FFFFFF" />
    </svg>

    <!-- Share Manager: SF Symbols `link` -->
    <svg v-else-if="appId === 'shares'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-shares" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#30D5C8" />
          <stop offset="100%" stop-color="#0284C7" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-shares)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <path
        d="M27.2 36.8l9.6-9.6"
        stroke="rgba(255,255,255,0.72)"
        stroke-width="3.8"
        stroke-linecap="round"
      />
      <path
        d="M24 29.8l-5.2 5.2a7.4 7.4 0 1 0 10.46 10.46l5.2-5.2M40 34.2l5.2-5.2a7.4 7.4 0 0 0-10.46-10.46l-5.2 5.2"
        fill="none"
        stroke="#FFFFFF"
        stroke-width="3.8"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>

    <!-- Settings / Control Panel: SF Symbols `gearshape.fill` -->
    <svg v-else-if="appId === 'settings'" viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-settings" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#8E99A8" />
          <stop offset="100%" stop-color="#4B5563" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-settings)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <!-- Crisp 8-tooth SF gearshape.fill -->
      <path
        d="M29.2 14.5a2.8 2.8 0 0 1 5.6 0l.6 3.1a14.6 14.6 0 0 1 3.7 1.5l2.7-1.8a2.8 2.8 0 0 1 3.96 3.96l-1.8 2.7a14.6 14.6 0 0 1 1.5 3.7l3.1.6a2.8 2.8 0 0 1 0 5.6l-3.1.6a14.6 14.6 0 0 1-1.5 3.7l1.8 2.7a2.8 2.8 0 0 1-3.96 3.96l-2.7-1.8a14.6 14.6 0 0 1-3.7 1.5l-.6 3.1a2.8 2.8 0 0 1-5.6 0l-.6-3.1a14.6 14.6 0 0 1-3.7-1.5l-2.7 1.8a2.8 2.8 0 0 1-3.96-3.96l1.8-2.7a14.6 14.6 0 0 1-1.5-3.7l-3.1-.6a2.8 2.8 0 0 1 0-5.6l3.1-.6a14.6 14.6 0 0 1 1.5-3.7l-1.8-2.7a2.8 2.8 0 0 1 3.96-3.96l2.7 1.8a14.6 14.6 0 0 1 3.7-1.5l.6-3.1z"
        fill="#FFFFFF"
      />
      <circle cx="32" cy="32" r="6.8" fill="#5A6574" />
    </svg>

    <!-- Code / Text Editor: SF Symbols `chevron.left.forwardslash.chevron.right` -->
    <svg v-else viewBox="0 0 64 64" class="h-full w-full drop-shadow-[0_2px_4px_rgba(0,0,0,0.22)]">
      <defs>
        <linearGradient id="sf-code" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#4DA3FF" />
          <stop offset="100%" stop-color="#005EDB" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="14.5" fill="url(#sf-code)" />
      <rect x="3.5" y="3.5" width="57" height="57" rx="14" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="1" />
      <path d="M23.5 23.5L15 32l8.5 8.5" fill="none" stroke="#FFFFFF" stroke-width="3.6" stroke-linecap="round" stroke-linejoin="round" />
      <path d="M40.5 23.5L49 32l-8.5 8.5" fill="none" stroke="#FFFFFF" stroke-width="3.6" stroke-linecap="round" stroke-linejoin="round" />
      <path d="M35.2 20.5l-6.4 23" fill="none" stroke="rgba(255,255,255,0.68)" stroke-width="3.2" stroke-linecap="round" />
    </svg>
  </div>
</template>
