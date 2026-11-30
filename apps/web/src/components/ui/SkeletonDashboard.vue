<script setup lang="ts">
import SkeletonBlock from './SkeletonBlock.vue'
</script>

<template>
  <div class="page-stack" aria-hidden="true">
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <div v-for="i in 4" :key="i" class="card px-5 py-4">
        <div class="flex items-start justify-between gap-3">
          <SkeletonBlock width="64%" height="10px" />
          <SkeletonBlock width="34px" height="34px" radius="10px" />
        </div>
        <SkeletonBlock width="42px" height="26px" radius="6px" class="mt-4" />
        <SkeletonBlock width="72%" height="9px" class="mt-3" />
      </div>
    </div>

    <div class="grid grid-cols-1 items-start gap-5 xl:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)]">
      <div class="card overflow-hidden">
        <div class="flex items-center justify-between gap-3 border-b border-line px-5 py-4">
          <div class="space-y-2">
            <SkeletonBlock width="96px" height="12px" />
            <SkeletonBlock width="220px" height="9px" />
          </div>
          <SkeletonBlock width="72px" height="28px" radius="6px" />
        </div>
        <div class="divide-y divide-line">
          <div v-for="i in 6" :key="i" class="flex items-center gap-3 px-5 py-3.5">
            <SkeletonBlock width="8px" height="8px" circle />
            <div class="flex-1 space-y-2">
              <SkeletonBlock :width="`${58 - ((i * 6) % 16)}%`" height="11px" />
              <SkeletonBlock :width="`${34 + ((i * 8) % 12)}%`" height="9px" />
            </div>
            <SkeletonBlock width="44px" height="20px" radius="6px" />
            <SkeletonBlock width="52px" height="20px" radius="6px" />
          </div>
        </div>
      </div>

      <div class="flex flex-col gap-5">
        <div class="card overflow-hidden">
          <div class="flex items-center justify-between gap-3 border-b border-line px-5 py-4">
            <div class="space-y-2">
              <SkeletonBlock width="88px" height="12px" />
              <SkeletonBlock width="190px" height="9px" />
            </div>
            <SkeletonBlock width="28px" height="20px" radius="6px" />
          </div>
          <div class="flex flex-col items-center px-6 py-8">
            <SkeletonBlock width="44px" height="44px" radius="12px" />
            <SkeletonBlock width="140px" height="11px" class="mt-4" />
            <SkeletonBlock width="210px" height="9px" class="mt-2" />
          </div>
        </div>
        <div class="card">
          <div class="border-b border-line px-5 py-4">
            <SkeletonBlock width="96px" height="12px" />
            <SkeletonBlock width="100%" height="9px" class="mt-2" />
          </div>
          <div class="space-y-2 p-3">
            <SkeletonBlock height="46px" radius="8px" />
            <SkeletonBlock height="46px" radius="8px" />
          </div>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 items-start gap-5 xl:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)]">
      <div class="card overflow-hidden">
        <div class="flex items-center justify-between gap-3 border-b border-line px-5 py-4">
          <div class="space-y-2">
            <SkeletonBlock width="120px" height="12px" />
            <SkeletonBlock width="260px" height="9px" />
          </div>
          <SkeletonBlock width="72px" height="28px" radius="6px" />
        </div>
        <div class="space-y-2 border-b border-line px-5 py-4">
          <div class="flex items-center justify-between">
            <SkeletonBlock width="88px" height="9px" />
            <SkeletonBlock width="64px" height="9px" />
          </div>
          <SkeletonBlock height="8px" radius="999px" class="mt-2" />
          <SkeletonBlock width="220px" height="8px" class="mt-2" />
        </div>
        <div class="divide-y divide-line">
          <div v-for="i in 3" :key="i" class="flex items-center gap-5 px-5 py-4">
            <div class="w-[38%] space-y-2">
              <SkeletonBlock :width="`${52 - i * 6}%`" height="11px" />
              <SkeletonBlock width="46%" height="9px" />
            </div>
            <SkeletonBlock height="8px" radius="999px" class="flex-1" />
            <SkeletonBlock width="42px" height="9px" />
          </div>
        </div>
      </div>

      <div class="card overflow-hidden">
        <div class="border-b border-line px-5 py-4">
          <SkeletonBlock width="96px" height="12px" />
          <SkeletonBlock width="150px" height="9px" class="mt-2" />
        </div>
        <div class="divide-y divide-line">
          <div v-for="i in 6" :key="i" class="flex items-center gap-3 px-5 py-3">
            <SkeletonBlock width="28px" height="28px" radius="8px" />
            <div class="flex-1 space-y-2">
              <SkeletonBlock :width="`${62 - ((i * 7) % 18)}%`" height="10px" />
              <SkeletonBlock :width="`${38 + ((i * 5) % 14)}%`" height="8px" />
            </div>
            <SkeletonBlock width="44px" height="8px" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
