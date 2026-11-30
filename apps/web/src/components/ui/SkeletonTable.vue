<script setup lang="ts">
import SkeletonBlock from './SkeletonBlock.vue'

withDefaults(
  defineProps<{
    rows?: number
    columns?: number
    avatar?: boolean
  }>(),
  { rows: 5, columns: 3, avatar: true },
)
</script>

<template>
  <div class="card overflow-hidden" aria-hidden="true">
    <div class="flex items-center gap-4 border-b border-line bg-surface-muted px-4 py-3">
      <SkeletonBlock v-if="avatar" width="16px" height="16px" circle />
      <SkeletonBlock width="22%" height="9px" />
      <SkeletonBlock v-for="i in columns" :key="i" width="12%" height="9px" />
    </div>
    <div
      v-for="row in rows"
      :key="row"
      class="flex items-center gap-4 border-b border-line px-4 py-3.5 last:border-0"
    >
      <SkeletonBlock v-if="avatar" width="32px" height="32px" circle />
      <div class="flex min-w-0 flex-1 flex-col gap-2">
        <SkeletonBlock :width="`${52 - ((row * 7) % 18)}%`" height="11px" />
        <SkeletonBlock :width="`${30 + ((row * 11) % 16)}%`" height="9px" />
      </div>
      <SkeletonBlock v-for="i in columns" :key="i" width="48px" height="20px" radius="6px" />
      <SkeletonBlock width="18px" height="18px" radius="6px" />
    </div>
  </div>
</template>
