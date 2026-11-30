<script setup lang="ts">
withDefaults(
  defineProps<{
    width?: string
    height?: string
    radius?: string
    circle?: boolean
  }>(),
  { width: '100%', height: '12px', radius: '', circle: false },
)
</script>

<template>
  <span
    class="skeleton block shrink-0"
    :style="{
      width: circle ? height : width,
      height,
      borderRadius: circle ? '9999px' : radius || undefined,
    }"
    aria-hidden="true"
  />
</template>
