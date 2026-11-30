<script setup lang="ts">
import SkeletonBlock from '@/components/ui/SkeletonBlock.vue'

withDefaults(defineProps<{ bare?: boolean }>(), { bare: false })
</script>

<template>
  <div v-if="bare" class="flex min-h-screen items-center justify-center bg-canvas px-4">
    <div class="flex flex-col items-center">
      <span
        class="flex h-10 w-10 items-center justify-center rounded-[11px] bg-accent text-sm font-bold text-accent-contrast"
        aria-hidden="true"
      >
        N
      </span>
      <p class="mt-3 text-caption font-medium text-ink">Nexora</p>
      <SkeletonBlock width="88px" height="6px" radius="999px" class="mt-3" />
      <span class="sr-only" role="status">正在加载</span>
    </div>
  </div>

  <div v-else class="min-h-screen bg-canvas" aria-busy="true">
    <aside
      class="fixed inset-y-0 left-0 hidden w-[var(--sidebar-width)] flex-col border-r border-line bg-surface lg:flex"
      aria-hidden="true"
    >
      <div class="flex h-[var(--topbar-height)] items-center gap-2.5 px-4">
        <span
          class="flex h-8 w-8 items-center justify-center rounded-[9px] bg-accent text-[13px] font-bold text-accent-contrast"
          >N</span
        >
        <div class="space-y-1.5">
          <SkeletonBlock width="52px" height="10px" />
          <SkeletonBlock width="40px" height="7px" />
        </div>
      </div>
      <div class="px-3 pt-2">
        <SkeletonBlock height="52px" radius="8px" />
      </div>
      <div class="mt-6 space-y-2 px-3">
        <SkeletonBlock width="56px" height="8px" class="mb-3 ml-2" />
        <SkeletonBlock v-for="i in 2" :key="`w${i}`" height="32px" radius="8px" />
        <SkeletonBlock width="56px" height="8px" class="mt-6 mb-3 ml-2" />
        <SkeletonBlock v-for="i in 5" :key="`c${i}`" height="32px" radius="8px" />
      </div>
      <div class="mt-auto border-t border-line px-3 py-3">
        <SkeletonBlock height="40px" radius="8px" />
      </div>
    </aside>

    <div class="flex min-h-screen flex-col lg:pl-[var(--sidebar-width)]">
      <header
        class="flex h-[var(--topbar-height)] items-center gap-3 border-b border-line bg-canvas/85 px-4"
        aria-hidden="true"
      >
        <SkeletonBlock width="180px" height="10px" />
        <SkeletonBlock width="120px" height="28px" radius="8px" class="ml-auto" />
        <SkeletonBlock width="120px" height="28px" radius="8px" />
      </header>
      <main class="app-main flex-1">
        <div class="page-stack" aria-hidden="true">
          <div class="space-y-2.5">
            <SkeletonBlock width="64px" height="8px" />
            <SkeletonBlock width="240px" height="22px" radius="6px" />
            <SkeletonBlock width="320px" height="10px" />
          </div>
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <div v-for="i in 4" :key="i" class="card px-5 py-4">
              <div class="flex items-start justify-between gap-3">
                <SkeletonBlock width="60%" height="9px" />
                <SkeletonBlock width="34px" height="34px" radius="10px" />
              </div>
              <SkeletonBlock width="44px" height="24px" radius="6px" class="mt-4" />
              <SkeletonBlock width="70%" height="8px" class="mt-3" />
            </div>
          </div>
          <div class="grid grid-cols-1 gap-5 xl:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)]">
            <div class="card overflow-hidden">
              <div class="border-b border-line px-5 py-4">
                <SkeletonBlock width="84px" height="11px" />
                <SkeletonBlock width="220px" height="8px" class="mt-2" />
              </div>
              <div
                v-for="i in 5"
                :key="i"
                class="flex items-center gap-3 border-b border-line px-5 py-4 last:border-0"
              >
                <SkeletonBlock width="8px" height="8px" circle />
                <div class="flex-1 space-y-2">
                  <SkeletonBlock :width="`${56 - i * 4}%`" height="10px" />
                  <SkeletonBlock :width="`${34 + i * 3}%`" height="8px" />
                </div>
                <SkeletonBlock width="48px" height="18px" radius="6px" />
              </div>
            </div>
            <div class="card px-5 py-4">
              <SkeletonBlock width="88px" height="11px" />
              <SkeletonBlock width="200px" height="8px" class="mt-2" />
              <SkeletonBlock height="140px" radius="8px" class="mt-4" />
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>
