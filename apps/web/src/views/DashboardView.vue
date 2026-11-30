<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import { listProjects, type Project } from '@/api/projects'
import { pendingReviews, type PendingReview } from '@/api/submissions'
import { getTaskTree, taskStatusLabel, type Task } from '@/api/tasks'
import { listTeamMembers, type TeamMember } from '@/api/teams'
import AlertBanner from '@/components/ui/AlertBanner.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import ErrorState from '@/components/ui/ErrorState.vue'
import MetricCard from '@/components/ui/MetricCard.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SkeletonDashboard from '@/components/ui/SkeletonDashboard.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'
import { useSkeleton } from '@/composables/useSkeleton'
import { useAuthStore } from '@/stores/auth'
import { useTeamsStore } from '@/stores/teams'
import { useUiStore } from '@/stores/ui'
import { formatRelativeFromNow, teamRoleLabel } from '@/utils/format'

interface MyTask {
  task: Task
  project: Project
}

interface ProjectStat {
  progress_bps: number
  leaf_count: number
  completed_leaves: number
  task_count: number
}

interface TaskEntry {
  task: Task
  project: Project
}

const auth = useAuthStore()
const teams = useTeamsStore()
const ui = useUiStore()
const router = useRouter()

const loading = ref(true)
const failed = ref<string | null>(null)
const projects = ref<Project[]>([])
const myTasks = ref<MyTask[]>([])
const reviews = ref<PendingReview[]>([])
const members = ref<TeamMember[]>([])
const stats = ref<Record<string, ProjectStat>>({})
const taskEntries = ref<TaskEntry[]>([])
const loadedTeamId = ref<string | null>(null)
let generation = 0
let controller: AbortController | null = null

const teamId = computed(() => teams.currentTeamId)
const team = computed(() => teams.currentTeam)
const activeProjects = computed(() =>
  projects.value.filter((project) => project.status === 'active'),
)
const openTasks = computed(() => myTasks.value.filter(({ task }) => task.status !== 'completed'))
const overdueTasks = computed(() => openTasks.value.filter(({ task }) => isOverdue(task)))
const memberNames = computed(() => {
  const map = new Map<string, string>()
  for (const member of members.value)
    map.set(member.user_id, member.display_name || member.username)
  return map
})

const teamSummary = computed(() => {
  if (!team.value) return '先创建或加入一个团队，开始管理项目与任务。'
  return `${teamRoleLabel(team.value.my_role)} · ${members.value.length} 名成员 · ${projects.value.length} 个项目`
})

const skeletonLoading = computed(
  () => loading.value || (teams.loading && loadedTeamId.value !== teamId.value),
)
const showSkeleton = useSkeleton(skeletonLoading)

const statusCounts = computed(() => {
  const counts = {
    pending: 0,
    in_progress: 0,
    awaiting_review: 0,
    completed: 0,
    rejected: 0,
    cancelled: 0,
  }
  for (const { task } of taskEntries.value) counts[task.status] += 1
  return counts
})
const statusTotal = computed(() =>
  Object.values(statusCounts.value).reduce((sum, value) => sum + value, 0),
)
const statusSegments = computed(() => {
  const total = statusTotal.value || 1
  const segments = [
    {
      key: 'pending',
      label: '待开始',
      tone: 'bg-ink-subtle/60',
      count: statusCounts.value.pending,
    },
    { key: 'in_progress', label: '进行中', tone: 'bg-info', count: statusCounts.value.in_progress },
    {
      key: 'awaiting_review',
      label: '待验收',
      tone: 'bg-warning',
      count: statusCounts.value.awaiting_review,
    },
    { key: 'rejected', label: '已驳回', tone: 'bg-danger', count: statusCounts.value.rejected },
    { key: 'completed', label: '已完成', tone: 'bg-accent', count: statusCounts.value.completed },
  ].filter((segment) => segment.count > 0)
  return segments.map((segment) => ({ ...segment, width: `${(segment.count / total) * 100}%` }))
})

const recentActivity = computed(() =>
  [...taskEntries.value]
    .sort((a, b) => b.task.updated_at.localeCompare(a.task.updated_at))
    .slice(0, 6),
)

const priorityTone: Record<Task['priority'], 'neutral' | 'warning' | 'danger'> = {
  low: 'neutral',
  normal: 'neutral',
  high: 'warning',
  urgent: 'danger',
}

const priorityLabel: Record<Task['priority'], string> = {
  low: '低',
  normal: '普通',
  high: '高',
  urgent: '紧急',
}

function statusTone(status: Task['status']): 'neutral' | 'success' | 'danger' | 'warning' | 'info' {
  if (status === 'completed') return 'success'
  if (status === 'awaiting_review') return 'warning'
  if (status === 'rejected') return 'danger'
  if (status === 'in_progress') return 'info'
  return 'neutral'
}

function ownerName(task: Task): string {
  return memberNames.value.get(task.owner_id) ?? '未分配'
}

function leadName(project: Project): string {
  return memberNames.value.get(project.lead_id) ?? '—'
}

function projectStat(project: Project): ProjectStat | null {
  return stats.value[project.id] ?? null
}

function progressText(project: Project): string {
  const stat = projectStat(project)
  return stat ? `${(stat.progress_bps / 100).toFixed(2)}%` : '—'
}

function isOverdue(task: Task): boolean {
  return (
    !!task.planned_end_at &&
    task.status !== 'completed' &&
    task.status !== 'cancelled' &&
    new Date(task.planned_end_at).getTime() < Date.now()
  )
}

function dueInfo(task: Task): { text: string; tone: string } | null {
  if (!task.planned_end_at) return null
  const end = new Date(task.planned_end_at)
  const days = Math.ceil((end.getTime() - Date.now()) / 86_400_000)
  if (isOverdue(task)) {
    return { text: `已逾期 ${Math.max(1, -days)} 天`, tone: 'text-danger' }
  }
  if (task.status === 'completed' || task.status === 'cancelled') {
    return { text: `${end.getMonth() + 1}/${end.getDate()} 截止`, tone: 'text-ink-subtle' }
  }
  if (days <= 1) return { text: '今天截止', tone: 'text-warning' }
  if (days <= 3) return { text: `剩 ${days} 天`, tone: 'text-warning' }
  return { text: `${end.getMonth() + 1}/${end.getDate()} 截止`, tone: 'text-ink-subtle' }
}

function taskLink(item: MyTask): string {
  return `/teams/${item.project.team_id}/projects/${item.project.id}?task=${item.task.id}`
}

function activityLink(item: TaskEntry): string {
  return `/teams/${item.project.team_id}/projects/${item.project.id}?task=${item.task.id}`
}

function reviewLink(review: PendingReview): string {
  return `/teams/${teamId.value}/projects/${review.project_id}?task=${review.task_id}`
}

function clear(): void {
  projects.value = []
  myTasks.value = []
  reviews.value = []
  members.value = []
  stats.value = {}
  taskEntries.value = []
  loadedTeamId.value = null
}

async function load(): Promise<void> {
  const currentTeamId = teamId.value
  if (!currentTeamId) {
    loading.value = false
    failed.value = null
    clear()
    return
  }
  if (loadedTeamId.value !== currentTeamId) clear()
  const current = ++generation
  controller?.abort()
  controller = new AbortController()
  const signal = controller.signal
  loading.value = true
  failed.value = null
  try {
    const [projectList, memberList, pending] = await Promise.all([
      listProjects(currentTeamId, signal),
      listTeamMembers(currentTeamId, signal).catch(() => []),
      pendingReviews(currentTeamId).catch(() => []),
    ])
    if (current !== generation) return
    const active = projectList.filter((project) => project.status === 'active').slice(0, 12)
    const trees = await Promise.all(
      active.map((project) =>
        getTaskTree(currentTeamId, project.id, signal)
          .then((tree) => ({ project, tree }))
          .catch(() => null),
      ),
    )
    if (current !== generation) return
    projects.value = projectList
    members.value = memberList
    reviews.value = pending
    const mine: MyTask[] = []
    const nextStats: Record<string, ProjectStat> = {}
    const entries: TaskEntry[] = []
    for (const entry of trees) {
      if (!entry) continue
      const { project, tree } = entry
      nextStats[project.id] = {
        progress_bps: tree.progress.progress_bps,
        leaf_count: tree.progress.leaf_count,
        completed_leaves: tree.tasks.filter((task) => task.is_leaf && task.status === 'completed')
          .length,
        task_count: tree.tasks.length,
      }
      for (const task of tree.tasks) {
        entries.push({ task, project })
        const involved =
          task.owner_id === auth.user?.id || task.collaborator_ids.includes(auth.user?.id ?? '')
        if (involved && task.status !== 'completed' && task.status !== 'cancelled') {
          mine.push({ task, project })
        }
      }
    }
    mine.sort((a, b) => {
      const rank = { urgent: 0, high: 1, normal: 2, low: 3 }
      const byPriority = rank[a.task.priority] - rank[b.task.priority]
      if (byPriority !== 0) return byPriority
      return (a.task.planned_end_at ?? '9999').localeCompare(b.task.planned_end_at ?? '9999')
    })
    myTasks.value = mine
    stats.value = nextStats
    taskEntries.value = entries
    loadedTeamId.value = currentTeamId
  } catch (reason) {
    if (current !== generation) return
    if (reason instanceof DOMException && reason.name === 'AbortError') return
    failed.value = reason instanceof ApiError ? reason.message : '工作台数据加载失败'
  } finally {
    if (current === generation) loading.value = false
  }
}

onMounted(async () => {
  if (auth.user) await teams.loadTeams(auth.user.id)
  await load()
})

watch(teamId, load)

async function goCreateProject(): Promise<void> {
  if (!teamId.value) return
  await router.push(`/teams/${teamId.value}/projects?create=1`)
}

function goCreateTask(): void {
  if (!teamId.value) return
  if (activeProjects.value.length === 0) {
    ui.notify('请先创建一个项目，再添加任务', 'info')
    void goCreateProject()
    return
  }
  void router.push(`/teams/${teamId.value}/projects/${activeProjects.value[0].id}?createTask=1`)
}

function goTeam(): void {
  void router.push('/teams')
}
</script>

<template>
  <div class="page-stack">
    <PageHeader
      eyebrow="工作台"
      :title="team ? team.name : skeletonLoading ? '正在载入工作台' : '欢迎使用 Nexora'"
      :description="
        team
          ? `${teamSummary}。这里汇总你当前团队的待办、审核与项目进展。`
          : skeletonLoading
            ? '正在加载当前团队与任务数据…'
            : '先创建或加入一个团队，开始管理项目与任务。'
      "
    >
      <template #actions>
        <button type="button" class="btn" :disabled="!team || loading" @click="load">
          <AppIcon name="refresh" :size="15" :class="loading ? 'animate-spin' : ''" />
          刷新
        </button>
        <button type="button" class="btn" :disabled="!team" @click="goCreateTask">
          <AppIcon name="plus" :size="15" />
          新建任务
        </button>
        <button type="button" class="btn btn-primary" :disabled="!team" @click="goCreateProject">
          <AppIcon name="folder" :size="15" />
          新建项目
        </button>
      </template>
    </PageHeader>

    <ErrorState
      v-if="failed && loadedTeamId === null"
      title="工作台数据加载失败"
      :message="failed"
      @retry="load"
    />
    <AlertBanner v-else-if="failed" tone="danger" :message="failed">
      <template #action>
        <button type="button" class="btn btn-sm" :disabled="loading" @click="load">重试</button>
      </template>
    </AlertBanner>

    <div v-if="!failed && !team && !loading && !teams.loading" class="card">
      <EmptyState
        icon="users"
        title="还没有可用的团队"
        description="创建一个团队，或先在「邀请收件箱」接受别人的邀请。团队之间的数据完全隔离。"
      >
        <template #action>
          <button type="button" class="btn btn-primary btn-sm" @click="goTeam">前往团队</button>
          <RouterLink to="/invitations" class="btn btn-sm">查看邀请</RouterLink>
        </template>
      </EmptyState>
    </div>

    <template v-else-if="!failed || loadedTeamId !== null">
      <SkeletonDashboard v-if="showSkeleton" />
      <template v-else>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <MetricCard
            label="进行中的项目"
            :value="activeProjects.length"
            :hint="`共 ${projects.length} 个项目`"
            icon="folder"
            tone="accent"
            :to="teamId ? `/teams/${teamId}/projects` : ''"
          />
          <MetricCard
            label="分配给我的待办"
            :value="openTasks.length"
            :hint="
              overdueTasks.length
                ? `其中 ${overdueTasks.length} 个已逾期`
                : '按优先级与截止时间排序'
            "
            icon="check"
            to="/my-tasks"
            :tone="overdueTasks.length ? 'warning' : 'default'"
          />
          <MetricCard
            label="待我审核"
            :value="reviews.length"
            hint="等待处理的成果提交"
            icon="inbox"
            :tone="reviews.length ? 'warning' : 'default'"
          />
          <MetricCard
            label="团队成员"
            :value="members.length"
            :hint="team ? `${teamRoleLabel(team.my_role)} · 数据按团队隔离` : '当前团队的活跃成员'"
            icon="users"
            :to="teamId ? `/teams/${teamId}/members` : ''"
          />
        </div>

        <div
          class="grid grid-cols-1 items-start gap-5 xl:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)]"
        >
          <section class="card overflow-hidden">
            <div class="card-header">
              <div>
                <h3 class="card-title">我的待办</h3>
                <p class="card-description">按优先级与截止时间排序，点击进入任务详情。</p>
              </div>
              <RouterLink to="/my-tasks" class="btn btn-sm">全部任务</RouterLink>
            </div>
            <EmptyState
              v-if="myTasks.length === 0"
              icon="check"
              title="暂时没有分配给你的任务"
              description="创建项目后，把任务分配给自己或团队成员。"
            >
              <template #action>
                <button type="button" class="btn btn-sm" @click="goCreateTask">
                  创建第一个任务
                </button>
              </template>
            </EmptyState>
            <ul v-else class="divide-y divide-line">
              <li v-for="item in myTasks.slice(0, 6)" :key="item.task.id">
                <RouterLink
                  :to="taskLink(item)"
                  class="group flex items-center gap-3 px-5 py-3 transition-colors hover:bg-surface-hover"
                >
                  <span
                    class="h-2 w-2 shrink-0 rounded-full"
                    :class="{
                      'bg-danger': item.task.priority === 'urgent',
                      'bg-warning': item.task.priority === 'high',
                      'bg-accent': !['urgent', 'high'].includes(item.task.priority),
                    }"
                    aria-hidden="true"
                  />
                  <div class="min-w-0 flex-1">
                    <p class="truncate text-body font-medium text-ink">{{ item.task.title }}</p>
                    <p class="mt-0.5 flex flex-wrap items-center gap-x-2 text-meta text-ink-subtle">
                      <span class="truncate">{{ item.project.name }}</span>
                      <span aria-hidden="true">·</span>
                      <span>{{ ownerName(item.task) }}</span>
                      <template v-if="dueInfo(item.task)">
                        <span aria-hidden="true">·</span>
                        <span :class="dueInfo(item.task)!.tone">{{
                          dueInfo(item.task)!.text
                        }}</span>
                      </template>
                    </p>
                  </div>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <StatusBadge
                      v-if="item.task.priority === 'high' || item.task.priority === 'urgent'"
                      :label="priorityLabel[item.task.priority]"
                      :tone="priorityTone[item.task.priority]"
                    />
                    <StatusBadge
                      :label="taskStatusLabel[item.task.status]"
                      :tone="statusTone(item.task.status)"
                    />
                    <AppIcon
                      name="arrow-right"
                      :size="14"
                      class="text-ink-subtle opacity-0 transition-opacity group-hover:opacity-100"
                    />
                  </div>
                </RouterLink>
              </li>
            </ul>
            <div
              v-if="myTasks.length > 6"
              class="border-t border-line px-5 py-2.5 text-center text-meta text-ink-subtle"
            >
              还有 {{ myTasks.length - 6 }} 个待办，前往「我的任务」查看全部
            </div>
          </section>

          <div class="flex flex-col gap-5">
            <section class="card overflow-hidden">
              <div class="card-header">
                <div>
                  <h3 class="card-title">待我审核</h3>
                  <p class="card-description">只有被授权的审核人可以处理。</p>
                </div>
                <span class="badge" :class="reviews.length ? 'badge-warning' : ''">{{
                  reviews.length
                }}</span>
              </div>
              <EmptyState
                v-if="reviews.length === 0"
                icon="inbox"
                title="没有待审核的成果"
                description="成员提交成果后，被授权的审核人会在这里看到。"
              />
              <ul v-else class="divide-y divide-line">
                <li v-for="review in reviews.slice(0, 5)" :key="review.submission_version_id">
                  <RouterLink
                    :to="reviewLink(review)"
                    class="group flex items-center gap-3 px-5 py-3 transition-colors hover:bg-surface-hover"
                  >
                    <div class="min-w-0 flex-1">
                      <p class="truncate text-body font-medium text-ink">{{ review.task_title }}</p>
                      <p class="mt-0.5 truncate text-meta text-ink-subtle">
                        {{ review.project_name }} · {{ review.author_name }} · v{{ review.version }}
                      </p>
                    </div>
                    <AppIcon
                      name="arrow-right"
                      :size="15"
                      class="shrink-0 text-ink-subtle transition-transform group-hover:translate-x-0.5"
                    />
                  </RouterLink>
                </li>
              </ul>
            </section>

            <section class="card">
              <div class="card-header">
                <div>
                  <h3 class="card-title">贡献与奖金</h3>
                  <p class="card-description">
                    两个独立流程，结果仅对获授权成员可见，所有核定保留审计记录。
                  </p>
                </div>
              </div>
              <div class="grid grid-cols-1 gap-2 p-3 sm:grid-cols-2 xl:grid-cols-1">
                <RouterLink
                  v-if="teamId"
                  :to="`/teams/${teamId}/contribution-results`"
                  class="group flex items-center gap-3 rounded-control border border-line px-3 py-2.5 transition-colors hover:border-line-strong hover:bg-surface-hover"
                >
                  <span class="icon-tile icon-tile-accent h-8 w-8 rounded-[9px]">
                    <AppIcon name="layers" :size="15" />
                  </span>
                  <span class="min-w-0 flex-1">
                    <span class="block text-caption font-medium text-ink">我的贡献结果</span>
                    <span class="block text-meta text-ink-subtle">查看正式核定与收件记录</span>
                  </span>
                  <AppIcon
                    name="arrow-right"
                    :size="14"
                    class="text-ink-subtle transition-transform group-hover:translate-x-0.5"
                  />
                </RouterLink>
                <RouterLink
                  v-if="teamId"
                  :to="`/teams/${teamId}/bonus-results`"
                  class="group flex items-center gap-3 rounded-control border border-line px-3 py-2.5 transition-colors hover:border-line-strong hover:bg-surface-hover"
                >
                  <span class="icon-tile h-8 w-8 rounded-[9px]">
                    <AppIcon name="award" :size="15" />
                  </span>
                  <span class="min-w-0 flex-1">
                    <span class="block text-caption font-medium text-ink">我的奖金结果</span>
                    <span class="block text-meta text-ink-subtle">查看已发布批次与模拟发放</span>
                  </span>
                  <AppIcon
                    name="arrow-right"
                    :size="14"
                    class="text-ink-subtle transition-transform group-hover:translate-x-0.5"
                  />
                </RouterLink>
              </div>
            </section>
          </div>
        </div>

        <div
          class="grid grid-cols-1 items-start gap-5 xl:grid-cols-[minmax(0,1.45fr)_minmax(0,1fr)]"
        >
          <section class="card overflow-hidden">
            <div class="card-header">
              <div>
                <h3 class="card-title">项目进展</h3>
                <p class="card-description">有效进度按叶子任务工作量汇总，取消任务不参与计算。</p>
              </div>
              <RouterLink v-if="teamId" :to="`/teams/${teamId}/projects`" class="btn btn-sm">
                全部项目
              </RouterLink>
            </div>

            <div v-if="statusTotal > 0" class="border-b border-line px-5 py-4">
              <div class="flex flex-wrap items-baseline justify-between gap-2">
                <p class="text-caption font-medium text-ink">任务状态分布</p>
                <p class="text-meta text-ink-subtle">共 {{ statusTotal }} 个任务</p>
              </div>
              <div class="segmented-bar mt-2.5" role="img" aria-label="任务状态分布">
                <span
                  v-for="segment in statusSegments"
                  :key="segment.key"
                  :class="segment.tone"
                  :style="{ width: segment.width }"
                />
              </div>
              <div class="mt-2.5 flex flex-wrap gap-x-4 gap-y-1.5 text-meta text-ink-muted">
                <span
                  v-for="segment in statusSegments"
                  :key="segment.key"
                  class="inline-flex items-center gap-1.5"
                >
                  <span class="h-1.5 w-1.5 rounded-full" :class="segment.tone" aria-hidden="true" />
                  {{ segment.label }} {{ segment.count }}
                </span>
              </div>
            </div>

            <EmptyState
              v-if="activeProjects.length === 0"
              icon="folder"
              title="还没有进行中的项目"
              description="创建第一个项目，然后拆分任务并分配给成员。"
            >
              <template #action>
                <button type="button" class="btn btn-primary btn-sm" @click="goCreateProject">
                  创建项目
                </button>
              </template>
            </EmptyState>
            <ul v-else class="divide-y divide-line">
              <li v-for="project in activeProjects.slice(0, 6)" :key="project.id">
                <RouterLink
                  :to="`/teams/${project.team_id}/projects/${project.id}`"
                  class="group flex flex-col gap-2 px-5 py-3.5 transition-colors hover:bg-surface-hover sm:flex-row sm:items-center sm:gap-5"
                >
                  <div class="min-w-0 sm:w-[38%]">
                    <p
                      class="truncate text-body font-medium text-ink transition-colors group-hover:text-accent-strong"
                    >
                      {{ project.name }}
                    </p>
                    <p class="mt-0.5 truncate text-meta text-ink-subtle">
                      负责人 {{ leadName(project) }} ·
                      {{ projectStat(project)?.task_count ?? 0 }} 个任务
                    </p>
                  </div>
                  <div class="flex flex-1 items-center gap-3">
                    <div class="progress-track flex-1">
                      <div
                        class="progress-bar"
                        :style="{ width: `${(projectStat(project)?.progress_bps ?? 0) / 100}%` }"
                      />
                    </div>
                    <span class="w-16 shrink-0 text-right text-caption font-medium text-ink">
                      {{ progressText(project) }}
                    </span>
                  </div>
                  <span class="hidden shrink-0 text-meta text-ink-subtle lg:block">
                    {{ projectStat(project)?.completed_leaves ?? 0 }}/{{
                      projectStat(project)?.leaf_count ?? 0
                    }}
                    叶子完成
                  </span>
                  <AppIcon
                    name="arrow-right"
                    :size="15"
                    class="hidden shrink-0 text-ink-subtle transition-transform group-hover:translate-x-0.5 sm:block"
                  />
                </RouterLink>
              </li>
            </ul>
          </section>

          <div class="flex flex-col gap-5">
            <section class="card overflow-hidden">
              <div class="card-header">
                <div>
                  <h3 class="card-title">最近任务动态</h3>
                  <p class="card-description">按任务更新时间汇总。</p>
                </div>
              </div>
              <EmptyState
                v-if="recentActivity.length === 0"
                icon="activity"
                title="暂无任务动态"
                description="任务创建或更新后，会在这里显示最近的变更。"
              />
              <ul v-else class="divide-y divide-line">
                <li v-for="item in recentActivity" :key="item.task.id">
                  <RouterLink
                    :to="activityLink(item)"
                    class="flex items-center gap-3 px-5 py-2.5 transition-colors hover:bg-surface-hover"
                  >
                    <span
                      class="icon-tile h-7 w-7 rounded-[8px]"
                      :class="item.task.status === 'completed' ? 'icon-tile-accent' : ''"
                    >
                      <AppIcon
                        :name="
                          item.task.status === 'completed'
                            ? 'check'
                            : item.task.status === 'awaiting_review'
                              ? 'inbox'
                              : 'activity'
                        "
                        :size="13"
                      />
                    </span>
                    <div class="min-w-0 flex-1">
                      <p class="truncate text-caption font-medium text-ink">
                        {{ item.task.title }}
                      </p>
                      <p class="truncate text-meta text-ink-subtle">
                        {{ item.project.name }} · {{ ownerName(item.task) }} ·
                        {{ taskStatusLabel[item.task.status] }}
                      </p>
                    </div>
                    <span class="shrink-0 text-meta text-ink-subtle">
                      {{ formatRelativeFromNow(item.task.updated_at) }}
                    </span>
                  </RouterLink>
                </li>
              </ul>
            </section>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>
