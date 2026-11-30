<script setup lang="ts">
import SkeletonBlock from './SkeletonBlock.vue'

withDefaults(defineProps<{ cards?: number; stats?: boolean }>(), { cards: 3, stats: true })
</script>

<template>
  <div class="space-y-5" aria-hidden="true">
    <div v-for="card in cards" :key="card" class="card overflow-hidden">
      <div class="flex flex-wrap items-start justify-between gap-3 border-b border-line px-5 py-4">
        <div class="space-y-2">
          <SkeletonBlock width="160px" height="13px" />
          <SkeletonBlock width="260px" height="9px" />
        </div>
        <SkeletonBlock width="76px" height="22px" radius="6px" />
      </div>
      <div v-if="stats" class="grid gap-5 px-5 py-4 sm:grid-cols-2">
        <div class="space-y-2">
          <SkeletonBlock width="96px" height="9px" />
          <SkeletonBlock width="120px" height="24px" radius="6px" />
        </div>
        <div class="space-y-2">
          <SkeletonBlock width="96px" height="9px" />
          <SkeletonBlock width="72%" height="10px" />
          <SkeletonBlock width="52%" height="10px" />
        </div>
      </div>
      <div v-else class="space-y-2.5 px-5 py-4">
        <SkeletonBlock width="84%" height="10px" />
        <SkeletonBlock width="68%" height="10px" />
        <SkeletonBlock width="48%" height="10px" />
      </div>
      <div class="flex items-center justify-between border-t border-line px-5 py-3">
        <SkeletonBlock width="220px" height="9px" />
        <SkeletonBlock width="96px" height="28px" radius="6px" />
      </div>
    </div>
  </div>
</template>
