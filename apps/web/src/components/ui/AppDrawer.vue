<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    eyebrow?: string
    width?: string
  }>(),
  { eyebrow: '', width: 'max-w-[620px]' },
)
const emit = defineEmits<{ close: [] }>()
const panel = ref<HTMLElement | null>(null)
let restoreFocus: HTMLElement | null = null

function onKey(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.open) emit('close')
}

watch(
  () => props.open,
  (open) => {
    document.body.style.overflow = open ? 'hidden' : ''
    if (open) {
      restoreFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
      window.addEventListener('keydown', onKey)
      void nextTick(() => panel.value?.focus())
    } else {
      window.removeEventListener('keydown', onKey)
      restoreFocus?.focus()
      restoreFocus = null
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  document.body.style.overflow = ''
  window.removeEventListener('keydown', onKey)
})
</script>

<template>
  <Teleport to="body">
    <Transition name="drawer">
      <div
        v-if="open"
        class="overlay-backdrop justify-end"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
      >
        <div class="absolute inset-0 bg-black/40" aria-hidden="true" @click="emit('close')" />
        <aside
          ref="panel"
          class="drawer-panel outline-none"
          :class="width"
          tabindex="-1"
          @keydown.esc="emit('close')"
        >
          <header class="flex items-start justify-between gap-3 border-b border-line px-5 py-4">
            <div class="min-w-0">
              <p v-if="eyebrow" class="eyebrow">{{ eyebrow }}</p>
              <h2 class="mt-1 text-title font-semibold text-ink">{{ title }}</h2>
            </div>
            <button
              type="button"
              class="btn btn-ghost btn-icon-sm"
              aria-label="关闭"
              @click="emit('close')"
            >
              <AppIcon name="close" :size="15" />
            </button>
          </header>
          <div class="min-h-0 flex-1 overflow-y-auto">
            <slot />
          </div>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>
