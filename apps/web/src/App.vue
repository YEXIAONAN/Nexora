<script setup lang="ts">
import { computed } from 'vue'
import { RouterView, useRoute } from 'vue-router'

import AppBootSkeleton from '@/components/layout/AppBootSkeleton.vue'
import AppShell from '@/components/layout/AppShell.vue'

const route = useRoute()
const booting = computed(() => route.name === undefined)
const bareBoot = ['/login', '/register'].includes(window.location.pathname)
</script>

<template>
  <AppBootSkeleton v-if="booting" :bare="bareBoot" />
  <RouterView v-else v-slot="{ Component, route: current }">
    <Transition name="page" mode="out-in">
      <component :is="Component" v-if="current.meta.bare" :key="current.fullPath" />
    </Transition>
    <AppShell v-if="!current.meta.bare">
      <Transition name="page" mode="out-in">
        <component :is="Component" :key="current.path" />
      </Transition>
    </AppShell>
  </RouterView>
</template>
