<script setup lang="ts">
import SkeletonBlock from './SkeletonBlock.vue'

withDefaults(
  defineProps<{
    tabs?: number
  }>(),
  { tabs: 0 },
)
</script>

<template>
  <div class="page-stack" aria-hidden="true">
    <div class="card px-5 py-4">
      <div class="flex flex-wrap items-end justify-between gap-4">
        <div class="space-y-2">
          <SkeletonBlock width="88px" height="9px" />
          <SkeletonBlock width="120px" height="28px" radius="6px" />
        </div>
        <div class="flex gap-8">
          <div v-for="i in 4" :key="i" class="space-y-2">
            <SkeletonBlock width="56px" height="9px" />
            <SkeletonBlock width="40px" height="12px" />
          </div>
        </div>
      </div>
      <SkeletonBlock height="8px" radius="999px" class="mt-4" />
      <SkeletonBlock width="280px" height="9px" class="mt-3" />
    </div>

    <div v-if="tabs" class="tabs w-fit">
      <SkeletonBlock
        v-for="i in tabs"
        :key="i"
        :width="`${64 + (i % 3) * 12}px`"
        height="22px"
        radius="6px"
        class="mx-1 my-0.5"
      />
    </div>

    <div
      class="grid grid-cols-1 items-start gap-4 xl:grid-cols-[minmax(360px,0.9fr)_minmax(0,1.35fr)]"
    >
      <div class="card overflow-hidden">
        <div class="flex items-center justify-between border-b border-line px-5 py-4">
          <SkeletonBlock width="88px" height="12px" />
          <SkeletonBlock width="28px" height="20px" radius="6px" />
        </div>
        <div class="divide-y divide-line">
          <div v-for="i in 6" :key="i" class="flex items-center gap-3 px-5 py-3">
            <SkeletonBlock width="6px" height="6px" circle />
            <div class="flex-1 space-y-2">
              <SkeletonBlock :width="`${64 - ((i * 7) % 24)}%`" height="11px" />
              <SkeletonBlock :width="`${34 + ((i * 9) % 16)}%`" height="9px" />
            </div>
            <SkeletonBlock width="44px" height="9px" />
          </div>
        </div>
      </div>
      <div class="card overflow-hidden">
        <div class="space-y-3 border-b border-line px-5 py-4">
          <SkeletonBlock width="55%" height="14px" />
          <div class="flex gap-2">
            <SkeletonBlock width="64px" height="22px" radius="6px" />
            <SkeletonBlock width="64px" height="22px" radius="6px" />
          </div>
        </div>
        <div class="grid grid-cols-3 gap-4 border-b border-line px-5 py-4">
          <div v-for="i in 3" :key="i" class="space-y-2">
            <SkeletonBlock width="64px" height="9px" />
            <SkeletonBlock width="48px" height="18px" radius="6px" />
            <SkeletonBlock width="84px" height="8px" />
          </div>
        </div>
        <div class="space-y-3 px-5 py-4">
          <SkeletonBlock height="36px" radius="8px" />
          <SkeletonBlock height="64px" radius="8px" />
          <SkeletonBlock width="70%" height="9px" />
          <SkeletonBlock width="45%" height="9px" />
        </div>
      </div>
    </div>
  </div>
</template>
