<template>
  <div class="page-container">
    <div class="content-wrapper animate-fade-in">
      <AppHeader :fixed="false">
        <template #left>
          <div class="page-title">
            <h1>素材库</h1>
            <span class="subtitle">统一管理工具和项目生成的图片、视频素材</span>
          </div>
        </template>
      </AppHeader>

      <div class="asset-toolbar">
        <el-tabs v-model="activeTab" class="asset-tabs" @tab-change="handleTabChange">
          <el-tab-pane label="图片素材" name="image" />
          <el-tab-pane label="视频素材" name="video" />
          <el-tab-pane label="音频素材" name="audio" />
        </el-tabs>
        <div class="asset-actions-bar">
          <el-select v-model="selectedScope" class="scope-select" @change="handleScopeChange">
            <el-option label="我的素材" value="personal" />
            <el-option
              v-for="membership in teamMemberships"
              :key="membership.team_id"
              :label="membership.team?.name || `团队 #${membership.team_id}`"
              :value="`team:${membership.team_id}`"
            />
          </el-select>
          <el-button v-if="activeTab !== 'audio'" type="primary" :icon="Upload" :loading="uploading" @click="openUploadPicker">
            上传{{ assetTypeLabelMap[activeTab] }}
          </el-button>
          <el-input v-model="query.keyword" placeholder="按名称搜索素材" clearable @change="loadItems" />
          <input
            ref="uploadInputRef"
            type="file"
            :accept="uploadAccept"
            class="hidden-file-input"
            @change="handleUploadAsset"
          />
        </div>
      </div>

      <div v-loading="loading" class="asset-grid">
        <el-empty v-if="!loading && items.length === 0" description="暂无素材" />
        <article v-for="item in items" v-else :key="item.id" class="asset-card">
          <div class="asset-preview" @click="openAsset(getAssetPreviewUrl(item))">
            <el-image
              v-if="item.type === 'image'"
              :src="getAssetPreviewUrl(item)"
              fit="cover"
              class="asset-image"
              :preview-src-list="[getAssetPreviewUrl(item)]"
              preview-teleported
            />
            <video v-else-if="item.type === 'video'" :src="getAssetPreviewUrl(item)" class="asset-video" controls preload="metadata" />
            <div v-else class="asset-audio-placeholder">音频素材</div>
          </div>
          <div class="asset-body">
            <div class="asset-top">
              <h3>{{ item.name }}</h3>
              <div class="asset-top-actions">
                <el-tag size="small" :type="assetTagMap[item.type]">
                  {{ assetTypeLabelMap[item.type] }}
                </el-tag>
                <el-button text class="favorite-btn" @click="toggleFavorite(item)">
                  <el-icon :class="{ 'is-favorite': item.is_favorite }">
                    <StarFilled v-if="item.is_favorite" />
                    <Star v-else />
                  </el-icon>
                </el-button>
              </div>
            </div>
            <div class="asset-meta">
              <span v-if="item.category">{{ item.category }}</span>
              <span>{{ formatTime(item.created_at) }}</span>
            </div>
            <div class="asset-actions">
              <el-button size="small" @click="openAsset(getAssetPreviewUrl(item))">查看</el-button>
              <el-button size="small" :icon="Edit" @click="openRenameDialog(item)">重命名</el-button>
              <el-button v-if="canShareToTeam(item)" size="small" type="primary" plain @click="openShareDialog(item)">加入团队</el-button>
              <el-button size="small" type="danger" plain @click="deleteItem(item.id)">删除</el-button>
            </div>
          </div>
        </article>
      </div>

      <div class="pagination">
        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.page_size"
          :total="total"
          :page-sizes="[12, 24, 48]"
          layout="total, sizes, prev, pager, next"
          @current-change="loadItems"
          @size-change="loadItems"
        />
      </div>

      <el-dialog v-model="renameDialogVisible" title="重命名素材" width="420px">
        <el-form label-position="top" @submit.prevent>
          <el-form-item label="素材名称">
            <el-input
              v-model="renameForm.name"
              maxlength="80"
              show-word-limit
              placeholder="请输入素材名称"
              @keyup.enter="submitRename"
            />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="renameDialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="renaming" @click="submitRename">保存</el-button>
        </template>
      </el-dialog>

      <el-dialog v-model="shareDialogVisible" title="添加到团队素材库" width="420px">
        <el-form label-position="top" @submit.prevent>
          <el-form-item label="目标团队">
            <el-select v-model="shareTargetTeamId" class="share-team-select" placeholder="请选择团队">
              <el-option
                v-for="membership in writableTeamMemberships"
                :key="membership.team_id"
                :label="membership.team?.name || `团队 #${membership.team_id}`"
                :value="membership.team_id"
              />
            </el-select>
          </el-form-item>
          <p v-if="sharingAsset" class="share-tip">
            将「{{ sharingAsset.name }}」复制到团队素材库，个人素材会继续保留。
          </p>
        </el-form>
        <template #footer>
          <el-button @click="shareDialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="sharingToTeam" @click="submitShareToTeam">确认添加</el-button>
        </template>
      </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Edit, Star, StarFilled, Upload } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { AppHeader } from '@/components/common'
import { assetAPI } from '@/api/asset'
import { uploadAPI } from '@/api/upload'
import { teamAPI, type TeamMember } from '@/api/team'
import type { Asset, AssetType } from '@/types/asset'
import { getImageUrl, getVideoUrl } from '@/utils/image'

const loading = ref(false)
const uploading = ref(false)
const renaming = ref(false)
const sharingToTeam = ref(false)
const items = ref<Asset[]>([])
const total = ref(0)
const activeTab = ref<AssetType>('image')
const uploadInputRef = ref<HTMLInputElement | null>(null)
const renameDialogVisible = ref(false)
const shareDialogVisible = ref(false)
const editingAsset = ref<Asset | null>(null)
const sharingAsset = ref<Asset | null>(null)
const selectedScope = ref('personal')
const teamMemberships = ref<TeamMember[]>([])
const shareTargetTeamId = ref<number>()
const selectedTeamId = computed(() => {
  if (!selectedScope.value.startsWith('team:')) return undefined
  const id = Number(selectedScope.value.slice(5))
  return Number.isFinite(id) ? id : undefined
})
const writableTeamMemberships = computed(() =>
  teamMemberships.value.filter((membership) => membership.role !== 'viewer')
)

const assetTypeLabelMap: Record<AssetType, string> = {
  image: '图片',
  video: '视频',
  audio: '音频'
}

const assetTagMap: Record<AssetType, 'info' | 'success' | 'warning'> = {
  image: 'info',
  video: 'success',
  audio: 'warning'
}

const query = reactive({
  page: 1,
  page_size: 12,
  keyword: ''
})

const renameForm = reactive({
  name: ''
})

const uploadAccept = computed(() => {
  if (activeTab.value === 'video') return 'video/mp4,video/webm,video/quicktime,video/x-msvideo,video/mpeg'
  return 'image/png,image/jpeg,image/webp,image/gif'
})

const loadItems = async () => {
  loading.value = true
  try {
    const res = await assetAPI.listAssets({
      page: query.page,
      page_size: query.page_size,
      type: activeTab.value,
      team_id: selectedTeamId.value,
      search: query.keyword || undefined
    })
    items.value = res.items || []
    total.value = res.pagination?.total || 0
  } catch (error: any) {
    ElMessage.error(error?.message || '加载素材库失败')
  } finally {
    loading.value = false
  }
}

const handleTabChange = () => {
  query.page = 1
  loadItems()
}

const handleScopeChange = () => {
  query.page = 1
  loadItems()
}

const getAssetPreviewUrl = (item: Asset) => {
  if (item.type === 'image') return getImageUrl(item) || item.url
  if (item.type === 'video') return getVideoUrl(item) || item.url
  return item.url
}

const openAsset = (url: string) => {
  window.open(url, '_blank')
}

const openUploadPicker = () => uploadInputRef.value?.click()

const handleUploadAsset = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  if (activeTab.value === 'audio') {
    ElMessage.warning('音频素材上传暂未开放')
    target.value = ''
    return
  }

  const expectedPrefix = activeTab.value === 'video' ? 'video/' : 'image/'
  if (!file.type.startsWith(expectedPrefix)) {
    ElMessage.warning(`只能上传${assetTypeLabelMap[activeTab.value]}文件`)
    target.value = ''
    return
  }

  uploading.value = true
  try {
    const uploaded = activeTab.value === 'video' ? await uploadAPI.uploadVideo(file) : await uploadAPI.uploadImage(file)
    await assetAPI.createAsset({
      name: file.name || uploaded.filename,
      type: activeTab.value,
      category: 'uploaded',
      team_id: selectedTeamId.value,
      url: uploaded.url,
      local_path: uploaded.local_path,
      file_size: uploaded.size,
      mime_type: file.type
    })
    ElMessage.success(`${assetTypeLabelMap[activeTab.value]}已上传到素材库`)
    query.page = 1
    await loadItems()
  } catch (error: any) {
    ElMessage.error(error?.message || `上传${assetTypeLabelMap[activeTab.value]}失败`)
  } finally {
    uploading.value = false
    target.value = ''
  }
}

const openRenameDialog = (item: Asset) => {
  editingAsset.value = item
  renameForm.name = item.name
  renameDialogVisible.value = true
}

const canShareToTeam = (item: Asset) =>
  selectedScope.value === 'personal' && !item.team_id && writableTeamMemberships.value.length > 0

const openShareDialog = (item: Asset) => {
  if (writableTeamMemberships.value.length === 0) {
    ElMessage.warning('暂无可写入的团队，请先创建或加入团队')
    return
  }
  sharingAsset.value = item
  shareTargetTeamId.value = writableTeamMemberships.value[0]?.team_id
  shareDialogVisible.value = true
}

const submitShareToTeam = async () => {
  const asset = sharingAsset.value
  if (!asset || !shareTargetTeamId.value) {
    ElMessage.warning('请选择目标团队')
    return
  }

  sharingToTeam.value = true
  try {
    await assetAPI.createAsset({
      team_id: shareTargetTeamId.value,
      name: asset.name,
      description: asset.description,
      type: asset.type,
      category: asset.category,
      url: asset.url,
      thumbnail_url: asset.thumbnail_url,
      local_path: asset.local_path,
      file_size: asset.file_size,
      mime_type: asset.mime_type,
      width: asset.width,
      height: asset.height,
      duration: asset.duration,
      format: asset.format
    })
    shareDialogVisible.value = false
    ElMessage.success('已添加到团队素材库')
  } catch (error: any) {
    ElMessage.error(error?.message || '添加到团队素材库失败')
  } finally {
    sharingToTeam.value = false
  }
}

const submitRename = async () => {
  const asset = editingAsset.value
  const name = renameForm.name.trim()
  if (!asset) return
  if (!name) {
    ElMessage.warning('请输入素材名称')
    return
  }

  renaming.value = true
  try {
    const updated = await assetAPI.updateAsset(asset.id, { name })
    asset.name = updated.name
    asset.updated_at = updated.updated_at
    renameDialogVisible.value = false
    ElMessage.success('素材名称已更新')
  } catch (error: any) {
    ElMessage.error(error?.message || '重命名失败')
  } finally {
    renaming.value = false
  }
}

const deleteItem = async (id: string) => {
  try {
    await ElMessageBox.confirm('确认删除该素材吗？', '提示', { type: 'warning' })
    await assetAPI.deleteAsset(id)
    ElMessage.success('删除成功')
    await loadItems()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error?.message || '删除失败')
    }
  }
}

const toggleFavorite = async (item: Asset) => {
  try {
    const next = !item.is_favorite
    await assetAPI.updateAsset(item.id, { is_favorite: next })
    item.is_favorite = next
    ElMessage.success(next ? '已加入收藏' : '已取消收藏')
  } catch (error: any) {
    ElMessage.error(error?.message || '更新收藏失败')
  }
}

const formatTime = (value?: string) => {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

const loadTeams = async () => {
  try {
    teamMemberships.value = await teamAPI.listTeams()
  } catch {
    teamMemberships.value = []
  }
}

onMounted(async () => {
  await loadTeams()
  await loadItems()
})
</script>

<style scoped>
.page-container {
  min-height: 100vh;
  background: var(--bg-primary);
}

.content-wrapper {
  width: 100%;
}

.page-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.page-title h1 {
  margin: 0;
  font-size: 1.25rem;
  font-weight: 700;
}

.subtitle {
  font-size: 0.8125rem;
  color: var(--text-muted);
}

.asset-toolbar {
  display: grid;
  grid-template-columns: minmax(240px, 360px) minmax(280px, 420px);
  justify-content: space-between;
  gap: 12px;
  padding: 12px;
}

.asset-tabs {
  padding: 0 12px;
  border: 1px solid var(--border-primary);
  border-radius: 14px;
  background: var(--bg-card);
}

.asset-actions-bar {
  display: flex;
  align-items: center;
  gap: 10px;
}

.asset-actions-bar :deep(.el-input) {
  min-width: 260px;
}

.scope-select {
  width: 180px;
}

.share-team-select {
  width: 100%;
}

.share-tip {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
  line-height: 1.6;
}

.hidden-file-input {
  display: none;
}

.asset-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 2px;
  align-items: stretch;
  padding: 0 12px 12px;
}

.asset-card {
  position: relative;
  overflow: hidden;
  border: 0;
  border-radius: 8px;
  background: #07111f;
  cursor: pointer;
  transition: transform 0.18s ease, filter 0.18s ease;
}

.asset-card:hover {
  transform: translateY(-1px);
  filter: saturate(1.04);
}

.asset-preview {
  position: relative;
  aspect-ratio: 16 / 9;
  background: #07111f;
  cursor: pointer;
}

.asset-image,
.asset-video {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.asset-audio-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
  font-size: 14px;
}

.asset-body {
  position: absolute;
  inset: auto 0 0;
  z-index: 2;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 42px 12px 12px;
  background: linear-gradient(180deg, transparent 0%, rgba(3, 7, 18, 0.78) 42%, rgba(3, 7, 18, 0.94) 100%);
  color: #fff;
  opacity: 0;
  transform: translateY(10px);
  transition: opacity 0.18s ease, transform 0.18s ease;
  pointer-events: none;
}

.asset-card:hover .asset-body,
.asset-card:focus-within .asset-body {
  opacity: 1;
  transform: translateY(0);
  pointer-events: auto;
}

.asset-top,
.asset-meta,
.asset-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.asset-top h3 {
  margin: 0;
  max-width: 70%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #fff;
  font-size: 14px;
  font-weight: 700;
}

.asset-top-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.favorite-btn {
  padding: 0;
}

.favorite-btn :deep(.el-icon) {
  font-size: 18px;
}

.favorite-btn :deep(.el-icon.is-favorite) {
  color: #f59e0b;
}

.asset-meta {
  font-size: 12px;
  color: rgba(226, 232, 240, 0.86);
}

.asset-actions {
  justify-content: flex-start;
}

.asset-actions :deep(.el-button) {
  min-height: 28px;
  margin-left: 0;
  border-color: rgba(255, 255, 255, 0.18);
  background: rgba(255, 255, 255, 0.9);
  color: #0f172a;
}

.asset-actions :deep(.el-button--danger) {
  border-color: rgba(239, 68, 68, 0.22);
  background: rgba(239, 68, 68, 0.92);
  color: #fff;
}

.pagination {
  padding: 12px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 1280px) {
  .asset-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .asset-toolbar {
    grid-template-columns: 1fr;
  }

  .asset-grid {
    grid-template-columns: 1fr;
  }
}
</style>
