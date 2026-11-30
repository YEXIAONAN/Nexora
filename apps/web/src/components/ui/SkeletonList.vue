<script setup lang="ts">
import SkeletonBlock from './SkeletonBlock.vue'

withDefaults(
  defineProps<{
    rows?: number
    avatar?: boolean
    action?: boolean
  }>(),
  { rows: 4, avatar: true, action: true },
)
</script>

<template>
  <div class="divide-y divide-line" aria-hidden="true">
    <div v-for="row in rows" :key="row" class="flex items-center gap-3.5 px-5 py-3.5">
      <SkeletonBlock v-if="avatar" width="34px" height="34px" circle />
      <div class="flex min-w-0 flex-1 flex-col gap-2">
        <SkeletonBlock :width="`${44 - ((row * 5) % 14)}%`" height="11px" />
        <SkeletonBlock :width="`${26 + ((row * 9) % 14)}%`" height="9px" />
      </div>
      <SkeletonBlock width="52px" height="22px" radius="6px" />
      <SkeletonBlock v-if="action" width="56px" height="26px" radius="6px" />
    </div>
  </div>
</template>
