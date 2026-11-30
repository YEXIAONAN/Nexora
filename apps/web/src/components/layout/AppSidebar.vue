<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import SkeletonBlock from '@/components/ui/SkeletonBlock.vue'
import type { IconName } from '@/components/ui/icons'
import { useAuthStore } from '@/stores/auth'
import { useTeamsStore } from '@/stores/teams'
import { teamRoleLabel } from '@/utils/format'

defineProps<{ open: boolean }>()
defineEmits<{ close: [] }>()

interface NavItem {
  label: string
  to: string
  icon: IconName
  match?: string
}

const auth = useAuthStore()
const teams = useTeamsStore()
const route = useRoute()
const appVersion = __APP_VERSION__

const teamId = computed(() => teams.currentTeamId)

const workspace = computed<NavItem[]>(() => [
  { label: '工作台', to: '/', icon: 'home' },
  { label: '我的任务', to: '/my-tasks', icon: 'check' },
])

const collaboration = computed<NavItem[]>(() => {
  const id = teamId.value
  return [
    { label: '团队', to: '/teams', icon: 'users' },
    {
      label: '项目',
      to: id ? `/teams/${id}/projects` : '/teams',
      icon: 'folder',
      match: id ? `/teams/${id}/projects` : '/__no-team__/projects',
    },
    {
      label: '团队成员',
      to: id ? `/teams/${id}/members` : '/teams',
      icon: 'user',
      match: id ? `/teams/${id}/members` : '/__no-team__/members',
    },
    {
      label: '我的贡献',
      to: id ? `/teams/${id}/contribution-results` : '/teams',
      icon: 'layers',
      match: id ? `/teams/${id}/contribution-results` : '/__no-team__/contributions',
    },
    {
      label: '我的奖金',
      to: id ? `/teams/${id}/bonus-results` : '/teams',
      icon: 'award',
      match: id ? `/teams/${id}/bonus-results` : '/__no-team__/bonus',
    },
    { label: '邀请收件箱', to: '/invitations', icon: 'inbox' },
  ]
})

const management = computed<NavItem[]>(() => [{ label: '设置', to: '/settings', icon: 'settings' }])

const administration: NavItem[] = [
  { label: '用户管理', to: '/admin/users', icon: 'user' },
  { label: '系统状态', to: '/admin/system', icon: 'activity' },
]

const currentTeam = computed(() => teams.currentTeam)
const teamInitial = computed(() => {
  const name = currentTeam.value?.name?.trim() ?? ''
  return name ? name.slice(0, 2).toUpperCase() : 'N'
})
const userInitials = computed(() => {
  const name = auth.displayName.trim()
  return name ? name.slice(0, 2).toUpperCase() : 'N'
})
const userRole = computed(() => {
  if (auth.user?.system_root) return 'ROOT'
  if (auth.user?.platform_admin) return '平台管理员'
  return '成员'
})

function isActive(item: NavItem): boolean {
  if (item.match) return route.path.startsWith(item.match)
  if (item.to === '/') return route.path === '/'
  if (item.to === '/teams') return route.path === '/teams'
  return route.path === item.to
}
</script>

<template>
  <div>
    <Transition name="modal">
      <div
        v-if="open"
        class="fixed inset-0 z-30 bg-black/40 backdrop-blur-[1px] lg:hidden"
        aria-hidden="true"
        @click="$emit('close')"
      />
    </Transition>

    <aside
      class="fixed inset-y-0 left-0 z-40 flex w-[272px] flex-col border-r border-line bg-surface transition-transform duration-200 lg:w-[var(--sidebar-width)] lg:translate-x-0"
      :class="open ? 'translate-x-0' : '-translate-x-full'"
      aria-label="主导航"
    >
      <div class="flex h-[var(--topbar-height)] shrink-0 items-center justify-between px-4">
        <RouterLink to="/" class="group flex items-center gap-2.5" @click="$emit('close')">
          <span
            class="flex h-8 w-8 items-center justify-center rounded-[9px] bg-accent text-[13px] font-bold text-accent-contrast"
            aria-hidden="true"
          >
            N
          </span>
          <span class="flex flex-col">
            <span class="text-[15px] leading-5 font-semibold tracking-tight text-ink">Nexora</span>
            <span class="text-[10px] leading-3 tracking-wide text-ink-subtle">团队协作平台</span>
          </span>
        </RouterLink>
        <button
          type="button"
          class="btn btn-ghost btn-icon-sm lg:hidden"
          aria-label="关闭导航"
          @click="$emit('close')"
        >
          <AppIcon name="close" :size="17" />
        </button>
      </div>

      <div class="px-3 pt-2 pb-1">
        <p class="nav-group-label pt-0">工作空间</p>
        <div
          v-if="teams.loading && !currentTeam"
          class="flex items-center gap-2.5 rounded-control border border-line px-2.5 py-2"
          aria-hidden="true"
        >
          <SkeletonBlock width="32px" height="32px" radius="9px" />
          <div class="flex-1 space-y-1.5">
            <SkeletonBlock width="72%" height="9px" />
            <SkeletonBlock width="46%" height="7px" />
          </div>
        </div>
        <RouterLink
          v-else-if="currentTeam"
          to="/teams"
          class="group flex items-center gap-2.5 rounded-control border border-line bg-surface px-2.5 py-2 transition-colors hover:border-line-strong hover:bg-surface-hover"
          @click="$emit('close')"
        >
          <span class="avatar h-8 w-8 rounded-[9px]" aria-hidden="true">{{ teamInitial }}</span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-caption font-semibold text-ink">{{
              currentTeam.name
            }}</span>
            <span class="block truncate text-micro text-ink-subtle"
              >{{ teamRoleLabel(currentTeam.my_role) }} · {{ teams.teams.length }} 个团队</span
            >
          </span>
          <AppIcon
            name="arrow-right"
            :size="13"
            class="shrink-0 text-ink-subtle transition-colors group-hover:text-ink-muted"
          />
        </RouterLink>
        <RouterLink
          v-else
          to="/teams"
          class="flex items-center gap-2.5 rounded-control border border-dashed border-line px-2.5 py-2 text-caption text-ink-muted transition-colors hover:border-line-strong hover:text-ink"
          @click="$emit('close')"
        >
          <span class="icon-tile h-8 w-8 rounded-[9px]"><AppIcon name="users" :size="15" /></span>
          加入或创建团队
        </RouterLink>
      </div>

      <div class="flex-1 overflow-y-auto px-3 pb-4">
        <p class="nav-group-label">工作区</p>
        <nav class="space-y-0.5" aria-label="工作区导航">
          <RouterLink
            v-for="item in workspace"
            :key="item.to"
            :to="item.to"
            class="nav-item"
            :class="isActive(item) ? 'nav-item-active' : ''"
            :aria-current="isActive(item) ? 'page' : undefined"
            @click="$emit('close')"
          >
            <AppIcon :name="item.icon" :size="16" />
            <span>{{ item.label }}</span>
          </RouterLink>
        </nav>

        <p class="nav-group-label">团队协作</p>
        <nav class="space-y-0.5" aria-label="团队协作导航">
          <RouterLink
            v-for="item in collaboration"
            :key="item.label"
            :to="item.to"
            class="nav-item"
            :class="isActive(item) ? 'nav-item-active' : ''"
            :aria-current="isActive(item) ? 'page' : undefined"
            @click="$emit('close')"
          >
            <AppIcon :name="item.icon" :size="16" />
            <span class="truncate">{{ item.label }}</span>
          </RouterLink>
        </nav>

        <p class="nav-group-label">管理与设置</p>
        <nav class="space-y-0.5" aria-label="管理导航">
          <RouterLink
            v-for="item in management"
            :key="item.to"
            :to="item.to"
            class="nav-item"
            :class="isActive(item) ? 'nav-item-active' : ''"
            :aria-current="isActive(item) ? 'page' : undefined"
            @click="$emit('close')"
          >
            <AppIcon :name="item.icon" :size="16" />
            <span>{{ item.label }}</span>
          </RouterLink>
          <template v-if="auth.isPlatformAdmin">
            <RouterLink
              v-for="item in administration"
              :key="item.to"
              :to="item.to"
              class="nav-item"
              :class="isActive(item) ? 'nav-item-active' : ''"
              :aria-current="isActive(item) ? 'page' : undefined"
              @click="$emit('close')"
            >
              <AppIcon :name="item.icon" :size="16" />
              <span>{{ item.label }}</span>
            </RouterLink>
          </template>
        </nav>
      </div>

      <div class="shrink-0 border-t border-line px-3 py-3">
        <RouterLink
          to="/settings"
          class="flex items-center gap-2.5 rounded-control px-1.5 py-1.5 transition-colors hover:bg-surface-muted"
          @click="$emit('close')"
        >
          <span class="avatar h-8 w-8" aria-hidden="true">{{ userInitials }}</span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-caption font-medium text-ink">{{
              auth.displayName
            }}</span>
            <span class="block truncate text-micro text-ink-subtle">{{ userRole }}</span>
          </span>
          <AppIcon name="settings" :size="15" class="text-ink-subtle" />
        </RouterLink>
        <div class="mt-2 flex items-center justify-between px-1.5 text-micro text-ink-subtle">
          <span class="font-mono">v{{ appVersion }}</span>
          <span>团队数据隔离</span>
        </div>
      </div>
    </aside>
  </div>
</template>
