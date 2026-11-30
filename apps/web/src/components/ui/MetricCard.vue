<script setup lang="ts">
import { RouterLink } from 'vue-router'
import AppIcon from './AppIcon.vue'
import type { IconName } from './icons'

const props = withDefaults(
  defineProps<{
    label: string
    value: string | number
    hint?: string
    icon?: IconName
    to?: string
    tone?: 'default' | 'accent' | 'warning' | 'danger'
  }>(),
  { hint: '', icon: 'activity', to: '', tone: 'default' },
)

const valueTone: Record<string, string> = {
  default: 'text-ink',
  accent: 'text-ink',
  warning: 'text-warning',
  danger: 'text-danger',
}

const tileTone: Record<string, string> = {
  default: '',
  accent: 'icon-tile-accent',
  warning: 'icon-tile-warning',
  danger: 'icon-tile-danger',
}
</script>

<template>
  <component :is="to ? RouterLink : 'div'" :to="to || undefined" class="metric-card group">
    <div class="flex items-start justify-between gap-3 px-5 pt-4">
      <p class="text-caption font-medium text-ink-muted">{{ label }}</p>
      <span class="icon-tile transition-colors" :class="tileTone[props.tone]">
        <AppIcon :name="icon" :size="16" />
      </span>
    </div>
    <div class="px-5 pt-1 pb-4">
      <p class="metric-value" :class="valueTone[tone]">{{ value }}</p>
      <p v-if="hint" class="metric-meta mt-1 flex items-center justify-between gap-2">
        <span class="truncate">{{ hint }}</span>
        <AppIcon
          v-if="to"
          name="arrow-right"
          :size="13"
          class="shrink-0 text-ink-subtle opacity-0 transition-opacity group-hover:opacity-100"
        />
      </p>
    </div>
  </component>
</template>
