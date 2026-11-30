<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    description?: string
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { description: '', size: 'md' },
)
const emit = defineEmits<{ close: [] }>()
const closeButton = ref<HTMLButtonElement | null>(null)
let restoreFocus: HTMLElement | null = null

const width: Record<string, string> = {
  sm: 'max-w-sm',
  md: 'max-w-md',
  lg: 'max-w-2xl',
}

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
      void nextTick(() => closeButton.value?.focus())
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
    <Transition name="modal">
      <div
        v-if="open"
        class="overlay-backdrop items-center justify-center px-4"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        @click.self="emit('close')"
      >
        <div class="dialog max-h-[calc(100vh-2rem)] overflow-y-auto" :class="width[size]">
          <div class="dialog-header">
            <div class="min-w-0">
              <h3 class="text-title font-semibold text-ink">{{ title }}</h3>
              <p v-if="description" class="card-description">{{ description }}</p>
            </div>
            <button
              ref="closeButton"
              type="button"
              class="btn btn-ghost btn-icon-sm"
              aria-label="关闭"
              @click="emit('close')"
            >
              <AppIcon name="close" :size="15" />
            </button>
          </div>
          <div class="dialog-body">
            <slot />
          </div>
          <div v-if="$slots.footer" class="dialog-footer">
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
