<script setup lang="ts">
export type DsmWallpaperTheme = 'ocean' | 'mist' | 'slate'

withDefaults(
  defineProps<{
    readonly theme?: DsmWallpaperTheme
    readonly customUrl?: string | null
  }>(),
  {
    theme: 'ocean',
    customUrl: null,
  },
)
</script>

<template>
  <div class="pointer-events-none absolute inset-0 overflow-hidden select-none">
    <template v-if="customUrl">
      <img :src="customUrl" alt="" class="h-full w-full object-cover" />
      <div class="absolute inset-0 bg-black/15" />
    </template>

    <!-- Theme 1: Iconic Synology DSM 7 Antelope Canyon -->
    <template v-else-if="theme === 'ocean'">
      <img
        src="/wallpapers/dsm7-canyon.jpg"
        alt=""
        class="h-full w-full object-cover"
      />
      <div class="absolute inset-0 bg-gradient-to-r from-[#061325]/28 via-transparent to-transparent" />
    </template>

    <!-- Theme 2: Synology DSM 7 Nordic Teal Mist -->
    <svg
      v-else-if="theme === 'mist'"
      viewBox="0 0 1600 900"
      preserveAspectRatio="xMidYMid slice"
      class="h-full w-full"
    >
      <defs>
        <linearGradient id="syn-mist-base" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#13384d" />
          <stop offset="50%" stop-color="#225f75" />
          <stop offset="100%" stop-color="#438e96" />
        </linearGradient>
        <radialGradient id="syn-mist-orb" cx="72%" cy="22%" r="52%">
          <stop offset="0%" stop-color="#c9f3ef" stop-opacity="0.45" />
          <stop offset="55%" stop-color="#5db4b8" stop-opacity="0.16" />
          <stop offset="100%" stop-color="#13384d" stop-opacity="0" />
        </radialGradient>
        <filter id="syn-mist-blur" x="-20%" y="-20%" width="140%" height="140%">
          <feGaussianBlur stdDeviation="44" />
        </filter>
      </defs>
      <rect width="1600" height="900" fill="url(#syn-mist-base)" />
      <rect width="1600" height="900" fill="url(#syn-mist-orb)" />
      <g filter="url(#syn-mist-blur)">
        <path d="M-100,280 C480,100 960,480 1700,200 L1700,560 C1100,690 580,360 -100,520 Z" fill="rgba(255,255,255,0.16)" />
        <path d="M-100,600 C560,440 1060,740 1700,480 L1700,980 L-100,980 Z" fill="rgba(10,30,44,0.42)" />
      </g>
    </svg>

    <!-- Theme 3: Synology DSM 7 Deep Graphite -->
    <svg
      v-else
      viewBox="0 0 1600 900"
      preserveAspectRatio="xMidYMid slice"
      class="h-full w-full"
    >
      <defs>
        <linearGradient id="syn-slate-base" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#0f1724" />
          <stop offset="52%" stop-color="#1a2a3f" />
          <stop offset="100%" stop-color="#243f5b" />
        </linearGradient>
        <radialGradient id="syn-slate-orb" cx="70%" cy="24%" r="50%">
          <stop offset="0%" stop-color="#38bdf8" stop-opacity="0.24" />
          <stop offset="60%" stop-color="#1e3a5f" stop-opacity="0.1" />
          <stop offset="100%" stop-color="#0f1724" stop-opacity="0" />
        </radialGradient>
        <filter id="syn-slate-blur" x="-20%" y="-20%" width="140%" height="140%">
          <feGaussianBlur stdDeviation="46" />
        </filter>
      </defs>
      <rect width="1600" height="900" fill="url(#syn-slate-base)" />
      <rect width="1600" height="900" fill="url(#syn-slate-orb)" />
      <g filter="url(#syn-slate-blur)">
        <path d="M-100,340 C460,180 980,520 1700,260 L1700,600 C1100,720 600,400 -100,560 Z" fill="rgba(56,189,248,0.12)" />
        <path d="M-100,620 C520,480 1080,740 1700,540 L1700,980 L-100,980 Z" fill="rgba(6,12,20,0.52)" />
      </g>
    </svg>
  </div>
</template>
