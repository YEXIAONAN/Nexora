<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'

import { useUiStore } from '@/stores/ui'
import AppIcon from './AppIcon.vue'

const ui = useUiStore()

function onKey(event: KeyboardEvent): void {
  if (event.key === 'Escape' && ui.confirmState) ui.resolveConfirm(false)
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="ui.confirmState"
        class="overlay-backdrop items-center justify-center px-4"
        role="dialog"
        aria-modal="true"
        @click.self="ui.resolveConfirm(false)"
      >
        <div class="dialog max-w-md p-5" role="document">
          <div class="flex items-start gap-3">
            <span
              class="icon-tile mt-0.5"
              :class="ui.confirmState.tone === 'danger' ? 'icon-tile-danger' : 'icon-tile-accent'"
            >
              <AppIcon :name="ui.confirmState.tone === 'danger' ? 'alert' : 'shield'" :size="16" />
            </span>
            <div class="min-w-0">
              <h2 class="text-title font-semibold text-ink">{{ ui.confirmState.title }}</h2>
              <p class="mt-1.5 text-body leading-6 text-ink-muted">
                {{ ui.confirmState.message }}
              </p>
            </div>
          </div>
          <div class="mt-5 flex justify-end gap-2">
            <button type="button" class="btn" @click="ui.resolveConfirm(false)">取消</button>
            <button
              type="button"
              class="btn"
              :class="ui.confirmState.tone === 'danger' ? 'btn-danger-solid' : 'btn-primary'"
              @click="ui.resolveConfirm(true)"
            >
              {{ ui.confirmState.confirmLabel }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
