<template>
  <div class="team-page">
    <header class="team-hero">
      <div>
        <p class="eyebrow">Team Workspace</p>
        <h1>团队协作空间</h1>
        <p class="subtitle">邀请成员加入团队，共享素材与项目制作上下文。</p>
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
            <el-button type="primary" plain :disabled="!canManageSelectedTeam" @click="createInvite">
              生成邀请链接
            </el-button>
          </div>

          <div v-if="latestInviteLink" class="link-box">
            <span>{{ latestInviteLink }}</span>
            <el-button text type="primary" @click="copyInviteLink">复制</el-button>
          </div>

          <div class="member-toolbar">
            <h3>团队成员</h3>
            <el-tag>{{ members.length }} 人</el-tag>
          </div>

          <el-table :data="members" v-loading="membersLoading" class="member-table">
            <el-table-column label="成员">
              <template #default="{ row }">
                <div class="member-cell">
                  <span class="member-avatar">{{ row.user?.email?.slice(0, 1).toUpperCase() || 'U' }}</span>
                  <span>{{ row.user?.email || `用户 #${row.user_id}` }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="角色" width="180">
              <template #default="{ row }">
                <el-select
                  v-if="canEditMember(row)"
                  :model-value="row.role"
                  size="small"
                  @change="(role) => handleRoleChange(row, role)"
                >
                  <el-option label="管理员" value="admin" />
                  <el-option label="成员" value="member" />
                  <el-option label="只读" value="viewer" />
                </el-select>
                <el-tag v-else>{{ roleLabel(row.role) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="加入时间" width="180">
              <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button
                  text
                  type="danger"
                  :disabled="!canRemoveMember(row)"
                  @click="removeMember(row)"
                >
                  移除
                </el-button>
              </template>
            </el-table-column>
          </el-table>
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
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { teamAPI, type Team, type TeamMember, type TeamRole } from '../../api/team'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const membersLoading = ref(false)
const creating = ref(false)
const joining = ref(false)
const createDialogVisible = ref(false)
const memberships = ref<TeamMember[]>([])
const members = ref<TeamMember[]>([])
const selectedTeamId = ref<number>()
const selectedTeam = ref<Team>()
const latestInviteLink = ref('')
const createNameError = ref('')
const pendingInviteCode = computed(() => {
  const code = route.query.code
  return typeof code === 'string' ? code : ''
})
const createForm = reactive({ name: '' })
const LAN_INVITE_HOST = '192.168.110.246'
const canSubmitCreateTeam = computed(() => createForm.name.trim().length > 0 && !creating.value)

const selectedMembership = computed(() => memberships.value.find((item) => item.team_id === selectedTeamId.value))
const canManageSelectedTeam = computed(() => {
  const role = selectedMembership.value?.role
  return role === 'owner' || role === 'admin'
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
    const [team, teamMembers] = await Promise.all([
      teamAPI.getTeam(teamId),
      teamAPI.listMembers(teamId)
    ])
    selectedTeam.value = team
    members.value = teamMembers
  } finally {
    membersLoading.value = false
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

function formatDate(value: string) {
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
  background: rgba(255, 255, 255, 0.82);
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
  grid-template-columns: 320px minmax(0, 1fr);
  gap: 20px;
}

.team-list-card,
.team-detail-card {
  padding: 20px;
}

.section-title,
.member-toolbar,
.detail-header {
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
  border-radius: 14px;
  background: linear-gradient(135deg, #0ea5e9, #2563eb);
  color: #fff;
  font-weight: 800;
}

.meta {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.meta small,
.detail-header p {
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

.member-toolbar {
  margin: 22px 0 12px;
}

.member-cell {
  display: flex;
  align-items: center;
  gap: 10px;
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
