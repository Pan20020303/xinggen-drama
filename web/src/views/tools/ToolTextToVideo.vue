<template>
  <div class="page-container">
    <div class="content-wrapper animate-fade-in">
      <AppHeader :fixed="false">
        <template #left>
          <div class="tool-header-left">
            <el-button text class="back-btn" @click="router.push('/tools')">
              <el-icon><ArrowLeft /></el-icon>
              <span>返回工具箱</span>
            </el-button>
            <div class="page-title">
              <h1>视频生成</h1>
              <span class="subtitle">支持文生视频和图生视频，右侧素材面板与图片工具共用</span>
            </div>
          </div>
        </template>
      </AppHeader>

      <div class="creative-workspace-shell">
        <section class="workspace-hero">
          <div>
            <p class="eyebrow">AI CREATIVE WORKSPACE</p>
            <h2>视频创作工作台</h2>
            <span>把参考图、参考视频、提示词和团队素材放在同一个创作流里。</span>
          </div>
          <div class="workspace-metrics">
            <div class="metric-card">
              <strong>{{ currentModelConfig.maxReferenceImages }}</strong>
              <span>参考素材上限</span>
            </div>
            <div class="metric-card">
              <strong>{{ estimatedCredits }}</strong>
              <span>预计积分</span>
            </div>
            <div class="metric-card">
              <strong>{{ displayVideoItems.length }}</strong>
              <span>当前画布</span>
            </div>
          </div>
        </section>

      <div class="tool-layout">
        <el-card class="tool-form-card" shadow="never">
          <div class="mode-switch">
            <button
              type="button"
              class="mode-button"
              :class="{ 'is-active': generationMode === 'text' }"
              :disabled="!currentModelConfig.supportsText"
              @click="changeGenerationMode('text')"
            >
              文生视频
            </button>
            <button
              type="button"
              class="mode-button"
              :class="{ 'is-active': generationMode === 'image' }"
              :disabled="!currentModelConfig.supportsImageReference"
              @click="changeGenerationMode('image')"
            >
              图生视频
            </button>
          </div>

          <el-form label-position="top" @submit.prevent>
            <el-form-item
              v-if="generationMode === 'image' && currentModelConfig.supportsImageReference"
              label="参考图"
              required
            >
              <div class="compact-reference-panel">
                <div class="reference-panel-header">
                  <span class="reference-tip">{{ referenceSupportText }}</span>
                  <span class="reference-count">{{ filledReferenceCount }}/{{ currentModelConfig.maxReferenceImages }}</span>
                </div>
                <div class="reference-slot-row">
                  <button
                    v-for="(slot, index) in referenceSlots"
                    :key="`slot-${index}`"
                    type="button"
                    class="reference-slot"
                    :class="{ 'is-active': activeReferenceSlot === index, 'has-image': !!slot }"
                    @click="handleReferenceSlotClick(index)"
                  >
                    <video
                      v-if="slot?.mediaType === 'video'"
                      :src="slot.previewUrl"
                      class="reference-slot-image"
                      muted
                      preload="metadata"
                    />
                    <img v-else-if="slot" :src="slot.previewUrl" class="reference-slot-image" />
                    <div v-else class="reference-slot-placeholder">
                      <el-icon><Plus /></el-icon>
                    </div>
                    <span v-if="slot" class="reference-slot-tag" :title="slot.name">
                      {{ slot.mediaType === 'video' ? '参考视频' : '参考图' }} {{ index + 1 }}
                    </span>
                    <button
                      v-if="slot"
                      type="button"
                      class="reference-slot-remove"
                      @click.stop="removeReferenceAt(index)"
                    >
                      <el-icon><Close /></el-icon>
                    </button>
                  </button>
                </div>
                <div class="compact-reference-actions">
                  <el-button :loading="uploadingReference" @click="openReferencePicker">
                    {{ isCurrentModelReferenceToVideo ? '上传图片/视频' : '上传图片' }}
                  </el-button>
                  <el-button @click="showReferenceDialog = true">从素材库选择</el-button>
                  <el-button v-if="filledReferenceCount > 0" text type="danger" @click="clearAllReferences">
                    清空参考图
                  </el-button>
                </div>
                <input
                  ref="referenceInputRef"
                  type="file"
                  :accept="referenceUploadAccept"
                  class="hidden-file-input"
                  @change="handleReferenceFileChange"
                />
              </div>
            </el-form-item>

            <el-form-item label="提示词" required>
              <div class="prompt-toolbar">
                <div v-if="showPromptTemplates" class="prompt-chip-list">
                  <el-button
                    v-for="chip in promptChips"
                    :key="chip.key"
                    text
                    class="prompt-chip"
                    @click="applyPromptChip(chip.key)"
                  >
                    {{ chip.label }}
                  </el-button>
                </div>
                <div v-else class="prompt-mode-hint">图生视频不显示模板，建议先选择参考图后再优化提示词</div>
                <div class="prompt-toolbar-actions">
                  <el-button v-if="showPromptTemplates" circle class="dice-btn" @click="applyRandomPrompt">
                    <el-icon><Refresh /></el-icon>
                  </el-button>
                  <el-button v-else :icon="MagicStick" :loading="optimizingPrompt" @click="handleOptimizePrompt">
                    提示词优化
                  </el-button>
                </div>
              </div>
              <div class="prompt-reference-editor">
                <el-input
                  ref="promptInputRef"
                  v-model="form.prompt"
                  type="textarea"
                  :rows="7"
                  maxlength="2000"
                  show-word-limit
                  :placeholder="generationMode === 'image' ? '描述希望如何参考已有图片生成视频，可输入 @ 选择参考图' : '描述你想生成的视频内容'"
                  @input="handlePromptInput"
                  @focus="handlePromptInput"
                  @blur="scheduleHideReferenceMentionMenu"
                />
                <div
                  v-if="showReferenceMentionMenu && filteredReferenceMentionOptions.length > 0"
                  class="reference-mention-menu"
                >
                  <button
                    v-for="option in filteredReferenceMentionOptions"
                    :key="option.token"
                    type="button"
                    class="reference-mention-option"
                    @mousedown.prevent="insertReferenceMention(option)"
                  >
                    <video
                      v-if="option.reference.mediaType === 'video'"
                      :src="option.reference.previewUrl"
                      muted
                      preload="metadata"
                    />
                    <img v-else :src="option.reference.previewUrl" :alt="option.reference.name" />
                    <span class="mention-token">{{ option.token }}</span>
                    <span class="mention-name">对应{{ option.reference.mediaType === 'video' ? '参考视频' : '参考图' }} {{ option.index + 1 }}</span>
                  </button>
                </div>
                <div
                  v-if="generationMode === 'image' && referenceMentionOptions.length > 0"
                  class="reference-mention-hint"
                >
                  <span>输入 @ 引用参考图：</span>
                  <button
                    v-for="option in referenceMentionOptions"
                    :key="`chip-${option.token}`"
                    type="button"
                    class="reference-mention-chip"
                    @click="insertReferenceMention(option)"
                  >
                    <video
                      v-if="option.reference.mediaType === 'video'"
                      :src="option.reference.previewUrl"
                      muted
                      preload="metadata"
                    />
                    <img v-else :src="option.reference.previewUrl" :alt="option.reference.name" />
                    <span>{{ option.token }}</span>
                    <small>{{ option.reference.name }}</small>
                  </button>
                </div>
              </div>
            </el-form-item>

            <el-form-item label="模型">
              <el-select v-model="form.model" class="full-width">
                <el-option
                  v-for="model in availableVideoModels"
                  :key="model.id"
                  :label="model.label"
                  :value="model.id"
                />
              </el-select>
            </el-form-item>

            <div class="form-row two-columns">
              <el-form-item label="时长">
                <el-select v-model="form.duration" class="full-width">
                  <el-option
                    v-for="item in currentModelConfig.durationOptions"
                    :key="item"
                    :label="`${item} 秒`"
                    :value="item"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="清晰度">
                <el-select v-model="form.resolution" class="full-width">
                  <el-option
                    v-for="option in currentModelConfig.resolutionOptions"
                    :key="option"
                    :label="option"
                    :value="option"
                  />
                </el-select>
              </el-form-item>
            </div>

            <el-form-item label="视频比例">
              <div class="ratio-grid video-ratio-grid">
                <button
                  v-for="ratio in currentAspectRatioOptions"
                  :key="ratio"
                  type="button"
                  class="ratio-option"
                  :class="{ 'is-active': form.aspectRatio === ratio }"
                  @click="form.aspectRatio = ratio"
                >
                  <span class="ratio-label">{{ ratio }}</span>
                </button>
              </div>
            </el-form-item>

            <div class="form-row two-columns">
              <el-form-item label="镜头运动">
                <el-select v-model="form.cameraMotion" class="full-width">
                  <el-option label="自动" value="" />
                  <el-option
                    v-for="option in cameraMotionOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="运动强度">
                <el-select v-model="form.motionLevel" class="full-width">
                  <el-option label="低" :value="1" />
                  <el-option label="中" :value="2" />
                  <el-option label="高" :value="3" />
                </el-select>
              </el-form-item>
            </div>

            <div
              v-if="currentModelConfig.supportsAudioToggle || currentModelConfig.supportsWatermarkToggle"
              class="form-row two-columns"
            >
              <el-form-item v-if="currentModelConfig.supportsAudioToggle" label="同步音频">
                <el-switch v-model="form.generateAudio" />
              </el-form-item>
              <el-form-item v-if="currentModelConfig.supportsWatermarkToggle" label="官方水印">
                <el-switch v-model="form.watermark" />
              </el-form-item>
            </div>

            <div class="tool-footer">
              <div class="cost-hint">预计消耗：{{ estimatedCredits }} 积分</div>
              <el-button
                type="primary"
                size="large"
                :loading="submitting"
                class="submit-btn"
                @click="handleGenerate"
              >
                立即生成
              </el-button>
            </div>
          </el-form>
        </el-card>

        <el-card class="tool-history-card" shadow="never">
          <template #header>
            <div class="history-header">
              <div class="history-filter-row">
                <el-radio-group v-model="activeMediaTab" size="small" @change="loadRightPanel">
                  <el-radio-button label="image">图片</el-radio-button>
                  <el-radio-button label="video">视频</el-radio-button>
                  <el-radio-button label="audio">音频</el-radio-button>
                </el-radio-group>
                <div class="history-toggles">
                  <el-checkbox v-model="onlyFavorites" @change="loadRightPanel">我的收藏</el-checkbox>
                  <el-checkbox v-model="onlyProcessing" @change="loadRightPanel">进行中</el-checkbox>
                </div>
              </div>
              <div class="history-header-actions">
                <el-button
                  v-if="showVideoBulkDelete"
                  text
                  type="danger"
                  :icon="Delete"
                  :loading="bulkDeleting"
                  @click="handleBulkDeleteVideos"
                >
                  批量删除
                </el-button>
                <el-button text @click="loadRightPanel">刷新</el-button>
              </div>
            </div>
          </template>

          <div v-loading="historyLoading" class="history-panel">
            <el-empty v-if="showEmptyState" :description="onlyProcessing ? '还没有进行中的任务' : '还没有素材记录'" />

            <div v-else-if="activeMediaTab === 'image'" class="shared-grid masonry-grid">
              <template v-for="item in displayImageItems" :key="item.key">
                <article
                  v-if="item.kind === 'asset'"
                  class="media-card media-card--image"
                >
                  <el-image
                    :src="getImageUrl(item.asset)"
                    fit="cover"
                    class="media-image"
                    :preview-src-list="[getImageUrl(item.asset)]"
                    preview-teleported
                    @error="markAssetImageBroken(item.asset)"
                  />
                  <div class="media-overlay-actions">
                    <el-button size="small" circle @click.stop="toggleFavorite(item.asset)">
                      <el-icon><Star /></el-icon>
                    </el-button>
                    <el-button size="small" @click.stop="useAssetAsReference(item.asset)">用作参考图</el-button>
                  </div>
                </article>

                <article
                  v-else-if="item.kind === 'generated'"
                  class="media-card media-card--image"
                >
                  <el-image
                    :src="getImageUrl(item.image)"
                    fit="cover"
                    class="media-image"
                    :preview-src-list="[getImageUrl(item.image)]"
                    preview-teleported
                    @error="markGeneratedImageBroken(item.image)"
                  />
                  <div class="media-overlay-actions">
                    <el-button
                      v-if="!importedImageIds.has(String(item.image.id))"
                      size="small"
                      @click.stop="importGeneratedImage(item.image)"
                    >
                      加入素材库
                    </el-button>
                    <el-button size="small" @click.stop="reuseImageAsReference(item.image)">用作参考图</el-button>
                  </div>
                </article>

                <article v-else class="media-card media-card--group">
                  <div class="group-badge">{{ item.images.length }} 张</div>
                  <div class="group-grid">
                    <img
                      v-for="image in item.images"
                      :key="image.id"
                      :src="getImageUrl(image)"
                      class="group-image"
                      @error="markGeneratedImageBroken(image)"
                      @click.stop="openImagePreview(getImageUrl(image))"
                    />
                  </div>
                  <div class="media-card-footer">
                    <el-button size="small" @click="reuseImageAsReference(item.images[0])">用首张作参考</el-button>
                  </div>
                </article>
              </template>
            </div>

            <div v-else-if="activeMediaTab === 'video'" class="shared-grid video-grid">
              <article v-for="video in displayVideoItems" :key="String(video.id)" class="media-card media-card--video">
                <video v-if="hasVideo(video)" :src="getVideoUrl(video)" class="media-video" controls preload="metadata" />
                <div v-else class="media-video placeholder">{{ resolveVideoStatus(video) }}</div>
                <div v-if="isFailedGeneratedVideo(video)" class="media-error-message">
                  {{ resolveVideoError(video) }}
                </div>
                <div class="media-card-footer">
                  <span class="media-meta">{{ formatTime(video.created_at) }}</span>
                  <div class="media-inline-actions">
                    <el-button size="small" @click="openVideoDetail(video)">详情</el-button>
                    <el-button v-if="isAssetVideo(video)" size="small" circle @click="toggleFavorite(video as Asset)">
                      <el-icon><Star /></el-icon>
                    </el-button>
                    <el-button
                      v-if="isCurrentModelReferenceToVideo && hasVideo(video)"
                      size="small"
                      @click="useVideoAsReference(video)"
                    >
                      用作参考视频
                    </el-button>
                    <el-button
                      v-if="!importedVideoIds.has(String(video.id)) && resolveVideoStatus(video) === '已完成'"
                      size="small"
                      @click="importGeneratedVideo(video as VideoGeneration)"
                    >
                      加入素材库
                    </el-button>
                    <el-button
                      v-if="importedVideoIds.has(String(video.id)) && resolveVideoStatus(video) === '已完成'"
                      size="small"
                      disabled
                    >
                      已入库
                    </el-button>
                  </div>
                </div>
              </article>
            </div>

            <div v-else class="shared-grid video-grid">
              <article v-for="asset in materialItems" :key="asset.id" class="media-card media-card--audio">
                <div class="audio-placeholder">音频素材</div>
                <div class="media-card-footer">
                  <span class="media-meta">{{ asset.name }}</span>
                  <el-button size="small" circle @click="toggleFavorite(asset)">
                    <el-icon><Star /></el-icon>
                  </el-button>
                </div>
              </article>
            </div>
          </div>
        </el-card>
      </div>
      </div>
    </div>

    <el-dialog v-model="showReferenceDialog" :title="isCurrentModelReferenceToVideo ? '从素材库选择参考素材' : '从素材库选择图片素材'" width="720px">
      <div class="reference-library-grid" v-loading="referenceLibraryLoading">
        <button
          v-for="asset in materialImageAssets"
          :key="asset.id"
          type="button"
          class="reference-library-item"
          @click="selectReferenceAsset(asset)"
        >
          <video v-if="asset.type === 'video'" :src="getVideoUrl(asset)" muted preload="metadata" />
          <img v-else :src="getImageUrl(asset)" @error="markAssetImageBroken(asset)" />
          <span>{{ asset.name }}</span>
        </button>
      </div>
    </el-dialog>

    <el-dialog v-model="showVideoDetailDialog" title="视频生成详情" width="760px">
      <div v-if="selectedVideoDetail" class="video-detail-panel">
        <video
          v-if="hasVideo(selectedVideoDetail)"
          :src="getVideoUrl(selectedVideoDetail)"
          class="video-detail-preview"
          controls
          preload="metadata"
        />
        <div class="video-detail-section">
          <h3>基础信息</h3>
          <div class="video-detail-grid">
            <span>状态：{{ resolveVideoStatus(selectedVideoDetail) }}</span>
            <span>模型：{{ isGeneratedVideo(selectedVideoDetail) ? selectedVideoDetail.model || '-' : '素材视频' }}</span>
            <span>供应商：{{ isGeneratedVideo(selectedVideoDetail) ? selectedVideoDetail.provider || '-' : '-' }}</span>
            <span>比例：{{ isGeneratedVideo(selectedVideoDetail) ? selectedVideoDetail.aspect_ratio || '-' : '-' }}</span>
            <span>清晰度：{{ isGeneratedVideo(selectedVideoDetail) ? selectedVideoDetail.resolution || '-' : '-' }}</span>
            <span>时长：{{ isGeneratedVideo(selectedVideoDetail) ? selectedVideoDetail.duration || '-' : '-' }} 秒</span>
            <span>创建时间：{{ formatTime(selectedVideoDetail.created_at) }}</span>
            <span v-if="isGeneratedVideo(selectedVideoDetail)">完成时间：{{ formatTime(selectedVideoDetail.completed_at) || '-' }}</span>
          </div>
        </div>
        <div v-if="isGeneratedVideo(selectedVideoDetail)" class="video-detail-section">
          <h3>生成提示词</h3>
          <pre class="video-detail-prompt">{{ selectedVideoDetail.prompt }}</pre>
        </div>
        <div v-if="isGeneratedVideo(selectedVideoDetail)" class="video-detail-section">
          <h3>参考图</h3>
          <div v-if="resolveVideoReferenceItems(selectedVideoDetail).length > 0" class="video-reference-grid">
            <button
              v-for="reference in resolveVideoReferenceItems(selectedVideoDetail)"
              :key="reference.key"
              type="button"
              class="video-reference-item"
              @click="openImagePreview(reference.url)"
            >
              <img :src="reference.url" />
              <span>{{ reference.label }}</span>
              <small v-if="reference.alias">{{ reference.alias }}</small>
            </button>
          </div>
          <el-empty v-else description="暂无参考图信息" />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElImageViewer, ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, Close, Delete, MagicStick, Plus, Refresh, Star } from '@element-plus/icons-vue'
import { AppHeader } from '@/components/common'
import { useAuthStore } from '@/stores/auth'
import { usePricingStore } from '@/stores/pricing'
import { assetAPI } from '@/api/asset'
import { imageAPI } from '@/api/image'
import { uploadAPI } from '@/api/upload'
import { videoAPI } from '@/api/video'
import type { Asset, AssetType } from '@/types/asset'
import type { ImageGeneration } from '@/types/image'
import type { GenerateVideoRequest, VideoGeneration, VideoStatus } from '@/types/video'
import { CAMERA_MOTIONS } from '@/types/video'
import { fixImageUrl, getImageUrl, getVideoUrl, hasVideo } from '@/utils/image'
import {
  VIDEO_PROMPT_TEMPLATES,
  buildVideoReferencePayload,
  createReferenceSlots,
  createVideoPromptChips,
  fillVideoPromptFromTemplate,
  getVideoToolModelConfig,
  pickRandomVideoPromptTemplate,
  resolveAllowedVideoMode,
  resolveVideoToolModels,
  VIDEO_TOOL_MODELS,
  type VideoGenerationMode,
  type VideoReferenceSource,
  type VideoToolModelConfig
} from './toolTextToVideo.helpers'
import { groupGeneratedImages, type DisplayItem } from './toolTextToImage.helpers'

type ReferenceSource = VideoReferenceSource & {
  name: string
  previewUrl: string
  sourceType?: 'upload' | 'asset' | 'generated'
  sourceId?: string
}

type ReferenceMentionOption = {
  index: number
  reference: ReferenceSource
  label: string
  token: string
  canonicalName: string
}

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const pricingStore = usePricingStore()
const initialVideoModel = VIDEO_TOOL_MODELS[0]

const resolveRouteMode = (mode?: string | null): VideoGenerationMode =>
  mode === 'image' || mode === 'reference' ? 'image' : 'text'

const generationMode = ref<VideoGenerationMode>(resolveRouteMode(String(route.query.mode || '')))
const activeMediaTab = ref<AssetType>('video')
const onlyFavorites = ref(false)
const onlyProcessing = ref(false)
const submitting = ref(false)
const optimizingPrompt = ref(false)
const historyLoading = ref(false)
const uploadingReference = ref(false)
const showReferenceDialog = ref(false)
const referenceLibraryLoading = ref(false)
const bulkDeleting = ref(false)
const referenceInputRef = ref<HTMLInputElement | null>(null)
const promptInputRef = ref<{ textarea?: HTMLTextAreaElement } | null>(null)
const refreshTimer = ref<number | null>(null)
const selectedReferences = ref<Array<ReferenceSource | null>>([])
const activeReferenceSlot = ref(0)
const showReferenceMentionMenu = ref(false)
const referenceMentionStart = ref(-1)
const referenceMentionSearch = ref('')
const showVideoDetailDialog = ref(false)
const selectedVideoDetail = ref<Asset | VideoGeneration | null>(null)

const form = reactive({
  prompt: '',
  model: initialVideoModel.id,
  duration: initialVideoModel.defaultDuration,
  resolution: initialVideoModel.defaultResolution,
  aspectRatio: initialVideoModel.defaultAspectRatio,
  motionLevel: 2,
  cameraMotion: '',
  generateAudio: initialVideoModel.defaultGenerateAudio,
  watermark: initialVideoModel.defaultWatermark
})

const materialItems = ref<Asset[]>([])
const materialImageAssets = ref<Asset[]>([])
const completedToolboxImages = ref<ImageGeneration[]>([])
const completedToolboxVideos = ref<VideoGeneration[]>([])
const processingVideos = ref<VideoGeneration[]>([])
const surfacedFailedVideoIds = ref<Set<string>>(new Set())
const importedImageIds = ref<Set<string>>(new Set())
const importedVideoIds = ref<Set<string>>(new Set())
const brokenAssetImageIds = ref<Set<string>>(new Set())
const brokenGeneratedImageIds = ref<Set<string>>(new Set())

const promptChips = createVideoPromptChips(VIDEO_PROMPT_TEMPLATES)
const cameraMotionOptions = CAMERA_MOTIONS.filter((item) => item.value !== 'static')
const statusTextMap: Record<VideoStatus, string> = {
  pending: '待处理',
  processing: '生成中',
  completed: '已完成',
  failed: '失败'
}

const availableVideoModels = computed<VideoToolModelConfig[]>(() =>
  resolveVideoToolModels(pricingStore.pricing?.platform_configs)
)
const currentModelConfig = computed<VideoToolModelConfig>(() =>
  getVideoToolModelConfig(form.model, availableVideoModels.value)
)
const isCurrentModelReferenceToVideo = computed(() => form.model.toLowerCase().includes('r2v'))
const referenceUploadAccept = computed(() =>
  isCurrentModelReferenceToVideo.value ? 'image/png,image/jpeg,image/webp,video/mp4,video/quicktime,video/webm' : 'image/png,image/jpeg,image/webp'
)
const currentAspectRatioOptions = computed(() => currentModelConfig.value.aspectRatioOptions)
const referenceSlots = computed(() => createReferenceSlots(selectedReferences.value, currentModelConfig.value.maxReferenceImages))
const filledReferenceCount = computed(() => referenceSlots.value.filter(Boolean).length)
const showPromptTemplates = computed(() => generationMode.value === 'text')
const buildReferenceMentionName = (reference: ReferenceSource, index: number) => {
  const name = reference.name.trim().replace(/^@+/, '')
  return name || `${reference.mediaType === 'video' ? '参考视频' : '参考图'}${index + 1}`
}
const referenceMentionOptions = computed(() => {
  const nameCounts = new Map<string, number>()
  return selectedReferences.value
    .map((reference, index) => {
      if (!reference) return null

      const baseName = buildReferenceMentionName(reference, index)
      const normalizedName = baseName.toLowerCase()
      const count = (nameCounts.get(normalizedName) || 0) + 1
      nameCounts.set(normalizedName, count)
      const canonicalName = count > 1 ? `${baseName}(${count})` : baseName

      return {
        index,
        reference,
        label: `${reference.mediaType === 'video' ? '参考视频' : '参考图'}${index + 1}`,
        token: `@${canonicalName}`,
        canonicalName
      }
    })
    .filter((option): option is ReferenceMentionOption => Boolean(option))
})
const filteredReferenceMentionOptions = computed(() => {
  const keyword = referenceMentionSearch.value.trim().replace(/^@/, '').toLowerCase()
  if (!keyword) return referenceMentionOptions.value
  return referenceMentionOptions.value.filter((option) => {
    return (
      option.label.toLowerCase().includes(keyword) ||
      option.token.toLowerCase().includes(keyword) ||
      option.reference.name.toLowerCase().includes(keyword)
    )
  })
})
const referenceSupportText = computed(() => {
  const max = currentModelConfig.value.maxReferenceImages
  if (max <= 0) return '当前模型不支持参考素材'
  if (isCurrentModelReferenceToVideo.value) return `当前模型支持 1-${max} 个参考图/视频`
  if (max === 1) return '当前模型支持 1 张参考图'
  return `当前模型支持 1-${max} 张参考图`
})

const estimatedCredits = computed(() => {
  const configuredCost = pricingStore.getModelCost('video', form.model)
  if (configuredCost > 0) {
    return configuredCost
  }
  const base = form.resolution === '1080p' ? 20 : 12
  const durationFactor = form.duration >= 8 ? 1.5 : form.duration >= 6 ? 1.25 : 1
  return Math.round(base * durationFactor)
})

const isValidImageAsset = (asset: Asset) =>
  asset.type === 'image' &&
  !!getImageUrl(asset) &&
  !brokenAssetImageIds.value.has(String(asset.id))

const isValidGeneratedImage = (image: ImageGeneration) =>
  !!getImageUrl(image) &&
  !brokenGeneratedImageIds.value.has(String(image.id))

const displayImageItems = computed<DisplayItem[]>(() => {
  if (onlyFavorites.value) {
    return materialItems.value
      .filter(isValidImageAsset)
      .map((asset) => ({ key: `asset-${asset.id}`, kind: 'asset', asset }))
  }

  const generated = groupGeneratedImages(completedToolboxImages.value.filter(isValidGeneratedImage))
  const assets = materialItems.value
    .filter(isValidImageAsset)
    .map((asset) => ({ key: `asset-${asset.id}`, kind: 'asset', asset } as DisplayItem))
  return [...generated, ...assets]
})

const displayVideoItems = computed<(Asset | VideoGeneration)[]>(() => {
  if (onlyProcessing.value) {
    return processingVideos.value
  }
  if (onlyFavorites.value) {
    return materialItems.value.filter((item) => item.type === 'video')
  }

  const generatedVideoIds = new Set(completedToolboxVideos.value.map((item) => String(item.id)))
  const standaloneMaterialVideos = materialItems.value.filter((item) => {
    if (item.type !== 'video') return false
    return !item.video_gen_id || !generatedVideoIds.has(String(item.video_gen_id))
  })

  return [...completedToolboxVideos.value, ...standaloneMaterialVideos]
})

const showEmptyState = computed(() => {
  if (historyLoading.value) return false
  if (activeMediaTab.value === 'image') return displayImageItems.value.length === 0
  if (activeMediaTab.value === 'video') return displayVideoItems.value.length === 0
  return materialItems.value.length === 0
})

const showVideoBulkDelete = computed(
  () => activeMediaTab.value === 'video' && !onlyFavorites.value && !onlyProcessing.value && completedToolboxVideos.value.length > 0
)

const addToSet = (source: Set<string>, value: string) => {
  const next = new Set(source)
  next.add(value)
  return next
}

const ensureReferenceCapacity = (maxReferenceImages: number) => {
  const next = [...selectedReferences.value.slice(0, Math.max(maxReferenceImages, 0))]
  while (next.length < maxReferenceImages) {
    next.push(null)
  }
  selectedReferences.value = next
  if (maxReferenceImages <= 0) {
    activeReferenceSlot.value = 0
  } else if (activeReferenceSlot.value >= maxReferenceImages) {
    activeReferenceSlot.value = maxReferenceImages - 1
  }
}

const normalizeModelDependentState = () => {
  if (!availableVideoModels.value.some((model) => model.id === form.model)) {
    const preferredModel =
      pricingStore.getDefaultModel('video') ||
      availableVideoModels.value[0]?.id ||
      initialVideoModel.id
    form.model = preferredModel
  }
  const model = currentModelConfig.value
  generationMode.value = resolveAllowedVideoMode(generationMode.value, model)
  ensureReferenceCapacity(model.maxReferenceImages)
  if (!model.durationOptions.includes(form.duration)) {
    form.duration = model.defaultDuration
  }
  if (!model.resolutionOptions.includes(form.resolution)) {
    form.resolution = model.defaultResolution
  }
  if (!model.aspectRatioOptions.includes(form.aspectRatio)) {
    form.aspectRatio = model.defaultAspectRatio
  }
  form.generateAudio = model.supportsAudioToggle ? model.defaultGenerateAudio : false
  form.watermark = model.supportsWatermarkToggle ? model.defaultWatermark : false
  if (generationMode.value === 'image' && activeMediaTab.value !== 'image') {
    activeMediaTab.value = 'image'
  }
}

const findNextEmptyReferenceSlot = () => {
  const index = selectedReferences.value.findIndex((item) => !item)
  return index >= 0 ? index : 0
}

const assignReferenceToSlot = (reference: ReferenceSource, index = activeReferenceSlot.value) => {
  const max = currentModelConfig.value.maxReferenceImages
  if (max <= 0) return
  const safeIndex = Math.min(Math.max(index, 0), max - 1)
  const next = [...selectedReferences.value]
  while (next.length < max) {
    next.push(null)
  }
  next[safeIndex] = reference
  selectedReferences.value = next.slice(0, max)
  const nextEmptyIndex = selectedReferences.value.findIndex((item) => !item)
  activeReferenceSlot.value = nextEmptyIndex >= 0 ? nextEmptyIndex : safeIndex
}

const changeGenerationMode = (mode: VideoGenerationMode) => {
  generationMode.value = resolveAllowedVideoMode(mode, currentModelConfig.value)
  if (generationMode.value === 'image') {
    activeMediaTab.value = 'image'
  }
}

const resetForm = () => {
  const model = currentModelConfig.value
  form.prompt = ''
  form.duration = model.defaultDuration
  form.resolution = model.defaultResolution
  form.aspectRatio = model.defaultAspectRatio
  form.motionLevel = 2
  form.cameraMotion = ''
  form.generateAudio = model.defaultGenerateAudio
  form.watermark = model.defaultWatermark
  selectedReferences.value = Array.from({ length: model.maxReferenceImages }, () => null)
  activeReferenceSlot.value = 0
}

const openReferencePicker = () => referenceInputRef.value?.click()
const openImagePreview = (url: string) => {
  if (!url) return
  ElImageViewer({
    urlList: [url],
    initialIndex: 0,
    teleported: true
  })
}
const handleReferenceSlotClick = (index: number) => {
  activeReferenceSlot.value = index
  if (!referenceSlots.value[index]) {
    openReferencePicker()
  }
}
const removeReferenceAt = (index: number) => {
  const next = [...selectedReferences.value]
  if (index < next.length) {
    next[index] = null
    selectedReferences.value = next
  }
}
const clearAllReferences = () => {
  selectedReferences.value = Array.from({ length: currentModelConfig.value.maxReferenceImages }, () => null)
  activeReferenceSlot.value = 0
}
const applyPromptChip = (key: string) => {
  const template = VIDEO_PROMPT_TEMPLATES.find((item) => item.key === key)
  if (template) {
    form.prompt = fillVideoPromptFromTemplate(template)
  }
}
const applyRandomPrompt = () => {
  form.prompt = pickRandomVideoPromptTemplate(VIDEO_PROMPT_TEMPLATES).prompt
}
const getPromptTextarea = () => promptInputRef.value?.textarea
const hideReferenceMentionMenu = () => {
  showReferenceMentionMenu.value = false
  referenceMentionStart.value = -1
  referenceMentionSearch.value = ''
}
const handlePromptInput = () => {
  if (generationMode.value !== 'image') {
    hideReferenceMentionMenu()
    return
  }

  const textarea = getPromptTextarea()
  const cursor = textarea?.selectionStart ?? form.prompt.length
  const beforeCursor = form.prompt.slice(0, cursor)
  const atIndex = beforeCursor.lastIndexOf('@')
  const mentionText = atIndex >= 0 ? beforeCursor.slice(atIndex + 1) : ''
  const isTypingMention = atIndex >= 0 && !/[\s，。,.!?！？；;：:、]/.test(mentionText)

  if (!isTypingMention) {
    hideReferenceMentionMenu()
    return
  }

  if (referenceMentionOptions.value.length === 0) {
    hideReferenceMentionMenu()
    return
  }

  referenceMentionStart.value = atIndex
  referenceMentionSearch.value = mentionText
  showReferenceMentionMenu.value = true
}
const scheduleHideReferenceMentionMenu = () => {
  window.setTimeout(hideReferenceMentionMenu, 120)
}
const insertReferenceMention = (option: ReferenceMentionOption) => {
  const textarea = getPromptTextarea()
  const cursor = textarea?.selectionStart ?? form.prompt.length
  const hasActiveMention = referenceMentionStart.value >= 0 && referenceMentionStart.value <= cursor
  const replaceStart = hasActiveMention ? referenceMentionStart.value : cursor
  const replaceEnd = hasActiveMention ? cursor : cursor
  const prefix = form.prompt.slice(0, replaceStart)
  const suffix = form.prompt.slice(replaceEnd)
  const needsLeadingSpace = prefix.length > 0 && !/[\s，。,.!?！？；;：:、]$/.test(prefix)
  const needsTrailingSpace = suffix.length > 0 && !/^\s/.test(suffix)
  const insertedText = `${needsLeadingSpace ? ' ' : ''}${option.token}${needsTrailingSpace ? ' ' : ' '}`

  form.prompt = `${prefix}${insertedText}${suffix}`
  hideReferenceMentionMenu()

  void nextTick(() => {
    const nextTextarea = getPromptTextarea()
    if (!nextTextarea) return
    const nextCursor = prefix.length + insertedText.length
    nextTextarea.focus()
    nextTextarea.setSelectionRange(nextCursor, nextCursor)
  })
}
const getMentionedReferenceOptions = (prompt: string) => {
  return referenceMentionOptions.value.filter((option) => prompt.includes(option.token))
}
const buildReferenceMapForGeneration = () => {
  return referenceMentionOptions.value.map((option) => ({
    alias: option.token,
    canonical_name: option.canonicalName,
    image_key: `image_${option.index + 1}`,
    media_key: `${option.reference.mediaType === 'video' ? 'video' : 'image'}_${option.index + 1}`,
    media_type: option.reference.mediaType || 'image',
    slot_index: option.index,
    name: option.reference.name,
    url: option.reference.url,
    local_path: option.reference.localPath,
    source_type: option.reference.sourceType,
    source_id: option.reference.sourceId
  }))
}
const buildPromptForGeneration = () => {
  const prompt = form.prompt.trim()
  if (generationMode.value !== 'image') return prompt

  const referenceOptions = referenceMentionOptions.value
  if (referenceOptions.length === 0) return prompt

  const referenceGuide = referenceOptions
    .map((option) => {
      const mediaLabel = option.reference.mediaType === 'video' ? `视频 ${option.index + 1}` : `图 ${option.index + 1}`
      return `${mediaLabel} = ${option.token}（原名：${option.reference.name}，对应第 ${option.index + 1} 个参考素材）`
    })
    .join('；')
  const mentionedGuide = getMentionedReferenceOptions(prompt)
    .map((option) => `${option.token} 请严格使用${option.reference.mediaType === 'video' ? `视频 ${option.index + 1}` : `图 ${option.index + 1}`}`)
    .join('；')
  const instruction = mentionedGuide
    ? `用户在提示词中点名引用：${mentionedGuide}。`
    : '用户未在提示词中点名引用某个素材，请按参考素材顺序理解“图 1 / 视频 1”等输入媒体。'

  return `参考素材绑定关系：${referenceGuide}\n${instruction}\n${prompt}`
}
const formatTime = (value?: string) =>
  value
    ? new Date(value).toLocaleString('zh-CN', {
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
      })
    : ''
const isAssetVideo = (item: Asset | VideoGeneration): item is Asset => 'type' in item
const resolveVideoStatus = (item: Asset | VideoGeneration) => ('status' in item ? statusTextMap[item.status] : '素材视频')
const isGeneratedVideo = (item: Asset | VideoGeneration): item is VideoGeneration => 'status' in item
const isFailedGeneratedVideo = (item: Asset | VideoGeneration): item is VideoGeneration =>
  isGeneratedVideo(item) && item.status === 'failed'
const resolveVideoError = (item: Asset | VideoGeneration) =>
  isGeneratedVideo(item) ? item.error_msg?.trim() || '视频生成失败，请检查模型配置后重试' : ''
const parseJsonArray = <T,>(value?: string): T[] => {
  if (!value) return []
  try {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}
const resolveVideoReferenceItems = (video: VideoGeneration) => {
  const referenceMap = parseJsonArray<{
    alias?: string
    image_key?: string
    name?: string
    url?: string
    local_path?: string
  }>(video.reference_map)
  const mapped = referenceMap
    .map((item, index) => {
      const url = fixImageUrl(item.local_path || item.url || '')
      return url
        ? {
            key: `map-${index}-${url}`,
            url,
            label: item.image_key || `image_${index + 1}`,
            alias: item.alias || item.name
          }
        : null
    })
    .filter((item): item is { key: string; url: string; label: string; alias?: string } => Boolean(item))
  if (mapped.length > 0) return mapped

  const urls = parseJsonArray<string>(video.reference_image_urls)
  if (urls.length > 0) {
    return urls
      .map((url, index) => {
        const fixedUrl = fixImageUrl(url)
        return fixedUrl
          ? {
              key: `url-${index}-${fixedUrl}`,
              url: fixedUrl,
              label: `image_${index + 1}`
            }
          : null
      })
      .filter((item): item is { key: string; url: string; label: string } => Boolean(item))
  }

  const singleUrl = fixImageUrl(video.image_url || video.first_frame_url || '')
  return singleUrl
    ? [{
        key: `single-${singleUrl}`,
        url: singleUrl,
        label: video.reference_mode === 'first_last' ? '首帧参考图' : '参考图'
      }]
    : []
}
const openVideoDetail = (video: Asset | VideoGeneration) => {
  selectedVideoDetail.value = video
  showVideoDetailDialog.value = true
}
const markAssetImageBroken = (asset: Asset) => {
  brokenAssetImageIds.value = addToSet(brokenAssetImageIds.value, String(asset.id))
  materialImageAssets.value = materialImageAssets.value.filter(isValidImageAsset)
}
const markGeneratedImageBroken = (image: ImageGeneration) => {
  brokenGeneratedImageIds.value = addToSet(brokenGeneratedImageIds.value, String(image.id))
}

const registerImportedIds = (assets: Asset[]) => {
  importedImageIds.value = new Set(assets.filter((item) => item.type === 'image' && item.image_gen_id).map((item) => String(item.image_gen_id)))
  importedVideoIds.value = new Set(assets.filter((item) => item.type === 'video' && item.video_gen_id).map((item) => String(item.video_gen_id)))
}

const loadMaterialAssets = async () => {
  const { items } = await assetAPI.listAssets({
    type: activeMediaTab.value,
    page: 1,
    page_size: 60,
    is_favorite: onlyFavorites.value || undefined
  })
  materialItems.value = items
  registerImportedIds(items)
}

const loadReferenceAssets = async () => {
  referenceLibraryLoading.value = true
  try {
    const { items: imageItems } = await assetAPI.listAssets({ type: 'image', page: 1, page_size: 60 })
    if (!isCurrentModelReferenceToVideo.value) {
      materialImageAssets.value = imageItems.filter(isValidImageAsset)
      return
    }
    const { items: videoItems } = await assetAPI.listAssets({ type: 'video', page: 1, page_size: 60 })
    materialImageAssets.value = [
      ...imageItems.filter(isValidImageAsset),
      ...videoItems.filter((item) => item.type === 'video' && hasVideo(item))
    ]
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '参考素材加载失败')
  } finally {
    referenceLibraryLoading.value = false
  }
}

const loadToolboxImages = async () => {
  const { items } = await imageAPI.listImages({
    image_type: 'toolbox',
    status: 'completed',
    page: 1,
    page_size: 60
  })
  completedToolboxImages.value = items.filter((item) => !item.drama_id && isValidGeneratedImage(item))
}

const loadToolboxVideos = async () => {
  if (onlyProcessing.value) {
    const [pending, processing, failed] = await Promise.all([
      videoAPI.listVideos({ status: 'pending', page: 1, page_size: 60 }),
      videoAPI.listVideos({ status: 'processing', page: 1, page_size: 60 }),
      videoAPI.listVideos({ status: 'failed', page: 1, page_size: 20 })
    ])
    const isToolboxVideo = (item: VideoGeneration) => !item.drama_id && !item.storyboard_id && !item.image_gen_id
    const isRecentFailure = (item: VideoGeneration) => {
      const createdAt = new Date(item.created_at).getTime()
      return Number.isFinite(createdAt) && Date.now() - createdAt <= 10 * 60 * 1000
    }

    processingVideos.value = [...pending.items, ...processing.items, ...failed.items]
      .filter((item) => isToolboxVideo(item) && (item.status !== 'failed' || isRecentFailure(item)))
      .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())

    const nextSurfaced = new Set(surfacedFailedVideoIds.value)
    processingVideos.value
      .filter((item) => item.status === 'failed' && !nextSurfaced.has(String(item.id)))
      .forEach((item) => {
        nextSurfaced.add(String(item.id))
        ElMessage.error(resolveVideoError(item))
      })
    surfacedFailedVideoIds.value = nextSurfaced
    completedToolboxVideos.value = []
    return
  }

  const { items } = await videoAPI.listVideos({ status: 'completed', page: 1, page_size: 60 })
  completedToolboxVideos.value = items.filter((item) => !item.drama_id && !item.storyboard_id && !item.image_gen_id)
  processingVideos.value = []
}

const loadRightPanel = async () => {
  historyLoading.value = true
  try {
    await Promise.all([
      loadMaterialAssets(),
      activeMediaTab.value === 'image' ? loadToolboxImages() : Promise.resolve(),
      activeMediaTab.value === 'video' ? loadToolboxVideos() : Promise.resolve()
    ])
  } finally {
    historyLoading.value = false
  }
}

const buildReferenceSource = (
  name: string,
  url?: string,
  localPath?: string,
  sourceType?: ReferenceSource['sourceType'],
  sourceId?: string,
  mediaType: ReferenceSource['mediaType'] = 'image'
): ReferenceSource | null => {
  const previewUrl = mediaType === 'video' ? fixImageUrl(url || localPath || '') : fixImageUrl(localPath || url || '')
  if (!previewUrl) {
    return null
  }
  return {
    name,
    url: previewUrl,
    localPath,
    previewUrl,
    mediaType,
    sourceType,
    sourceId
  }
}

const useAssetAsReference = (asset: Asset) => {
  changeGenerationMode('image')
  const mediaType = asset.type === 'video' ? 'video' : 'image'
  if (mediaType === 'video' && !isCurrentModelReferenceToVideo.value) {
    ElMessage.warning('当前模型不支持参考视频')
    return
  }
  const reference = buildReferenceSource(
    asset.name,
    mediaType === 'video' ? getVideoUrl(asset) : getImageUrl(asset),
    mediaType === 'video' ? undefined : asset.local_path,
    'asset',
    String(asset.id),
    mediaType
  )
  if (!reference) {
    ElMessage.warning(mediaType === 'video' ? '该素材视频不可用' : '该素材图片不可用')
    return
  }
  assignReferenceToSlot(reference, activeReferenceSlot.value || findNextEmptyReferenceSlot())
  ElMessage.success(mediaType === 'video' ? '已设置为参考视频' : '已设置为参考图')
}

const useGeneratedImageAsReference = (image: ImageGeneration) => {
  changeGenerationMode('image')
  const reference = buildReferenceSource(`工具图片 ${image.id}`, getImageUrl(image), image.local_path, 'generated', String(image.id), 'image')
  if (!reference) {
    ElMessage.warning('该工具图片不可用')
    return
  }
  assignReferenceToSlot(reference, activeReferenceSlot.value || findNextEmptyReferenceSlot())
  ElMessage.success('已设置为参考图')
}

const reuseImageAsReference = (image: ImageGeneration) => useGeneratedImageAsReference(image)
const useVideoAsReference = (video: Asset | VideoGeneration) => {
  if (!isCurrentModelReferenceToVideo.value) {
    ElMessage.warning('当前模型不支持参考视频')
    return
  }
  changeGenerationMode('image')
  const name = 'name' in video ? video.name : `工具视频 ${video.id}`
  const reference = buildReferenceSource(name, getVideoUrl(video), undefined, 'type' in video ? 'asset' : 'generated', String(video.id), 'video')
  if (!reference) {
    ElMessage.warning('该视频不可用')
    return
  }
  assignReferenceToSlot(reference, activeReferenceSlot.value || findNextEmptyReferenceSlot())
  ElMessage.success('已设置为参考视频')
}
const selectReferenceAsset = (asset: Asset) => {
  useAssetAsReference(asset)
  showReferenceDialog.value = false
}

const handleReferenceFileChange = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  uploadingReference.value = true
  try {
    const isVideoFile = file.type.startsWith('video/')
    if (isVideoFile && !isCurrentModelReferenceToVideo.value) {
      ElMessage.warning('当前模型不支持上传参考视频')
      return
    }
    const result = isVideoFile ? await uploadAPI.uploadVideo(file) : await uploadAPI.uploadImage(file)
    const reference = buildReferenceSource(
      file.name,
      result.url,
      isVideoFile ? undefined : result.local_path,
      'upload',
      result.local_path || result.url,
      isVideoFile ? 'video' : 'image'
    )
    if (!reference) {
      ElMessage.error('参考素材上传后无法读取')
      return
    }
    assignReferenceToSlot(reference)
    ElMessage.success(isVideoFile ? '参考视频上传成功' : '参考图上传成功')
  } finally {
    uploadingReference.value = false
    target.value = ''
  }
}

const handleOptimizePrompt = async () => {
  if (!form.prompt.trim()) {
    ElMessage.warning('请先输入提示词')
    return
  }

  optimizingPrompt.value = true
  try {
    const { prompt } = await videoAPI.optimizePrompt({
      prompt: form.prompt.trim(),
      model: form.model
    })
    form.prompt = prompt
    await authStore.refreshMe()
    ElMessage.success('提示词已优化')
  } finally {
    optimizingPrompt.value = false
  }
}

const importGeneratedImage = async (image: ImageGeneration) => {
  await assetAPI.importFromImage(image.id)
  importedImageIds.value = addToSet(importedImageIds.value, String(image.id))
  ElMessage.success('已加入素材库')
  await loadMaterialAssets()
}

const importGeneratedVideo = async (video: VideoGeneration) => {
  await assetAPI.importFromVideo(video.id)
  importedVideoIds.value = addToSet(importedVideoIds.value, String(video.id))
  ElMessage.success('已加入素材库')
  await loadMaterialAssets()
}

const toggleFavorite = async (asset: Asset) => {
  await assetAPI.updateAsset(asset.id, { is_favorite: !asset.is_favorite })
  asset.is_favorite = !asset.is_favorite
}

const handleBulkDeleteVideos = async () => {
  await ElMessageBox.confirm('确认批量删除当前工具箱视频记录？', '批量删除', { type: 'warning' })
  bulkDeleting.value = true
  try {
    await Promise.all(completedToolboxVideos.value.map((item) => videoAPI.deleteVideo(item.id)))
    ElMessage.success('已删除当前列表中的视频记录')
    await loadRightPanel()
  } finally {
    bulkDeleting.value = false
  }
}

const handleGenerate = async () => {
  if (!form.prompt.trim()) {
    ElMessage.warning('请输入提示词')
    return
  }

  if (generationMode.value === 'image' && filledReferenceCount.value === 0) {
    ElMessage.warning('请至少选择一张参考图')
    return
  }

  submitting.value = true
  try {
    const payload: GenerateVideoRequest = {
      prompt: buildPromptForGeneration(),
      provider: currentModelConfig.value.provider,
      model: form.model,
      duration: form.duration,
      resolution: form.resolution,
      aspect_ratio: form.aspectRatio,
      motion_level: form.motionLevel,
      camera_motion: form.cameraMotion || undefined,
      generate_audio: currentModelConfig.value.supportsAudioToggle ? form.generateAudio : undefined,
      watermark: currentModelConfig.value.supportsWatermarkToggle ? form.watermark : undefined,
      reference_map: generationMode.value === 'image' ? buildReferenceMapForGeneration() : undefined,
      ...buildVideoReferencePayload(
        generationMode.value,
        selectedReferences.value,
        currentModelConfig.value.maxReferenceImages
      )
    }
    const createdVideo = await videoAPI.generateVideo(payload)
    await authStore.refreshMe()
    resetForm()
    activeMediaTab.value = 'video'
    onlyFavorites.value = false
    onlyProcessing.value = true
    surfacedFailedVideoIds.value = new Set([...surfacedFailedVideoIds.value].filter((id) => id !== String(createdVideo.id)))
    ElMessage.success('视频任务已提交')
    await loadRightPanel()
  } finally {
    submitting.value = false
  }
}

const startAutoRefresh = () => {
  if (refreshTimer.value) {
    window.clearInterval(refreshTimer.value)
  }
  refreshTimer.value = window.setInterval(() => {
    if (activeMediaTab.value === 'video' && onlyProcessing.value) {
      void loadRightPanel()
    }
  }, 5000)
}

watch(
  () => route.query.mode,
  (mode) => {
    generationMode.value = resolveRouteMode(String(mode || ''))
    normalizeModelDependentState()
  }
)

watch(
  () => form.model,
  () => {
    normalizeModelDependentState()
  }
)

watch(
  availableVideoModels,
  () => {
    normalizeModelDependentState()
  },
  { immediate: true }
)

watch([activeMediaTab, onlyFavorites, onlyProcessing], () => {
  void loadRightPanel()
})

watch(showReferenceDialog, (visible) => {
  if (visible) {
    void loadReferenceAssets()
  }
})

onMounted(async () => {
  await pricingStore.loadPricing(true)
  normalizeModelDependentState()
  await loadRightPanel()
  startAutoRefresh()
})

onBeforeUnmount(() => {
  if (refreshTimer.value) {
    window.clearInterval(refreshTimer.value)
  }
})
</script>

<style scoped>
.tool-header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.back-btn {
  padding-left: 0;
}

.tool-layout {
  display: grid;
  grid-template-columns: 380px minmax(0, 1fr);
  gap: 20px;
}

.mode-switch,
.history-filter-row,
.history-header,
.history-header-actions,
.history-toggles,
.prompt-toolbar,
.media-overlay-actions,
.media-inline-actions,
.reference-panel-header,
.reference-slot-row,
.compact-reference-actions,
.prompt-toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.mode-switch {
  margin-bottom: 20px;
  padding: 4px;
  background: var(--el-fill-color-light);
  border-radius: 16px;
}

.mode-button {
  flex: 1;
  border: 0;
  background: transparent;
  padding: 12px 16px;
  border-radius: 12px;
  font-weight: 600;
  cursor: pointer;
}

.mode-button.is-active {
  background: #fff;
  box-shadow: var(--el-box-shadow-light);
  color: var(--el-color-primary);
}

.mode-button:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}

.compact-reference-panel {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 16px;
  padding: 12px;
}

.reference-panel-header {
  justify-content: space-between;
  margin-bottom: 10px;
}

.reference-tip,
.reference-count,
.prompt-mode-hint,
.media-meta {
  color: var(--text-secondary);
  font-size: 12px;
}

.reference-slot-row {
  align-items: stretch;
  gap: 6px;
  flex-wrap: wrap;
}

.reference-slot {
  position: relative;
  flex: 0 0 62px;
  height: 52px;
  border: 1px dashed var(--el-border-color);
  border-radius: 8px;
  background: #fff;
  overflow: hidden;
  cursor: pointer;
}

.reference-slot.is-active {
  border-color: var(--el-color-primary);
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.12);
}

.reference-slot.has-image {
  border-style: solid;
}

.reference-slot-image,
.media-image,
.group-image,
.reference-library-item img,
.reference-library-item video {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.reference-slot-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
  background: var(--el-fill-color-lighter);
}

.reference-slot-tag {
  position: absolute;
  left: 4px;
  bottom: 4px;
  padding: 1px 4px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.7);
  color: #fff;
  font-size: 10px;
}

.reference-slot-remove {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 18px;
  height: 18px;
  border: 0;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: rgba(0, 0, 0, 0.7);
  color: #fff;
  cursor: pointer;
}

.compact-reference-actions {
  margin-top: 12px;
  flex-wrap: wrap;
}

.hidden-file-input {
  display: none;
}

.prompt-toolbar {
  justify-content: space-between;
  margin-bottom: 8px;
}

.prompt-chip-list {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.prompt-chip,
.dice-btn {
  background: var(--el-fill-color-light);
  border-radius: 999px;
}

.prompt-reference-editor {
  position: relative;
  width: 100%;
}

.reference-mention-menu {
  z-index: 20;
  display: grid;
  gap: 6px;
  margin-top: 8px;
  padding: 8px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: #fff;
  box-shadow: var(--el-box-shadow-light);
}

.reference-mention-option,
.reference-mention-chip {
  border: 1px solid var(--el-border-color-lighter);
  background: #fff;
  cursor: pointer;
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.2s ease;
}

.reference-mention-option {
  display: grid;
  grid-template-columns: 34px auto 1fr;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 6px 8px;
  border-radius: 12px;
  text-align: left;
}

.reference-mention-option:hover,
.reference-mention-chip:hover {
  border-color: var(--el-color-primary);
  box-shadow: 0 8px 20px rgba(64, 158, 255, 0.14);
  transform: translateY(-1px);
}

.reference-mention-option img,
.reference-mention-option video,
.reference-mention-chip img,
.reference-mention-chip video {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  object-fit: cover;
}

.mention-token {
  color: var(--el-color-primary);
  font-weight: 700;
}

.mention-name {
  min-width: 0;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.reference-mention-hint {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 8px;
  color: var(--text-secondary);
  font-size: 12px;
}

.reference-mention-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 4px 8px 4px 4px;
  border-radius: 999px;
  color: var(--text-primary);
}

.reference-mention-chip small {
  display: inline-block;
  max-width: 90px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.form-row.two-columns {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.full-width {
  width: 100%;
}

.ratio-grid {
  display: grid;
  gap: 12px;
}

.video-ratio-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.ratio-option {
  border: 1px solid var(--el-border-color);
  border-radius: 16px;
  padding: 14px;
  background: #fff;
  cursor: pointer;
}

.ratio-option.is-active {
  border-color: var(--el-color-primary);
  color: var(--el-color-primary);
}

.ratio-label {
  font-weight: 700;
}

.tool-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 12px;
}

.submit-btn {
  width: 160px;
}

.history-header {
  justify-content: space-between;
  gap: 16px;
}

.history-panel {
  min-height: 640px;
}

.video-detail-panel {
  display: grid;
  gap: 18px;
}

.video-detail-preview {
  width: 100%;
  max-height: 360px;
  border-radius: 16px;
  background: #000;
}

.video-detail-section h3 {
  margin: 0 0 10px;
  font-size: 15px;
}

.video-detail-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 16px;
  color: var(--text-secondary);
  font-size: 13px;
}

.video-detail-prompt {
  max-height: 220px;
  margin: 0;
  padding: 12px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-fill-color-lighter);
  color: var(--text-primary);
  font-family: inherit;
  line-height: 1.6;
}

.video-reference-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
}

.video-reference-item {
  display: grid;
  gap: 6px;
  padding: 8px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: #fff;
  cursor: pointer;
  text-align: left;
}

.video-reference-item img {
  width: 100%;
  aspect-ratio: 16 / 9;
  border-radius: 10px;
  object-fit: cover;
}

.video-reference-item span {
  font-weight: 700;
  color: var(--text-primary);
}

.video-reference-item small {
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.shared-grid {
  display: grid;
  gap: 16px;
}

.masonry-grid {
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  align-items: start;
}

.video-grid {
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
}

.media-card {
  position: relative;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 20px;
  background: #fff;
}

.media-card--image {
  break-inside: avoid;
  cursor: pointer;
}

.media-card--group {
  padding: 12px;
}

.media-image {
  aspect-ratio: auto;
  min-height: 180px;
  max-height: 420px;
}

.media-overlay-actions {
  position: absolute;
  inset: auto 12px 12px 12px;
  opacity: 0;
  transition: opacity 0.2s;
  justify-content: flex-end;
}

.media-card:hover .media-overlay-actions {
  opacity: 1;
}

.group-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
}

.group-image {
  border-radius: 12px;
  aspect-ratio: 16 / 9;
  cursor: pointer;
}

.group-badge {
  position: absolute;
  top: 12px;
  left: 12px;
  z-index: 1;
  padding: 4px 8px;
  border-radius: 999px;
  background: rgba(0, 0, 0, 0.72);
  color: #fff;
  font-size: 12px;
}

.media-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
}

.media-error-message {
  padding: 10px 12px 0;
  color: var(--el-color-danger);
  font-size: 12px;
  line-height: 1.5;
  word-break: break-word;
}

.media-video {
  width: 100%;
  aspect-ratio: 16 / 9;
  background: #000;
  display: block;
}

.placeholder,
.audio-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 180px;
  color: var(--text-secondary);
  background: var(--el-fill-color-light);
}

.reference-library-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
}

.reference-library-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--el-border-color);
  border-radius: 16px;
  padding: 8px;
  background: #fff;
  cursor: pointer;
}

.reference-library-item img,
.reference-library-item video {
  aspect-ratio: 1;
  border-radius: 12px;
}

@media (max-width: 1200px) {
  .tool-layout {
    grid-template-columns: 1fr;
  }
}

.page-container {
  --studio-bg: #070b12;
  --studio-panel: rgba(12, 18, 30, 0.88);
  --studio-panel-strong: rgba(17, 25, 40, 0.96);
  --studio-border: rgba(112, 168, 255, 0.18);
  --studio-border-hot: rgba(255, 47, 190, 0.42);
  --studio-text: #eef6ff;
  --studio-muted: #8ea4bd;
  --studio-cyan: #35d7ff;
  --studio-magenta: #ff2ec4;
  --studio-green: #45f0a4;
  min-height: 100vh;
  padding: 0 0 28px;
  background:
    radial-gradient(circle at 76% 12%, rgba(31, 216, 255, 0.18), transparent 34%),
    radial-gradient(circle at 16% 18%, rgba(255, 46, 196, 0.18), transparent 26%),
    linear-gradient(135deg, #070b12 0%, #0d1423 48%, #05070c 100%);
  color: var(--studio-text);
}

.content-wrapper {
  width: min(1840px, calc(100vw - 28px));
  margin: 0 auto;
}

.tool-header-left {
  color: var(--studio-text);
}

.tool-header-left .page-title h1 {
  color: var(--studio-text);
  letter-spacing: 0.02em;
}

.tool-header-left .subtitle,
.back-btn {
  color: var(--studio-muted);
}

.creative-workspace-shell {
  display: grid;
  gap: 18px;
}

.workspace-hero {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: stretch;
  justify-content: space-between;
  gap: 24px;
  padding: 22px 24px;
  border: 1px solid var(--studio-border);
  border-radius: 28px;
  background:
    linear-gradient(135deg, rgba(14, 22, 38, 0.92), rgba(11, 15, 26, 0.78)),
    radial-gradient(circle at 82% 30%, rgba(53, 215, 255, 0.18), transparent 34%);
  box-shadow: 0 24px 70px rgba(0, 0, 0, 0.36);
}

.workspace-hero::after {
  content: '';
  position: absolute;
  inset: auto 22px -48px auto;
  width: 240px;
  height: 120px;
  border-radius: 999px;
  background: rgba(255, 46, 196, 0.22);
  filter: blur(42px);
}

.eyebrow {
  margin: 0 0 8px;
  color: var(--studio-cyan);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.16em;
}

.workspace-hero h2 {
  margin: 0 0 8px;
  font-size: 28px;
  color: var(--studio-text);
}

.workspace-hero span {
  color: var(--studio-muted);
}

.workspace-metrics {
  z-index: 1;
  display: grid;
  grid-template-columns: repeat(3, minmax(104px, 1fr));
  gap: 12px;
  min-width: 380px;
}

.metric-card {
  display: grid;
  align-content: center;
  gap: 4px;
  padding: 14px 16px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.055);
  backdrop-filter: blur(18px);
}

.metric-card strong {
  font-size: 24px;
  color: var(--studio-text);
}

.metric-card span {
  color: var(--studio-muted);
  font-size: 12px;
}

.tool-layout {
  grid-template-columns: 390px minmax(0, 1fr);
  align-items: start;
}

.tool-form-card,
.tool-history-card {
  border: 1px solid var(--studio-border);
  border-radius: 28px;
  background: var(--studio-panel);
  box-shadow: 0 22px 70px rgba(0, 0, 0, 0.36);
  backdrop-filter: blur(22px);
}

.tool-form-card {
  position: sticky;
  top: 16px;
  overflow: hidden;
}

.tool-form-card::before {
  content: '';
  position: absolute;
  inset: 0 0 auto;
  height: 4px;
  background: linear-gradient(90deg, var(--studio-cyan), var(--studio-magenta));
}

.tool-form-card :deep(.el-card__body),
.tool-history-card :deep(.el-card__body),
.tool-history-card :deep(.el-card__header) {
  background: transparent;
  color: var(--studio-text);
}

.tool-form-card :deep(.el-form-item__label) {
  color: var(--studio-text);
  font-weight: 800;
}

.mode-switch {
  padding: 5px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.mode-button {
  color: var(--studio-muted);
}

.mode-button.is-active {
  color: #08111f;
  background: linear-gradient(135deg, #ffffff, #d9f8ff);
  box-shadow: 0 10px 26px rgba(53, 215, 255, 0.22);
}

.compact-reference-panel,
.reference-mention-menu,
.video-detail-prompt,
.video-reference-item,
.reference-library-item,
.media-card,
.ratio-option {
  border-color: var(--studio-border);
  background: rgba(255, 255, 255, 0.055);
  color: var(--studio-text);
}

.compact-reference-panel {
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.03);
}

.reference-tip,
.reference-count,
.prompt-mode-hint,
.media-meta,
.mention-name,
.reference-mention-chip small {
  color: var(--studio-muted);
}

.reference-count {
  padding: 3px 8px;
  border-radius: 999px;
  color: var(--studio-cyan);
  background: rgba(53, 215, 255, 0.1);
}

.reference-slot {
  flex-basis: 66px;
  height: 58px;
  border-color: rgba(53, 215, 255, 0.34);
  background: rgba(255, 255, 255, 0.04);
}

.reference-slot.is-active {
  border-color: var(--studio-magenta);
  box-shadow: 0 0 0 2px rgba(255, 46, 196, 0.18), 0 12px 28px rgba(255, 46, 196, 0.14);
}

.reference-slot-placeholder {
  color: var(--studio-cyan);
  background: linear-gradient(135deg, rgba(53, 215, 255, 0.08), rgba(255, 46, 196, 0.08));
}

.reference-slot-tag {
  right: 4px;
  max-width: calc(100% - 8px);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: rgba(3, 7, 12, 0.78);
}

.compact-reference-actions :deep(.el-button),
.prompt-toolbar-actions :deep(.el-button),
.media-inline-actions :deep(.el-button),
.media-overlay-actions :deep(.el-button) {
  border-color: rgba(255, 255, 255, 0.12);
  color: var(--studio-text);
  background: rgba(255, 255, 255, 0.08);
}

.prompt-chip,
.dice-btn {
  color: var(--studio-cyan);
  background: rgba(53, 215, 255, 0.1);
}

.prompt-reference-editor :deep(.el-textarea__inner),
.tool-form-card :deep(.el-input__wrapper),
.tool-form-card :deep(.el-select__wrapper) {
  border: 1px solid rgba(112, 168, 255, 0.18);
  border-radius: 16px;
  background: rgba(3, 8, 15, 0.72);
  box-shadow: none;
  color: var(--studio-text);
}

.prompt-reference-editor :deep(.el-textarea__inner) {
  min-height: 190px;
  line-height: 1.7;
}

.prompt-reference-editor :deep(.el-textarea__inner:focus),
.tool-form-card :deep(.el-input__wrapper.is-focus),
.tool-form-card :deep(.el-select__wrapper.is-focused) {
  border-color: var(--studio-magenta);
  box-shadow: 0 0 0 3px rgba(255, 46, 196, 0.12);
}

.reference-mention-menu {
  background: rgba(9, 14, 24, 0.96);
  box-shadow: 0 18px 54px rgba(0, 0, 0, 0.42);
}

.reference-mention-option,
.reference-mention-chip {
  border-color: rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.06);
  color: var(--studio-text);
}

.mention-token {
  color: var(--studio-cyan);
}

.ratio-option {
  color: var(--studio-muted);
}

.ratio-option.is-active {
  border-color: var(--studio-cyan);
  color: var(--studio-text);
  background: linear-gradient(135deg, rgba(53, 215, 255, 0.16), rgba(255, 46, 196, 0.1));
}

.tool-footer {
  position: sticky;
  bottom: 0;
  margin: 18px -20px -20px;
  padding: 16px 20px 20px;
  background: linear-gradient(180deg, rgba(12, 18, 30, 0), rgba(12, 18, 30, 0.98) 34%);
}

.cost-hint {
  color: var(--studio-muted);
}

.submit-btn {
  width: 180px;
  border: 0;
  border-radius: 16px;
  background: linear-gradient(135deg, var(--studio-magenta), #8d5cff);
  box-shadow: 0 16px 38px rgba(255, 46, 196, 0.32);
  font-weight: 900;
}

.history-header {
  color: var(--studio-text);
}

.history-filter-row :deep(.el-radio-button__inner),
.history-toggles :deep(.el-checkbox__label),
.history-header-actions :deep(.el-button) {
  border-color: rgba(255, 255, 255, 0.1);
  color: var(--studio-muted);
  background: rgba(255, 255, 255, 0.04);
}

.history-filter-row :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
  color: #06111e;
  background: linear-gradient(135deg, var(--studio-cyan), #b9f7ff);
  border-color: transparent;
  box-shadow: none;
}

.history-panel {
  min-height: 700px;
}

.media-card {
  overflow: hidden;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.055);
  box-shadow: 0 18px 52px rgba(0, 0, 0, 0.24);
  transition:
    border-color 0.22s ease,
    transform 0.22s ease,
    box-shadow 0.22s ease;
}

.media-card:hover {
  border-color: rgba(53, 215, 255, 0.48);
  transform: translateY(-3px);
  box-shadow: 0 24px 70px rgba(0, 0, 0, 0.38);
}

.video-grid {
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
}

.masonry-grid {
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
}

.media-card-footer {
  background: rgba(3, 8, 15, 0.44);
}

.media-video,
.media-image {
  filter: saturate(1.08) contrast(1.04);
}

.placeholder,
.audio-placeholder {
  color: var(--studio-muted);
  background: linear-gradient(135deg, rgba(53, 215, 255, 0.08), rgba(255, 46, 196, 0.08));
}

.media-error-message {
  color: #ff8a9d;
}

.reference-library-item {
  background: rgba(12, 18, 30, 0.94);
}

.video-detail-panel {
  color: var(--studio-text);
}

@media (max-width: 1200px) {
  .workspace-hero {
    flex-direction: column;
  }

  .workspace-metrics {
    min-width: 0;
  }

  .tool-form-card {
    position: static;
  }
}

@media (max-width: 760px) {
  .content-wrapper {
    width: min(100vw - 16px, 100%);
  }

  .workspace-metrics,
  .form-row.two-columns {
    grid-template-columns: 1fr;
  }
}
</style>
