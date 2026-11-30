<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import { useUiStore } from '@/stores/ui'

const ui = useUiStore()

const toneClasses: Record<string, string> = {
  success: 'border-line bg-surface',
  error: 'border-line bg-surface',
  info: 'border-line bg-surface',
}

const iconTile: Record<string, string> = {
  success: 'icon-tile-accent',
  error: 'icon-tile-danger',
  info: '',
}
</script>

<template>
  <div
    class="pointer-events-none fixed inset-x-0 bottom-4 z-[60] flex flex-col items-center gap-2 px-4 sm:bottom-6"
    aria-live="polite"
  >
    <TransitionGroup name="toast">
      <div
        v-for="toast in ui.toasts"
        :key="toast.id"
        class="pointer-events-auto flex w-full max-w-md items-center gap-3 rounded-control border px-3.5 py-2.5 text-body shadow-pop"
        :class="toneClasses[toast.tone]"
        role="status"
      >
        <span class="icon-tile h-7 w-7 rounded-[8px]" :class="iconTile[toast.tone]">
          <AppIcon
            :name="toast.tone === 'success' ? 'check' : toast.tone === 'error' ? 'alert' : 'bell'"
            :size="14"
          />
        </span>
        <span class="min-w-0 grow leading-5 text-ink">{{ toast.text }}</span>
        <button
          type="button"
          class="shrink-0 rounded p-0.5 text-ink-subtle transition-colors hover:text-ink"
          aria-label="关闭提示"
          @click="ui.dismiss(toast.id)"
        >
          <AppIcon name="close" :size="14" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>
