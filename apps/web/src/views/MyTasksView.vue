<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import { listProjects, type Project } from '@/api/projects'
import { getTaskTree, taskStatusLabel, type Task } from '@/api/tasks'
import { listTeamMembers, type TeamMember } from '@/api/teams'
import AppIcon from '@/components/ui/AppIcon.vue'
import AlertBanner from '@/components/ui/AlertBanner.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedControl from '@/components/ui/SegmentedControl.vue'
import SkeletonBlock from '@/components/ui/SkeletonBlock.vue'
import SkeletonTable from '@/components/ui/SkeletonTable.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import { useSkeleton } from '@/composables/useSkeleton'
import { useAuthStore } from '@/stores/auth'
import { useTeamsStore } from '@/stores/teams'

interface Row {
  task: Task
  project: Project
}

const auth = useAuthStore()
const teams = useTeamsStore()
const router = useRouter()

const loading = ref(true)
const error = ref<string | null>(null)
const rows = ref<Row[]>([])
const projects = ref<Project[]>([])
const members = ref<TeamMember[]>([])
const statusFilter = ref<'open' | 'awaiting_review' | 'all'>('open')
const projectFilter = ref('')
const search = ref('')
const loadedTeamId = ref<string | null>(null)
let generation = 0
let controller: AbortController | null = null

const teamId = computed(() => teams.currentTeamId)
const pending = computed(() => loading.value || teams.loading)
const showSkeleton = useSkeleton(pending)

const filtered = computed(() => {
  const needle = search.value.trim().toLowerCase()
  return rows.value.filter(({ task, project }) => {
    if (projectFilter.value && project.id !== projectFilter.value) return false
    if (
      statusFilter.value === 'open' &&
      (task.status === 'completed' || task.status === 'cancelled')
    ) {
      return false
    }
    if (statusFilter.value === 'awaiting_review' && task.status !== 'awaiting_review') return false
    if (needle && !task.title.toLowerCase().includes(needle)) return false
    return true
  })
})

const memberNames = computed(() => {
  const map = new Map<string, string>()
  for (const member of members.value)
    map.set(member.user_id, member.display_name || member.username)
  return map
})

const summary = computed(() => {
  const open = rows.value.filter(
    (row) => row.task.status !== 'completed' && row.task.status !== 'cancelled',
  )
  return {
    open: open.length,
    review: rows.value.filter((row) => row.task.status === 'awaiting_review').length,
    overdue: open.filter((row) => isOverdue(row.task)).length,
    completed: rows.value.filter((row) => row.task.status === 'completed').length,
  }
})

const priorityLabel: Record<Task['priority'], string> = {
  low: '低',
  normal: '普通',
  high: '高',
  urgent: '紧急',
}

const priorityTone: Record<Task['priority'], 'neutral' | 'warning' | 'danger'> = {
  low: 'neutral',
  normal: 'neutral',
  high: 'warning',
  urgent: 'danger',
}

const statusTone: Record<Task['status'], 'neutral' | 'success' | 'danger' | 'warning' | 'info'> = {
  pending: 'neutral',
  in_progress: 'info',
  awaiting_review: 'warning',
  completed: 'success',
  rejected: 'danger',
  cancelled: 'neutral',
}

const filterOptions = computed(() => [
  {
    value: 'open',
    label: '待完成',
    count: rows.value.filter(
      (row) => row.task.status !== 'completed' && row.task.status !== 'cancelled',
    ).length,
  },
  {
    value: 'awaiting_review',
    label: '待验收',
    count: rows.value.filter((row) => row.task.status === 'awaiting_review').length,
  },
  { value: 'all', label: '全部', count: rows.value.length },
])

function isOverdue(task: Task): boolean {
  return (
    !!task.planned_end_at &&
    task.status !== 'completed' &&
    task.status !== 'cancelled' &&
    new Date(task.planned_end_at).getTime() < Date.now()
  )
}

function dueInfo(task: Task): { text: string; tone: string } {
  if (!task.planned_end_at) return { text: '未设置', tone: 'text-ink-subtle' }
  const end = new Date(task.planned_end_at)
  const days = Math.ceil((end.getTime() - Date.now()) / 86_400_000)
  if (isOverdue(task)) return { text: `已逾期 ${Math.max(1, -days)} 天`, tone: 'text-danger' }
  if (task.status === 'completed' || task.status === 'cancelled') {
    return { text: `${end.getMonth() + 1}/${end.getDate()}`, tone: 'text-ink-muted' }
  }
  if (days <= 1) return { text: '今天截止', tone: 'text-warning' }
  if (days <= 3) return { text: `剩 ${days} 天`, tone: 'text-warning' }
  return { text: `${end.getMonth() + 1}/${end.getDate()}`, tone: 'text-ink-muted' }
}

function ownerName(task: Task): string {
  return memberNames.value.get(task.owner_id) ?? '未知'
}

function openTask(row: Row): void {
  void router.push(`/teams/${row.project.team_id}/projects/${row.project.id}?task=${row.task.id}`)
}

async function load(): Promise<void> {
  const current = ++generation
  controller?.abort()
  controller = null
  const currentTeamId = teamId.value
  const contextChanged = loadedTeamId.value !== currentTeamId
  if (contextChanged) {
    loadedTeamId.value = null
    projects.value = []
    members.value = []
    rows.value = []
    projectFilter.value = ''
  }
  error.value = null
  loading.value = !!currentTeamId
  if (!currentTeamId) {
    loadedTeamId.value = null
    projects.value = []
    members.value = []
    rows.value = []
    projectFilter.value = ''
    return
  }
  controller = new AbortController()
  const { signal } = controller
  try {
    const [projectList, memberList] = await Promise.all([
      listProjects(currentTeamId, signal),
      listTeamMembers(currentTeamId, signal).catch(() => []),
    ])
    if (current !== generation) return
    projects.value = projectList
    members.value = memberList
    const trees = await Promise.all(
      projectList.map((project) =>
        getTaskTree(currentTeamId, project.id, signal)
          .then((tree) => ({ project, tree }))
          .catch((reason: unknown) => {
            if (reason instanceof ApiError && (reason.status === 403 || reason.status === 404)) {
              return null
            }
            throw reason
          }),
      ),
    )
    if (current !== generation) return
    const collected: Row[] = []
    for (const entry of trees) {
      if (!entry) continue
      for (const task of entry.tree.tasks) {
        const involved =
          task.owner_id === auth.user?.id || task.collaborator_ids.includes(auth.user?.id ?? '')
        if (involved) collected.push({ task, project: entry.project })
      }
    }
    collected.sort((a, b) => {
      const rank = { urgent: 0, high: 1, normal: 2, low: 3 }
      return (
        rank[a.task.priority] - rank[b.task.priority] ||
        (a.task.planned_end_at ?? '9999').localeCompare(b.task.planned_end_at ?? '9999')
      )
    })
    rows.value = collected
    loadedTeamId.value = currentTeamId
  } catch (reason) {
    if (current !== generation) return
    if (reason instanceof DOMException && reason.name === 'AbortError') return
    error.value = reason instanceof ApiError ? reason.message : '无法加载任务'
  } finally {
    if (current === generation) loading.value = false
  }
}

onMounted(async () => {
  const current = generation
  if (auth.user) await teams.loadTeams(auth.user.id)
  if (current === generation) await load()
})

watch(teamId, load)
onBeforeUnmount(() => {
  generation++
  controller?.abort()
})
</script>

<template>
  <div class="page-stack">
    <PageHeader
      eyebrow="我的任务"
      title="分配给我的工作"
      :description="
        teams.currentTeam
          ? `当前团队：${teams.currentTeam.name}`
          : pending
            ? '正在加载当前团队的任务…'
            : '加入并选择团队后查看任务。'
      "
    >
      <template #actions>
        <select
          v-model="projectFilter"
          class="form-select h-9 w-auto min-w-[150px] py-0"
          aria-label="按项目筛选"
        >
          <option value="">全部项目</option>
          <option v-for="project in projects" :key="project.id" :value="project.id">
            {{ project.name }}
          </option>
        </select>
        <button type="button" class="btn" :disabled="loading || !teamId" @click="load">
          <AppIcon name="refresh" :size="15" :class="loading ? 'animate-spin' : ''" />
          刷新
        </button>
      </template>
    </PageHeader>

    <ErrorState
      v-if="error && rows.length === 0"
      title="任务加载失败"
      :message="error"
      @retry="load"
    />
    <AlertBanner v-else-if="error" tone="danger" :message="error">
      <template #action>
        <button type="button" class="btn btn-sm" :disabled="loading" @click="load">重试</button>
      </template>
    </AlertBanner>

    <template v-else-if="pending && rows.length === 0">
      <div v-if="showSkeleton" class="space-y-4" aria-hidden="true">
        <div class="card flex flex-wrap items-center gap-8 px-5 py-3.5">
          <div v-for="i in 3" :key="i" class="flex items-center gap-2.5">
            <SkeletonBlock width="32px" height="32px" radius="9px" />
            <div class="space-y-1.5">
              <SkeletonBlock width="40px" height="8px" />
              <SkeletonBlock width="24px" height="16px" />
            </div>
          </div>
          <SkeletonBlock width="160px" height="9px" class="ml-auto" />
        </div>
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <SkeletonBlock width="216px" height="34px" radius="8px" />
          <SkeletonBlock width="288px" height="34px" radius="8px" />
        </div>
        <SkeletonTable :rows="6" :columns="3" />
      </div>
    </template>

    <div v-else-if="!teamId" class="card">
      <EmptyState
        icon="users"
        title="还没有团队"
        description="请联系团队管理员发送邀请，加入团队后，这里会显示分配给你的任务。"
      >
        <template #action>
          <RouterLink to="/teams" class="btn btn-primary btn-sm">前往团队</RouterLink>
        </template>
      </EmptyState>
    </div>

    <template v-else>
      <div
        class="card flex flex-wrap items-center gap-x-8 gap-y-3 px-5 py-3.5"
        aria-label="我的任务概览"
      >
        <div class="flex items-center gap-2.5">
          <span class="icon-tile icon-tile-accent h-8 w-8 rounded-[9px]">
            <AppIcon name="check" :size="15" />
          </span>
          <div>
            <p class="text-meta text-ink-subtle">待完成</p>
            <p class="text-title leading-5 font-semibold text-ink">{{ summary.open }}</p>
          </div>
        </div>
        <div class="hidden h-8 w-px bg-line sm:block" aria-hidden="true" />
        <div class="flex items-center gap-2.5">
          <span class="icon-tile icon-tile-warning h-8 w-8 rounded-[9px]">
            <AppIcon name="inbox" :size="15" />
          </span>
          <div>
            <p class="text-meta text-ink-subtle">待验收</p>
            <p class="text-title leading-5 font-semibold text-ink">{{ summary.review }}</p>
          </div>
        </div>
        <div class="hidden h-8 w-px bg-line sm:block" aria-hidden="true" />
        <div class="flex items-center gap-2.5">
          <span
            class="icon-tile h-8 w-8 rounded-[9px]"
            :class="summary.overdue ? 'icon-tile-danger' : ''"
          >
            <AppIcon name="clock" :size="15" />
          </span>
          <div>
            <p class="text-meta text-ink-subtle">已逾期</p>
            <p
              class="text-title leading-5 font-semibold"
              :class="summary.overdue ? 'text-danger' : 'text-ink'"
            >
              {{ summary.overdue }}
            </p>
          </div>
        </div>
        <p class="ml-auto hidden text-meta text-ink-subtle md:block">
          已完成 {{ summary.completed }} 个 · 共 {{ rows.length }} 个任务
        </p>
        <span v-if="loading" class="refresh-indicator ml-auto md:ml-0">
          <AppIcon name="refresh" :size="13" class="animate-spin" />
          正在刷新
        </span>
      </div>

      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <SegmentedControl
          v-model="statusFilter"
          :options="filterOptions"
          aria-label="任务状态筛选"
        />
        <div class="relative sm:w-72">
          <AppIcon
            name="search"
            :size="15"
            class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-subtle"
          />
          <input
            v-model="search"
            type="search"
            class="form-input h-9 pl-9"
            placeholder="搜索任务标题"
            aria-label="搜索任务"
          />
        </div>
      </div>

      <div v-if="filtered.length === 0" class="card">
        <EmptyState
          icon="check"
          :title="rows.length === 0 ? '暂时没有分配给你的任务' : '没有符合筛选条件的任务'"
          :description="
            rows.length === 0
              ? '项目负责人可以在项目任务中把你设为负责人或协作成员。'
              : '调整筛选条件后再试。'
          "
        >
          <template #action>
            <RouterLink v-if="teamId" :to="`/teams/${teamId}/projects`" class="btn btn-sm">
              浏览项目
            </RouterLink>
          </template>
        </EmptyState>
      </div>

      <div v-else class="card overflow-hidden">
        <div class="card-header">
          <div>
            <h3 class="card-title">任务列表</h3>
            <p class="card-description">
              共 {{ filtered.length }} 个结果，点击任务进入项目工作区。
            </p>
          </div>
          <span class="badge">{{ filtered.length }}</span>
        </div>
        <div class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th>任务</th>
                <th class="hidden md:table-cell">项目</th>
                <th class="hidden sm:table-cell">优先级</th>
                <th class="hidden lg:table-cell">截止时间</th>
                <th>状态</th>
                <th />
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="row in filtered"
                :key="row.task.id"
                class="row-clickable"
                @click="openTask(row)"
              >
                <td>
                  <div class="flex items-center gap-2.5">
                    <span
                      class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border text-[10px] font-semibold uppercase"
                      :class="
                        row.task.status === 'completed'
                          ? 'border-line bg-surface-muted text-ink-subtle'
                          : 'border-accent/20 bg-accent-soft text-accent-strong'
                      "
                      aria-hidden="true"
                    >
                      {{ ownerName(row.task).slice(0, 1) }}
                    </span>
                    <div class="min-w-0">
                      <p
                        class="max-w-[320px] truncate font-medium"
                        :class="row.task.status === 'completed' ? 'text-ink-muted' : 'text-ink'"
                      >
                        {{ row.task.title }}
                      </p>
                      <p class="mt-0.5 truncate text-meta text-ink-subtle">
                        负责人 {{ ownerName(row.task) }}
                      </p>
                    </div>
                  </div>
                </td>
                <td class="hidden text-caption text-ink-muted md:table-cell">
                  {{ row.project.name }}
                </td>
                <td class="hidden sm:table-cell">
                  <StatusBadge
                    :label="priorityLabel[row.task.priority]"
                    :tone="priorityTone[row.task.priority]"
                  />
                </td>
                <td class="hidden lg:table-cell">
                  <span class="text-caption" :class="dueInfo(row.task).tone">
                    {{ dueInfo(row.task).text }}
                  </span>
                </td>
                <td>
                  <StatusBadge
                    :label="taskStatusLabel[row.task.status]"
                    :tone="statusTone[row.task.status]"
                  />
                </td>
                <td class="text-right">
                  <AppIcon name="arrow-right" :size="15" class="text-ink-subtle" />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>
