<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import type { IconName } from './icons'

withDefaults(
  defineProps<{
    title: string
    message?: string
    icon?: IconName
    retryLabel?: string
  }>(),
  { message: '', icon: 'alert', retryLabel: '重试' },
)

defineEmits<{ retry: [] }>()
</script>

<template>
  <div class="card" role="alert">
    <div class="empty-state">
      <span class="empty-icon border-danger/20 bg-danger-soft text-danger">
        <AppIcon :name="icon" :size="18" />
      </span>
      <p class="empty-title">{{ title }}</p>
      <p v-if="message" class="empty-description">{{ message }}</p>
      <div class="mt-4 flex flex-wrap justify-center gap-2">
        <button type="button" class="btn btn-sm" @click="$emit('retry')">
          <AppIcon name="refresh" :size="14" />
          {{ retryLabel }}
        </button>
        <slot name="action" />
      </div>
    </div>
  </div>
</template>
