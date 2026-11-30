<script setup lang="ts">
withDefaults(defineProps<{ text: string; align?: 'center' | 'left' | 'right' }>(), {
  align: 'center',
})
</script>

<template>
  <span class="tooltip-wrap">
    <slot />
    <span
      class="tooltip-bubble"
      :class="
        align === 'right'
          ? 'right-0 left-auto translate-x-0'
          : align === 'left'
            ? 'left-0 -translate-x-0'
            : ''
      "
      role="tooltip"
    >
      {{ text }}
    </span>
  </span>
</template>
