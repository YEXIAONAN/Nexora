<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import type { IconName } from '@/components/ui/icons'
import { useAuthStore } from '@/stores/auth'
import { useTeamsStore } from '@/stores/teams'
import { useThemeStore } from '@/stores/theme'

defineEmits<{ 'open-nav': [] }>()

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const teams = useTeamsStore()
const theme = useThemeStore()

const title = computed(() => (typeof route.meta.title === 'string' ? route.meta.title : 'Nexora'))

const themeLabel = computed(() => {
  if (theme.preference === 'light') return '浅色'
  if (theme.preference === 'dark') return '深色'
  return '跟随系统'
})

const themeIcon = computed<IconName>(() => {
  if (theme.preference === 'light') return 'sun'
  if (theme.preference === 'dark') return 'moon'
  return 'monitor'
})

const initials = computed(() => {
  const name = auth.displayName.trim()
  return name ? name.slice(0, 2).toUpperCase() : 'N'
})

const userMenuOpen = ref(false)
const userMenuRef = ref<HTMLElement | null>(null)

function onDocumentClick(event: MouseEvent): void {
  if (!userMenuOpen.value) return
  if (userMenuRef.value && !userMenuRef.value.contains(event.target as Node)) {
    userMenuOpen.value = false
  }
}

onMounted(() => document.addEventListener('click', onDocumentClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocumentClick))

function cycleTheme(): void {
  const next =
    theme.preference === 'system' ? 'light' : theme.preference === 'light' ? 'dark' : 'system'
  theme.setPreference(next)
}

async function onTeamChange(event: Event): Promise<void> {
  const teamId = (event.target as HTMLSelectElement).value
  teams.selectTeam(teamId)
  if (route.params.teamId && teamId !== route.params.teamId) {
    const name = String(route.name ?? '')
    if (['projects', 'team-members', 'my-contribution-results'].includes(name)) {
      await router.push({ name, params: { teamId } })
    } else if (name.startsWith('project-') || name === 'contribution-case') {
      await router.push({ name: 'projects', params: { teamId } })
    }
  }
}

async function logout(): Promise<void> {
  await auth.logout()
  teams.reset()
  await router.push({ name: 'login' })
}
</script>

<template>
  <header
    class="sticky top-0 z-20 flex h-[var(--topbar-height)] items-center gap-2 border-b border-line bg-canvas/85 px-3 backdrop-blur-md sm:px-5"
  >
    <button
      type="button"
      class="btn btn-ghost btn-icon lg:hidden"
      aria-label="打开导航"
      @click="$emit('open-nav')"
    >
      <AppIcon name="menu" :size="18" />
    </button>

    <div class="flex min-w-0 items-center gap-2 text-caption">
      <RouterLink
        to="/teams"
        class="hidden max-w-[220px] items-center gap-1.5 truncate rounded-sm text-ink-muted transition-colors hover:text-ink sm:flex"
      >
        <AppIcon name="users" :size="14" class="shrink-0 text-ink-subtle" />
        <span class="truncate">{{ teams.currentTeam?.name ?? '我的团队' }}</span>
      </RouterLink>
      <span class="hidden text-line-strong sm:inline" aria-hidden="true">/</span>
      <h1 class="truncate font-semibold text-ink">{{ title }}</h1>
    </div>

    <div class="ml-auto flex items-center gap-1">
      <select
        v-if="auth.isAuthenticated && teams.teams.length > 0"
        class="form-select hidden h-8 w-auto max-w-[180px] py-0 text-caption sm:block"
        :value="teams.currentTeamId ?? ''"
        aria-label="当前团队"
        @change="onTeamChange"
      >
        <option v-for="team in teams.teams" :key="team.id" :value="team.id">
          {{ team.name }}
        </option>
      </select>

      <AppTooltip v-if="auth.isAuthenticated" text="邀请收件箱" align="right">
        <RouterLink to="/invitations" class="btn btn-ghost btn-icon" aria-label="邀请收件箱">
          <AppIcon name="bell" :size="17" />
        </RouterLink>
      </AppTooltip>

      <AppTooltip :text="`主题：${themeLabel}`" align="right">
        <button
          type="button"
          class="btn btn-ghost h-9 gap-2 px-2.5"
          :aria-label="`主题：${themeLabel}`"
          @click="cycleTheme"
        >
          <AppIcon :name="themeIcon" :size="16" />
          <span class="hidden text-meta xl:inline">{{ themeLabel }}</span>
        </button>
      </AppTooltip>

      <div v-if="auth.isAuthenticated" ref="userMenuRef" class="relative hidden sm:block">
        <button
          type="button"
          class="flex h-9 items-center gap-2 rounded-control border border-transparent py-1 pr-2 pl-1.5 transition-colors hover:border-line hover:bg-surface-muted"
          aria-label="用户菜单"
          :aria-expanded="userMenuOpen"
          @click.stop="userMenuOpen = !userMenuOpen"
        >
          <span class="avatar h-7 w-7 text-meta" aria-hidden="true">{{ initials }}</span>
          <div class="hidden leading-tight md:block">
            <p class="max-w-[120px] truncate text-meta font-medium text-ink">
              {{ auth.displayName }}
            </p>
            <p class="text-micro text-ink-subtle">
              {{
                auth.user?.system_root ? 'ROOT' : auth.user?.platform_admin ? '平台管理员' : '成员'
              }}
            </p>
          </div>
          <AppIcon name="chevron-down" :size="13" class="text-ink-subtle" />
        </button>

        <div v-if="userMenuOpen" class="dropdown w-56" role="menu">
          <div class="border-b border-line px-3 py-2.5">
            <p class="truncate text-caption font-medium text-ink">{{ auth.displayName }}</p>
            <p class="truncate font-mono text-meta text-ink-subtle">@{{ auth.user?.username }}</p>
          </div>
          <div class="p-1">
            <RouterLink
              to="/settings"
              class="dropdown-item"
              role="menuitem"
              @click="userMenuOpen = false"
            >
              <AppIcon name="settings" :size="14" />
              个人设置
            </RouterLink>
            <RouterLink
              to="/invitations"
              class="dropdown-item"
              role="menuitem"
              @click="userMenuOpen = false"
            >
              <AppIcon name="inbox" :size="14" />
              邀请收件箱
            </RouterLink>
            <button
              type="button"
              class="dropdown-item text-danger hover:bg-danger-soft hover:text-danger"
              role="menuitem"
              @click="logout"
            >
              <AppIcon name="logout" :size="14" />
              退出登录
            </button>
          </div>
        </div>
      </div>

      <AppTooltip v-if="auth.isAuthenticated" text="退出登录" align="right">
        <button type="button" class="btn btn-ghost btn-icon" aria-label="退出登录" @click="logout">
          <AppIcon name="logout" :size="16" />
        </button>
      </AppTooltip>
    </div>
  </header>
</template>
