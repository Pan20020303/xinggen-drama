<template>
  <div class="team-page">
    <header class="team-hero">
      <div>
        <p class="eyebrow">Team Workspace</p>
        <h1>团队协作空间</h1>
        <p class="subtitle">邀请成员加入团队，共享素材，并追踪团队的模型调用与制作产出。</p>
      </div>
      <el-button type="primary" size="large" @click="createDialogVisible = true">创建团队</el-button>
    </header>

    <section v-if="pendingInviteCode" class="invite-card">
      <div>
        <strong>检测到邀请链接</strong>
        <p>邀请码：{{ pendingInviteCode }}</p>
      </div>
      <el-button type="success" :loading="joining" @click="joinTeam">加入团队</el-button>
    </section>

    <main class="team-layout">
      <aside class="team-list-card">
        <div class="section-title">
          <span>我的团队</span>
          <small>{{ memberships.length }}</small>
        </div>
        <el-empty v-if="!loading && memberships.length === 0" description="还没有团队" />
        <button
          v-for="membership in memberships"
          :key="membership.id"
          class="team-list-item"
          :class="{ active: selectedTeamId === membership.team_id }"
          type="button"
          @click="selectTeam(membership.team_id)"
        >
          <span class="avatar">{{ membership.team?.name?.slice(0, 1) || 'T' }}</span>
          <span class="meta">
            <strong>{{ membership.team?.name || '未命名团队' }}</strong>
            <small>{{ roleLabel(membership.role) }}</small>
          </span>
        </button>
      </aside>

      <section class="team-detail-card">
        <template v-if="selectedTeam">
          <div class="detail-header">
            <div>
              <p class="eyebrow">Current Team</p>
              <h2>{{ selectedTeam.name }}</h2>
              <p>团队所有者：{{ selectedTeam.owner?.email || `用户 #${selectedTeam.owner_id}` }}</p>
            </div>
            <el-button class="invite-action-btn" type="primary" :disabled="!canManageSelectedTeam" @click="createInvite">
              生成邀请链接
            </el-button>
          </div>

          <div v-if="latestInviteLink" class="link-box">
            <span>{{ latestInviteLink }}</span>
            <el-button text type="primary" @click="copyInviteLink">复制</el-button>
          </div>

          <div class="summary-grid">
            <div class="summary-card">
              <span>今日调用</span>
              <strong>{{ formatNumber(analyticsSummary?.today_calls) }}</strong>
            </div>
            <div class="summary-card">
              <span>团队成员</span>
              <strong>{{ formatNumber(memberAnalytics.length) }}</strong>
            </div>
            <div class="summary-card">
              <span>本月消耗</span>
              <strong>{{ formatNumber(analyticsSummary?.month_credits) }} 积分</strong>
            </div>
            <div class="summary-card">
              <span>成员素材</span>
              <strong>{{ formatNumber(analyticsSummary?.asset_count) }}</strong>
            </div>
          </div>

          <el-tabs v-model="activeTab" class="team-tabs">
            <el-tab-pane label="成员用量" name="members">
              <el-table :data="pagedMemberAnalytics" v-loading="membersLoading" class="member-table">
                <el-table-column label="成员" min-width="240">
                  <template #default="{ row }">
                    <button class="member-cell member-cell-button" type="button" @click="openMemberAssets(row)">
                      <span class="member-avatar">{{ memberInitial(row.member) }}</span>
                      <span>
                        <strong>{{ row.member.user?.email || `用户 #${row.member.user_id}` }}</strong>
                        <small>点击头像查看模型消耗与素材</small>
                      </span>
                    </button>
                  </template>
                </el-table-column>
                <el-table-column label="角色" width="160">
                  <template #default="{ row }">
                    <el-select
                      v-if="canEditMember(row.member)"
                      :model-value="row.member.role"
                      size="small"
                      @change="(role) => handleRoleChange(row.member, role)"
                    >
                      <el-option label="管理员" value="admin" />
                      <el-option label="成员" value="member" />
                      <el-option label="只读" value="viewer" />
                    </el-select>
                    <el-tag v-else>{{ roleLabel(row.member.role) }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="today_calls" label="今日调用" width="110" />
                <el-table-column prop="month_calls" label="本月调用" width="110" />
                <el-table-column label="模型用量" width="130">
                  <template #default="{ row }">
                    <button class="usage-pill" type="button" @click="openMemberAssets(row)">
                      {{ formatNumber(row.model_usage?.length) }} 个模型
                    </button>
                  </template>
                </el-table-column>
                <el-table-column label="本月积分" width="110">
                  <template #default="{ row }">{{ formatNumber(row.month_credits) }}</template>
                </el-table-column>
                <el-table-column prop="asset_count" label="素材数" width="90" />
                <el-table-column label="最近模型" min-width="160">
                  <template #default="{ row }">{{ row.recent_model || '暂无' }}</template>
                </el-table-column>
                <el-table-column label="最后活跃" width="170">
                  <template #default="{ row }">{{ formatDate(row.last_active_at) }}</template>
                </el-table-column>
                <el-table-column label="操作" width="100">
                  <template #default="{ row }">
                    <el-button
                      text
                      type="danger"
                      :disabled="!canRemoveMember(row.member)"
                      @click="removeMember(row.member)"
                    >
                      移除
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
              <div class="pagination-row member-pagination-row">
                <el-pagination
                  v-model:current-page="memberPagination.page"
                  v-model:page-size="memberPagination.page_size"
                  :total="memberAnalytics.length"
                  :page-sizes="[5, 10, 20, 50]"
                  layout="total, sizes, prev, pager, next"
                />
              </div>
            </el-tab-pane>

            <el-tab-pane label="调用记录" name="usage">
              <div class="usage-toolbar">
                <el-select v-model="usageFilters.member_id" clearable placeholder="全部成员" style="width: 220px" @change="loadUsageLogs">
                  <el-option
                    v-for="row in memberAnalytics"
                    :key="row.member.id"
                    :label="row.member.user?.email || `用户 #${row.member.user_id}`"
                    :value="row.member.id"
                  />
                </el-select>
                <el-select v-model="usageFilters.service_type" clearable placeholder="全部类型" style="width: 150px" @change="loadUsageLogs">
                  <el-option label="图片" value="image" />
                  <el-option label="视频" value="video" />
                  <el-option label="文本" value="text" />
                </el-select>
                <el-button :loading="usageLoading" @click="loadUsageLogs">刷新</el-button>
              </div>
              <el-table :data="usageLogs" v-loading="usageLoading">
                <el-table-column label="时间" width="170">
                  <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
                </el-table-column>
                <el-table-column label="成员" min-width="210">
                  <template #default="{ row }">{{ row.user?.email || `用户 #${row.user_id}` }}</template>
                </el-table-column>
                <el-table-column label="类型" width="90">
                  <template #default="{ row }">
                    <el-tag :type="resourceTagType(row.resource_type)">{{ resourceLabel(row.resource_type) }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="模型" min-width="180">
                  <template #default="{ row }">{{ row.model || '-' }}</template>
                </el-table-column>
                <el-table-column label="Token" width="110">
                  <template #default="{ row }">{{ formatNumber(row.tokens) }}</template>
                </el-table-column>
                <el-table-column label="积分" width="90">
                  <template #default="{ row }">{{ formatNumber(row.credits) }}</template>
                </el-table-column>
                <el-table-column label="状态" width="110">
                  <template #default="{ row }">{{ statusLabel(row.status) }}</template>
                </el-table-column>
                <el-table-column label="提示词/说明" min-width="280">
                  <template #default="{ row }">
                    <span class="prompt-preview">{{ row.prompt || '-' }}</span>
                  </template>
                </el-table-column>
              </el-table>
              <div class="pagination-row">
                <el-pagination
                  layout="total, prev, pager, next"
                  :total="usagePagination.total"
                  :page-size="usagePagination.page_size"
                  :current-page="usagePagination.page"
                  @current-change="handleUsagePageChange"
                />
              </div>
            </el-tab-pane>
          </el-tabs>
        </template>
        <el-empty v-else description="选择或创建一个团队开始协作" />
      </section>
    </main>

    <el-dialog v-model="createDialogVisible" title="创建团队" width="420px">
      <el-form label-position="top" @submit.prevent>
        <el-form-item label="团队名称" :error="createNameError">
          <el-input
            v-model="createForm.name"
            placeholder="例如：星星短剧工作室"
            maxlength="40"
            show-word-limit
            @input="createNameError = ''"
            @keyup.enter="createTeam"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createDialogVisible = false">取消</el-button>
        <el-button type="primary" :disabled="!canSubmitCreateTeam" :loading="creating" @click="createTeam">创建</el-button>
      </template>
    </el-dialog>

    <el-drawer v-model="assetDrawerVisible" :title="assetDrawerTitle" size="640px">
      <section class="member-detail-section">
        <div class="drawer-section-title">
          <strong>本月模型消耗</strong>
          <span>按成员、模型单独汇总</span>
        </div>
        <el-empty
          v-if="!selectedAssetMember?.model_usage?.length"
          description="这个成员本月暂无模型消耗"
        />
        <el-table v-else :data="selectedAssetMember?.model_usage || []" size="small">
          <el-table-column label="模型" min-width="190">
            <template #default="{ row }">
              <div class="model-cell">
                <strong>{{ row.model || 'unknown' }}</strong>
                <span>{{ resourceLabel(row.service_type) }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="调用" width="80">
            <template #default="{ row }">{{ formatNumber(row.calls) }}</template>
          </el-table-column>
          <el-table-column label="Token" width="110">
            <template #default="{ row }">{{ formatNumber(row.tokens) }}</template>
          </el-table-column>
          <el-table-column label="积分" width="90">
            <template #default="{ row }">{{ formatNumber(row.credits) }}</template>
          </el-table-column>
        </el-table>
      </section>

      <section class="member-detail-section">
        <div class="drawer-section-title">
          <strong>成员素材</strong>
          <span>点击头像进入查看</span>
        </div>
        <el-skeleton v-if="assetLoading" :rows="5" animated />
        <el-empty v-else-if="memberAssets.length === 0" description="这个成员还没有素材" />
        <div v-else class="asset-grid">
          <article v-for="asset in memberAssets" :key="asset.id" class="asset-card">
            <img v-if="asset.type === 'image'" :src="assetPreview(asset)" :alt="asset.name" />
            <video v-else-if="asset.type === 'video'" :src="asset.url" :poster="asset.thumbnail_url" controls />
            <div v-else class="audio-card">音频素材</div>
            <div class="asset-meta">
              <strong>{{ asset.name }}</strong>
              <span>{{ asset.type }} · {{ formatDate(asset.created_at) }}</span>
            </div>
          </article>
        </div>
      </section>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  teamAPI,
  type Team,
  type TeamMember,
  type TeamMemberAnalytics,
  type TeamRole,
  type TeamUsageLog,
  type TeamUsageSummary
} from '../../api/team'
import type { Asset } from '../../types/asset'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const membersLoading = ref(false)
const usageLoading = ref(false)
const assetLoading = ref(false)
const creating = ref(false)
const joining = ref(false)
const createDialogVisible = ref(false)
const assetDrawerVisible = ref(false)
const activeTab = ref('members')
const memberships = ref<TeamMember[]>([])
const members = ref<TeamMember[]>([])
const memberAnalytics = ref<TeamMemberAnalytics[]>([])
const usageLogs = ref<TeamUsageLog[]>([])
const memberAssets = ref<Asset[]>([])
const analyticsSummary = ref<TeamUsageSummary>()
const selectedTeamId = ref<number>()
const selectedTeam = ref<Team>()
const selectedAssetMember = ref<TeamMemberAnalytics>()
const latestInviteLink = ref('')
const createNameError = ref('')
const pendingInviteCode = computed(() => {
  const code = route.query.code
  return typeof code === 'string' ? code : ''
})
const createForm = reactive({ name: '' })
const usageFilters = reactive<{ member_id?: number; service_type?: string }>({})
const memberPagination = reactive({ page: 1, page_size: 10 })
const usagePagination = reactive({ page: 1, page_size: 20, total: 0 })
const LAN_INVITE_HOST = '192.168.110.246'
const canSubmitCreateTeam = computed(() => createForm.name.trim().length > 0 && !creating.value)
const assetDrawerTitle = computed(() => {
  const email = selectedAssetMember.value?.member.user?.email || '成员'
  return `${email} 的用量与素材`
})

const selectedMembership = computed(() => memberships.value.find((item) => item.team_id === selectedTeamId.value))
const canManageSelectedTeam = computed(() => {
  const role = selectedMembership.value?.role
  return role === 'owner' || role === 'admin'
})
const pagedMemberAnalytics = computed(() => {
  const start = (memberPagination.page - 1) * memberPagination.page_size
  return memberAnalytics.value.slice(start, start + memberPagination.page_size)
})

onMounted(loadTeams)

async function loadTeams() {
  loading.value = true
  try {
    memberships.value = await teamAPI.listTeams()
    if (!selectedTeamId.value && memberships.value.length > 0) {
      await selectTeam(memberships.value[0].team_id)
    }
  } finally {
    loading.value = false
  }
}

async function selectTeam(teamId: number) {
  selectedTeamId.value = teamId
  latestInviteLink.value = ''
  membersLoading.value = true
  try {
    const [team, teamMembers, summary, analytics] = await Promise.all([
      teamAPI.getTeam(teamId),
      teamAPI.listMembers(teamId),
      teamAPI.getAnalyticsSummary(teamId),
      teamAPI.getMemberAnalytics(teamId)
    ])
    selectedTeam.value = team
    members.value = teamMembers
    analyticsSummary.value = summary
    memberAnalytics.value = analytics
    memberPagination.page = 1
    usagePagination.page = 1
    await loadUsageLogs()
  } finally {
    membersLoading.value = false
  }
}

async function loadUsageLogs() {
  if (!selectedTeamId.value) return
  usageLoading.value = true
  try {
    const result = await teamAPI.listUsageLogs(selectedTeamId.value, {
      member_id: usageFilters.member_id,
      service_type: usageFilters.service_type,
      page: usagePagination.page,
      page_size: usagePagination.page_size
    })
    usageLogs.value = result.items
    usagePagination.total = result.pagination.total
    usagePagination.page = result.pagination.page
    usagePagination.page_size = result.pagination.page_size
  } finally {
    usageLoading.value = false
  }
}

async function createTeam() {
  const name = createForm.name.trim()
  if (!name) {
    createNameError.value = '请输入团队名称'
    return
  }

  creating.value = true
  try {
    const team = await teamAPI.createTeam({ name })
    ElMessage.success('团队创建成功')
    createDialogVisible.value = false
    createForm.name = ''
    await loadTeams()
    await selectTeam(team.id)
  } catch (error: any) {
    ElMessage.error(error?.message || '创建团队失败')
  } finally {
    creating.value = false
  }
}

async function createInvite() {
  if (!selectedTeamId.value) return
  const invite = await teamAPI.createInvite(selectedTeamId.value, {
    role: 'member',
    expire_days: 7
  })
  latestInviteLink.value = `${getInviteOrigin()}/teams?code=${invite.code}`
  ElMessage.success('邀请链接已生成')
}

function getInviteOrigin() {
  const { protocol, hostname, port, origin } = window.location
  if (hostname === 'localhost' || hostname === '127.0.0.1') {
    return `${protocol}//${LAN_INVITE_HOST}${port ? `:${port}` : ''}`
  }
  return origin
}

async function joinTeam() {
  if (!pendingInviteCode.value) return
  joining.value = true
  try {
    const membership = await teamAPI.joinByInvite(pendingInviteCode.value)
    ElMessage.success('已加入团队')
    await router.replace('/teams')
    await loadTeams()
    await selectTeam(membership.team_id)
  } finally {
    joining.value = false
  }
}

async function updateMemberRole(member: TeamMember, role: TeamRole) {
  if (!selectedTeamId.value || member.role === role) return
  await teamAPI.updateMemberRole(selectedTeamId.value, member.id, role)
  ElMessage.success('角色已更新')
  await selectTeam(selectedTeamId.value)
}

function handleRoleChange(member: TeamMember, role: string) {
  updateMemberRole(member, role as TeamRole)
}

async function removeMember(member: TeamMember) {
  if (!selectedTeamId.value) return
  await ElMessageBox.confirm('确定要移除这个成员吗？', '移除成员', { type: 'warning' })
  await teamAPI.removeMember(selectedTeamId.value, member.id)
  ElMessage.success('成员已移除')
  await selectTeam(selectedTeamId.value)
}

async function openMemberAssets(row: TeamMemberAnalytics) {
  if (!selectedTeamId.value) return
  selectedAssetMember.value = row
  assetDrawerVisible.value = true
  assetLoading.value = true
  try {
    const result = await teamAPI.listMemberAssets(selectedTeamId.value, row.member.id, { page: 1, page_size: 80 })
    memberAssets.value = result.items
  } finally {
    assetLoading.value = false
  }
}

function handleUsagePageChange(page: number) {
  usagePagination.page = page
  loadUsageLogs()
}

function canEditMember(member: TeamMember) {
  if (!canManageSelectedTeam.value || member.role === 'owner') return false
  const currentRole = selectedMembership.value?.role
  return currentRole === 'owner' || member.role !== 'admin'
}

function canRemoveMember(member: TeamMember) {
  if (member.role === 'owner') return false
  return canEditMember(member) || member.id === selectedMembership.value?.id
}

async function copyInviteLink() {
  await navigator.clipboard.writeText(latestInviteLink.value)
  ElMessage.success('邀请链接已复制')
}

function roleLabel(role: TeamRole) {
  return {
    owner: '所有者',
    admin: '管理员',
    member: '成员',
    viewer: '只读'
  }[role]
}

function resourceLabel(type: string) {
  return {
    image: '图片',
    video: '视频',
    text: '文本'
  }[type] || type
}

function resourceTagType(type: string) {
  if (type === 'video') return 'success'
  if (type === 'text') return 'warning'
  return 'primary'
}

function statusLabel(status?: string) {
  return {
    pending: '等待中',
    processing: '生成中',
    completed: '成功',
    failed: '失败'
  }[status || ''] || status || '-'
}

function memberInitial(member: TeamMember) {
  return member.user?.email?.slice(0, 1).toUpperCase() || 'U'
}

function assetPreview(asset: Asset) {
  return asset.thumbnail_url || asset.url
}

function formatNumber(value?: number | null) {
  return Number(value || 0).toLocaleString()
}

function formatDate(value?: string) {
  if (!value) return '暂无'
  return new Date(value).toLocaleString()
}
</script>

<style scoped>
.team-page {
  min-height: 100vh;
  padding: 28px 32px 48px 112px;
  background:
    radial-gradient(circle at 14% 10%, rgba(14, 165, 233, 0.14), transparent 28%),
    linear-gradient(135deg, #f8fbff 0%, #f3f7fb 48%, #eef6ff 100%);
}

.team-hero,
.invite-card,
.team-list-card,
.team-detail-card {
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.86);
  box-shadow: 0 18px 50px rgba(15, 23, 42, 0.06);
  backdrop-filter: blur(20px);
}

.team-hero {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 28px 32px;
  margin-bottom: 18px;
}

.eyebrow {
  margin: 0 0 6px;
  color: #0ea5e9;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

h1,
h2,
h3,
p {
  margin: 0;
}

h1 {
  color: #0f172a;
  font-size: 32px;
}

.subtitle {
  margin-top: 8px;
  color: #64748b;
}

.invite-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  margin-bottom: 18px;
}

.invite-card p {
  margin-top: 4px;
  color: #64748b;
}

.team-layout {
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  gap: 20px;
}

.team-list-card,
.team-detail-card {
  padding: 20px;
}

.section-title,
.detail-header,
.usage-toolbar,
.pagination-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.section-title {
  margin-bottom: 16px;
  font-weight: 800;
}

.team-list-item {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid transparent;
  border-radius: 16px;
  background: transparent;
  text-align: left;
  cursor: pointer;
}

.team-list-item:hover,
.team-list-item.active {
  border-color: rgba(14, 165, 233, 0.24);
  background: rgba(14, 165, 233, 0.08);
}

.avatar,
.member-avatar {
  width: 38px;
  height: 38px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  border-radius: 14px;
  background: linear-gradient(135deg, #0ea5e9, #2563eb);
  color: #fff;
  font-weight: 800;
}

.meta,
.member-cell span,
.asset-meta {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.meta small,
.detail-header p,
.member-cell small,
.asset-meta span {
  color: #64748b;
}

.link-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin: 18px 0;
  padding: 12px 14px;
  border-radius: 14px;
  background: #eff6ff;
  color: #1d4ed8;
  word-break: break-all;
}

.invite-action-btn {
  min-width: 128px;
  height: 36px;
  border: 0;
  border-radius: 10px;
  background: linear-gradient(135deg, #0ea5e9, #0284c7);
  color: #fff;
  font-weight: 800;
  letter-spacing: 0.01em;
  box-shadow: 0 10px 24px rgba(14, 165, 233, 0.24);
}

.invite-action-btn:hover {
  background: linear-gradient(135deg, #0284c7, #0369a1);
  color: #fff;
}

.invite-action-btn.is-disabled,
.invite-action-btn.is-disabled:hover {
  background: #dbeafe;
  color: #2563eb;
  box-shadow: none;
  opacity: 0.95;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin: 18px 0 8px;
}

.summary-card {
  padding: 16px;
  border: 1px solid rgba(14, 165, 233, 0.14);
  border-radius: 18px;
  background: linear-gradient(135deg, #ffffff, #f0f9ff);
}

.summary-card span {
  color: #64748b;
  font-size: 13px;
}

.summary-card strong {
  display: block;
  margin-top: 8px;
  color: #0f172a;
  font-size: 24px;
}

.team-tabs {
  margin-top: 14px;
}

.member-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.member-cell-button {
  width: 100%;
  border: 0;
  background: transparent;
  text-align: left;
  cursor: pointer;
}

.member-cell-button:hover strong {
  color: #0ea5e9;
}

.usage-pill {
  padding: 5px 10px;
  border: 1px solid rgba(14, 165, 233, 0.22);
  border-radius: 999px;
  background: rgba(14, 165, 233, 0.08);
  color: #0284c7;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
}

.usage-pill:hover {
  border-color: rgba(14, 165, 233, 0.45);
  background: rgba(14, 165, 233, 0.14);
}

.usage-toolbar {
  justify-content: flex-start;
  margin-bottom: 14px;
}

.prompt-preview {
  display: inline-block;
  max-width: 520px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pagination-row {
  justify-content: flex-end;
  margin-top: 14px;
}

.member-pagination-row {
  padding-top: 12px;
  border-top: 1px solid rgba(148, 163, 184, 0.16);
}

.asset-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.member-detail-section {
  margin-bottom: 24px;
}

.drawer-section-title {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.drawer-section-title strong {
  color: #0f172a;
  font-size: 16px;
}

.drawer-section-title span,
.model-cell span {
  color: #64748b;
  font-size: 12px;
}

.model-cell {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.asset-card {
  overflow: hidden;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 18px;
  background: #fff;
}

.asset-card img,
.asset-card video,
.audio-card {
  width: 100%;
  height: 150px;
  display: block;
  object-fit: cover;
  background: #eef2f7;
}

.audio-card {
  display: flex;
  align-items: center;
  justify-content: center;
  color: #64748b;
}

.asset-meta {
  padding: 10px 12px 12px;
}

@media (max-width: 1100px) {
  .summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 960px) {
  .team-page {
    padding: 20px;
  }

  .team-hero,
  .team-layout {
    display: block;
  }

  .team-list-card {
    margin-bottom: 16px;
  }
}
</style>
