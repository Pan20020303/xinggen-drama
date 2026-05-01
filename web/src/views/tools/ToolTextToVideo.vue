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

      <div class="tool-layout">
        <el-card class="tool-form-card" shadow="never">
          <div class="creator-panel-title">
            <button type="button" class="panel-back-mini" @click="router.push('/tools')">‹</button>
            <strong>文字转视频</strong>
            <el-button size="small" text class="tutorial-btn">教程</el-button>
          </div>
          <div class="mode-switch">
            <button
              type="button"
              class="mode-button"
              :class="{ 'is-active': generationMode === 'text' }"
              :disabled="!currentModelConfig.supportsText"
              @click="changeGenerationMode('text')"
            >
              <span class="mode-icon">T</span>
              <span class="mode-copy">
                <strong>起始/结束帧</strong>
                <small>文字生成视频</small>
              </span>
              文生视频
            </button>
            <button
              type="button"
              class="mode-button"
              :class="{ 'is-active': generationMode === 'image' }"
              :disabled="!currentModelConfig.supportsImageReference"
              @click="changeGenerationMode('image')"
            >
              <span class="mode-icon">R</span>
              <span class="mode-copy">
                <strong>参考文本</strong>
                <small>图片/视频参考</small>
              </span>
              图生视频
            </button>
          </div>

          <el-form label-position="top" @submit.prevent>
            <el-form-item
              v-if="generationMode === 'image' && currentModelConfig.supportsImageReference"
              class="panel-section reference-section"
              label="参考图"
              required
            >
              <div class="compact-reference-panel">
                <div class="reference-panel-header">
                  <span class="reference-tip">{{ referenceSupportText }}</span>
                  <span class="reference-count">{{ filledReferenceCount }}/{{ currentModelConfig.maxReferenceImages }}</span>
                </div>
                <div
                  class="reference-slot-carousel"
                  :class="{ 'has-scroll-controls': showReferenceScrollControls }"
                >
                  <button
                    v-if="showReferenceScrollControls"
                    type="button"
                    class="reference-scroll-btn"
                    aria-label="向左浏览参考素材"
                    @click="scrollReferenceSlots(-1)"
                  >
                    <el-icon><ArrowLeft /></el-icon>
                  </button>
                  <div ref="referenceSlotScrollerRef" class="reference-slot-row">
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
                      <div v-else-if="slot?.mediaType === 'audio'" class="reference-slot-audio">
                        <span>音频</span>
                      </div>
                      <img v-else-if="slot" :src="slot.previewUrl" class="reference-slot-image" />
                      <div v-else class="reference-slot-placeholder">
                        <el-icon><Plus /></el-icon>
                      </div>
                      <span v-if="slot" class="reference-slot-tag" :title="slot.name">
                        {{ formatReferenceDisplayName(slot, index) }}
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
                  <button
                    v-if="showReferenceScrollControls"
                    type="button"
                    class="reference-scroll-btn"
                    aria-label="向右浏览参考素材"
                    @click="scrollReferenceSlots(1)"
                  >
                    <el-icon><ArrowRight /></el-icon>
                  </button>
                </div>
                <div class="compact-reference-actions">
                  <el-button :loading="uploadingReference" @click="openReferencePicker">
                    {{ isCurrentModelReferenceToVideo ? '上传图片/视频/音频' : '上传图片' }}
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

            <el-form-item class="panel-section prompt-section" label="提示词" required>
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
                <div v-else class="prompt-mode-hint">可输入 @ 引用参考</div>
                <div class="prompt-toolbar-actions">
                  <el-button v-if="showPromptTemplates" circle class="dice-btn" @click="applyRandomPrompt">
                    <el-icon><Refresh /></el-icon>
                  </el-button>
                  <el-button v-else :icon="MagicStick" :loading="optimizingPrompt" @click="handleOptimizePrompt">
                    提示词优化
                  </el-button>
                  <el-button v-if="hasCreativeDraftContent" text type="danger" @click="clearCreativeDraft">
                    一键清空
                  </el-button>
                </div>
              </div>
              <div class="prompt-reference-editor">
                <el-input
                  ref="promptInputRef"
                  v-model="form.prompt"
                  type="textarea"
                  :rows="5"
                  :maxlength="USER_PROMPT_MAX_LENGTH"
                  show-word-limit
                  :placeholder="generationMode === 'image' ? '描述希望如何参考已有素材生成视频，可输入 @ 选择参考素材' : '描述你想生成的视频内容'"
                  @input="handlePromptInput"
                  @focus="handlePromptInput"
                  @blur="scheduleHideReferenceMentionMenu"
                />
                <div
                  v-if="showReferenceMentionMenu && filteredReferenceMentionOptions.length > 0"
                  class="reference-mention-menu"
                >
                  <div class="reference-mention-menu-title">
                    <span>选择参考素材</span>
                    <small>{{ filteredReferenceMentionOptions.length }} 个可用</small>
                  </div>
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
                    <div v-else-if="option.reference.mediaType === 'audio'" class="reference-mention-audio-thumb">音</div>
                    <img v-else :src="option.reference.previewUrl" :alt="option.reference.name" />
                    <span class="mention-main">
                      <strong>{{ option.displayName }}</strong>
                      <small>{{ getReferenceKindLabel(option.reference.mediaType) }}</small>
                    </span>
                    <span class="mention-name">{{ option.reference.name }}</span>
                    <span class="mention-index">#{{ option.index + 1 }}</span>
                    <span class="reference-mention-preview" aria-hidden="true">
                      <video
                        v-if="option.reference.mediaType === 'video'"
                        :src="option.reference.previewUrl"
                        muted
                        preload="metadata"
                      />
                      <div v-else-if="option.reference.mediaType === 'audio'" class="reference-mention-preview-audio">
                        音频参考
                      </div>
                      <img v-else :src="option.reference.previewUrl" :alt="option.reference.name" />
                      <em>{{ option.reference.name }}</em>
                    </span>
                  </button>
                </div>
                <div
                  v-if="generationMode === 'image' && referenceMentionOptions.length > 0"
                  class="reference-mention-hint"
                >
                  <span>输入 @ 引用参考：</span>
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
                    <div v-else-if="option.reference.mediaType === 'audio'" class="reference-mention-audio-thumb">音</div>
                    <img v-else :src="option.reference.previewUrl" :alt="option.reference.name" />
                    <span>@{{ option.displayName }}</span>
                    <span class="reference-mention-preview chip-preview" aria-hidden="true">
                      <video
                        v-if="option.reference.mediaType === 'video'"
                        :src="option.reference.previewUrl"
                        muted
                        preload="metadata"
                      />
                      <div v-else-if="option.reference.mediaType === 'audio'" class="reference-mention-preview-audio">
                        音频参考
                      </div>
                      <img v-else :src="option.reference.previewUrl" :alt="option.reference.name" />
                      <em>{{ option.reference.name }}</em>
                    </span>
                  </button>
                </div>
              </div>
            </el-form-item>

            <el-form-item class="panel-section model-section" label="模型">
              <button type="button" class="model-select-card" @click="showModelDrawer = true">
                <span class="model-select-icon" :class="getModelIconClass(currentModelConfig)">
                  <span class="provider-icon-shape" aria-hidden="true"></span>
                </span>
                <span class="model-select-copy">
                  <strong>{{ currentModelConfig.label }}</strong>
                  <small>{{ getModelSubtitle(currentModelConfig) }}</small>
                </span>
                <span class="model-select-arrow">›</span>
              </button>
            </el-form-item>

            <el-form-item class="panel-section output-trigger-section" label="输出">
              <el-popover
                v-model:visible="showOutputSettingsPopover"
                trigger="click"
                placement="right-start"
                :width="500"
                popper-class="output-settings-popper"
              >
                <template #reference>
                  <button type="button" class="output-trigger-card">
                    <span class="output-trigger-icon">
                      <span></span>
                    </span>
                    <span class="output-trigger-copy">
                      <small>输出</small>
                      <strong>{{ outputSummary }}</strong>
                    </span>
                    <span class="output-trigger-arrow">›</span>
                  </button>
                </template>
                <div class="output-popup-panel">
                  <h3>输出</h3>
                  <div class="output-control">
                    <div class="output-label">视频比例</div>
                    <div class="output-segment ratio-segment">
                      <button
                        v-for="ratio in currentAspectRatioOptions"
                        :key="ratio"
                        type="button"
                        class="output-option ratio-output-option"
                        :class="{ 'is-active': form.aspectRatio === ratio }"
                        @click="form.aspectRatio = ratio"
                      >
                        <span class="ratio-icon" :class="`ratio-icon-${ratio.replace(':', '-')}`"></span>
                        <span>{{ ratio }}</span>
                      </button>
                    </div>
                  </div>
                  <div class="output-control">
                    <div class="output-label">清晰度</div>
                    <div class="output-segment">
                      <button
                        v-for="option in currentModelConfig.resolutionOptions"
                        :key="option"
                        type="button"
                        class="output-option"
                        :class="{ 'is-active': form.resolution === option }"
                        @click="form.resolution = option"
                      >
                        {{ option }}
                      </button>
                    </div>
                  </div>
                  <div class="output-control">
                    <div class="output-label output-label-row">
                      <span>时长</span>
                      <strong>{{ form.duration === -1 ? '智能' : `${form.duration}s` }}</strong>
                    </div>
                    <el-slider
                      v-model="form.duration"
                      class="duration-slider"
                      :min="durationSliderMin"
                      :max="durationSliderMax"
                      :step="1"
                      :disabled="durationSliderDisabled"
                      :show-tooltip="false"
                      @change="snapDurationToAllowed"
                    />
                  </div>
                </div>
              </el-popover>
            </el-form-item>

            <div class="form-row two-columns panel-section motion-section">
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
                  @click="openImagePreview(getImageUrl(item.asset))"
                >
                  <img
                    :src="getImageUrl(item.asset)"
                    class="media-image"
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
                  @click="openImagePreview(getImageUrl(item.image))"
                >
                  <img
                    :src="getImageUrl(item.image)"
                    class="media-image"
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
              <article v-for="video in displayVideoItems" :key="String(video.id)" class="media-card media-card--video" @click="openVideoDetail(video)">
                <video
                  v-if="hasVideo(video)"
                  :src="getVideoUrl(video)"
                  class="media-video"
                  muted
                  playsinline
                  loop
                  preload="metadata"
                  @mouseenter="playPreviewVideo"
                  @mouseleave="pausePreviewVideo"
                />
                <div v-else class="media-video placeholder">{{ resolveVideoStatus(video) }}</div>
                <div v-if="isFailedGeneratedVideo(video)" class="media-error-message">
                  {{ resolveVideoError(video) }}
                </div>
                <span class="media-status-pill">{{ resolveVideoStatus(video) }}</span>
                <div class="media-card-footer">
                  <span class="media-meta">{{ formatTime(video.created_at) }}</span>
                  <div class="media-inline-actions">
                    <el-button size="small" @click="openVideoDetail(video)">详情</el-button>
                    <el-button
                      v-if="isGeneratedVideo(video)"
                      size="small"
                      @click.stop="reuseVideoPromptAndReferences(video as VideoGeneration)"
                    >
                      复用提示词
                    </el-button>
                    <el-button v-if="isAssetVideo(video)" size="small" circle @click.stop="toggleFavorite(video as Asset)">
                      <el-icon><Star /></el-icon>
                    </el-button>
                    <el-button
                      v-if="supportsRichMediaReferences && hasVideo(video)"
                      size="small"
                      @click.stop="useVideoAsReference(video)"
                    >
                      用作参考视频
                    </el-button>
                    <el-button
                      v-if="!importedVideoIds.has(String(video.id)) && resolveVideoStatus(video) === '已完成'"
                      size="small"
                      @click.stop="importGeneratedVideo(video as VideoGeneration)"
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

    <el-dialog v-model="showReferenceDialog" :title="isCurrentModelReferenceToVideo ? '从素材库选择参考素材' : '从素材库选择图片素材'" width="780px">
      <div class="reference-library-toolbar">
        <el-radio-group v-model="referenceLibraryScope" size="small" @change="handleReferenceScopeChange">
          <el-radio-button label="mine">我的素材</el-radio-button>
          <el-radio-button label="team">团队素材</el-radio-button>
        </el-radio-group>
        <el-select
          v-if="referenceLibraryScope === 'team'"
          v-model="selectedReferenceTeamId"
          size="small"
          class="reference-team-select"
          placeholder="选择团队"
          @change="loadReferenceAssets"
        >
          <el-option
            v-for="member in teamMemberships"
            :key="member.team_id"
            :label="member.team?.name || `团队 ${member.team_id}`"
            :value="member.team_id"
          />
        </el-select>
        <span class="reference-selected-count">已选 {{ selectedReferenceAssetIds.length }}/{{ remainingReferenceSlots }}</span>
      </div>
      <div class="reference-library-grid" v-loading="referenceLibraryLoading">
        <button
          v-for="asset in materialImageAssets"
          :key="asset.id"
          type="button"
          class="reference-library-item"
          :class="{ 'is-selected': isReferenceAssetSelected(asset) }"
          @click="toggleReferenceAssetSelection(asset)"
        >
          <video v-if="asset.type === 'video'" :src="getVideoUrl(asset)" muted preload="metadata" />
          <div v-else-if="asset.type === 'audio'" class="reference-library-audio">
            <span>音频</span>
          </div>
          <img v-else :src="getImageUrl(asset)" @error="markAssetImageBroken(asset)" />
          <span class="reference-checkmark">
            <el-icon><Check /></el-icon>
          </span>
          <span>{{ asset.name }}</span>
          <small>{{ asset.team_id ? '团队素材' : '我的素材' }}</small>
        </button>
      </div>
      <template #footer>
        <div class="reference-dialog-footer">
          <el-button @click="showReferenceDialog = false">取消</el-button>
          <el-button type="primary" :disabled="selectedReferenceAssetIds.length === 0" @click="confirmReferenceAssetSelection">
            添加已选
          </el-button>
        </div>
      </template>
    </el-dialog>

    <el-drawer
      v-model="showModelDrawer"
      custom-class="model-drawer"
      direction="rtl"
      size="720px"
      :with-header="false"
    >
      <div class="model-drawer-shell">
        <header class="model-drawer-header">
          <div>
            <h2>模型</h2>
            <p>选择更适合当前视频任务的生成模型。</p>
          </div>
          <button type="button" class="drawer-close-btn" @click="showModelDrawer = false">
            <el-icon><Close /></el-icon>
          </button>
        </header>

        <section class="featured-model-strip">
          <button
            v-for="model in featuredVideoModels"
            :key="`featured-${model.id}`"
            type="button"
            class="featured-model-card"
            :class="{ 'is-active': model.id === form.model }"
            :style="{ '--model-accent': getModelAccent(model), '--model-art': getModelArtwork(model) }"
            @click="selectModel(model)"
          >
            <span class="featured-model-visual"></span>
            <strong>{{ getModelDisplayName(model) }}</strong>
            <small>{{ getModelSubtitle(model) }}</small>
          </button>
        </section>

        <section class="model-filter-bar">
          <button class="model-pill" type="button" @click="resetModelFilters">所有型号</button>
          <el-select v-model="modelProviderFilter" size="small" class="model-filter-select" placeholder="所有供应商">
            <el-option label="所有供应商" value="" />
            <el-option
              v-for="provider in availableModelProviders"
              :key="provider"
              :label="provider"
              :value="provider"
            />
          </el-select>
          <el-select v-model="modelCapabilityFilter" size="small" class="model-filter-select" placeholder="所有功能">
            <el-option label="所有功能" value="" />
            <el-option label="文生视频" value="text" />
            <el-option label="图生视频" value="image" />
            <el-option label="带声音" value="audio" />
            <el-option label="水印控制" value="watermark" />
          </el-select>
          <el-input
            v-model="modelSearchKeyword"
            size="small"
            class="model-search"
            clearable
            placeholder="搜索"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </section>

        <section class="model-list">
          <button
            v-for="model in filteredVideoModels"
            :key="model.id"
            type="button"
            class="model-row"
            :class="{ 'is-active': model.id === form.model }"
            @click="selectModel(model)"
          >
            <span class="model-row-icon" :class="getModelIconClass(model)">
              <span class="provider-icon-shape" aria-hidden="true"></span>
            </span>
            <span class="model-row-copy">
              <strong>
                {{ getModelDisplayName(model) }}
                <em v-if="isNewModel(model)">新的</em>
              </strong>
              <small>{{ getModelSubtitle(model) }}</small>
            </span>
            <span class="model-row-tags">
              <i v-for="tag in getModelCapabilityTags(model)" :key="`${model.id}-${tag}`">{{ tag }}</i>
            </span>
          </button>

          <el-empty v-if="filteredVideoModels.length === 0" description="没有找到匹配的模型" />
        </section>
      </div>
    </el-drawer>

    <el-dialog
      v-model="showImagePreviewDialog"
      width="92vw"
      class="media-inspector-dialog"
      :show-close="false"
      append-to-body
    >
      <div v-if="currentImagePreviewUrl" class="media-inspector">
        <button class="media-nav media-nav--prev" type="button" @click="moveImagePreview(-1)">‹</button>
        <main class="media-stage">
          <img :src="currentImagePreviewUrl" class="media-stage-image" />
        </main>
        <aside class="media-info-panel">
          <div class="media-top-actions">
            <button type="button" @click="downloadMediaUrl(currentImagePreviewUrl, `image-${imagePreviewIndex + 1}.png`)">下载</button>
            <button type="button" @click="showImagePreviewDialog = false">关闭</button>
          </div>
          <section>
            <p class="media-label">PROMPT</p>
            <strong>图片预览</strong>
          </section>
          <section>
            <p class="media-label">SETTINGS</p>
            <div class="media-chip-row">
              <span>Image</span>
              <span>{{ imagePreviewIndex + 1 }} / {{ activeImagePreviewUrls.length }}</span>
            </div>
          </section>
        </aside>
        <button class="media-nav media-nav--next" type="button" @click="moveImagePreview(1)">›</button>
      </div>
    </el-dialog>

    <el-dialog
      v-model="showVideoDetailDialog"
      width="92vw"
      class="media-inspector-dialog video-inspector-dialog"
      :show-close="false"
      append-to-body
    >
      <div v-if="selectedVideoDetail" class="video-detail-panel">
        <button class="video-detail-close" type="button" @click="showVideoDetailDialog = false">关闭</button>
        <button
          v-if="hasVideo(selectedVideoDetail)"
          class="video-detail-download"
          type="button"
          @click="downloadDetailVideo(selectedVideoDetail)"
        >
          下载视频
        </button>
        <video
          v-if="hasVideo(selectedVideoDetail)"
          :src="getVideoUrl(selectedVideoDetail)"
          class="video-detail-preview"
          controls
          preload="metadata"
        />
        <div class="video-detail-section">
          <div class="video-detail-section-title">
            <h3>基础信息</h3>
            <el-button
              v-if="hasVideo(selectedVideoDetail)"
              class="video-detail-inline-download"
              type="primary"
              size="small"
              plain
              @click="downloadDetailVideo(selectedVideoDetail)"
            >
              下载视频
            </el-button>
          </div>
          <div class="video-detail-grid">
            <span>状态：{{ resolveVideoStatus(selectedVideoDetail) }}</span>
            <span>模型：{{ isGeneratedVideo(selectedVideoDetail) ? videoModelDisplayName(selectedVideoDetail.model) || '-' : '素材视频' }}</span>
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
          <h3>参考素材</h3>
          <div v-if="resolveVideoReferenceItems(selectedVideoDetail).length > 0" class="video-reference-grid">
            <button
              v-for="reference in resolveVideoReferenceItems(selectedVideoDetail)"
              :key="reference.key"
              type="button"
              class="video-reference-item"
              @click="reference.mediaType !== 'audio' && !isReferenceVideoUrl(reference.url) && openImagePreview(reference.url)"
            >
              <video v-if="reference.mediaType === 'video' || isReferenceVideoUrl(reference.url)" :src="reference.url" muted controls preload="metadata" />
              <div v-else-if="reference.mediaType === 'audio'" class="video-reference-audio">音频参考</div>
              <img v-else :src="reference.url" />
              <span>{{ reference.label }}</span>
              <small v-if="reference.alias">{{ reference.alias }}</small>
            </button>
          </div>
          <el-empty v-else description="暂无参考素材信息" />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, ArrowRight, Check, Close, Delete, MagicStick, Plus, Refresh, Search, Star } from '@element-plus/icons-vue'
import { AppHeader } from '@/components/common'
import { useAuthStore } from '@/stores/auth'
import { usePricingStore } from '@/stores/pricing'
import { assetAPI } from '@/api/asset'
import { teamAPI, type TeamMember } from '@/api/team'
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
  displayName: string
  canonicalName: string
}

type VideoReferenceDetailItem = {
  key: string
  url: string
  label: string
  alias?: string
  mediaType?: ReferenceSource['mediaType']
}

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const pricingStore = usePricingStore()
const initialVideoModel = VIDEO_TOOL_MODELS[0]
const VIDEO_TOOL_DRAFT_KEY_PREFIX = 'xinggen:tool-text-to-video:draft'
const USER_PROMPT_MAX_LENGTH = 2000
const GENERATION_PROMPT_MAX_LENGTH = 5000
let draftSaveTimer: number | undefined

type PersistedReferenceSource = Pick<ReferenceSource, 'name' | 'url' | 'localPath' | 'previewUrl' | 'mediaType' | 'sourceType' | 'sourceId'>

type VideoToolDraftForm = {
  prompt?: string
  model?: string
  duration?: number
  resolution?: string
  aspectRatio?: string
  motionLevel?: number
  cameraMotion?: string
  generateAudio?: boolean
  watermark?: boolean
}

type VideoToolDraft = {
  generationMode?: VideoGenerationMode
  form?: VideoToolDraftForm
  references?: Array<PersistedReferenceSource | null>
  activeReferenceSlot?: number
  updatedAt?: string
}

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
const referenceLibraryScope = ref<'mine' | 'team'>('mine')
const teamMemberships = ref<TeamMember[]>([])
const selectedReferenceTeamId = ref<number | null>(null)
const selectedReferenceAssetIds = ref<string[]>([])
const bulkDeleting = ref(false)
const referenceInputRef = ref<HTMLInputElement | null>(null)
const promptInputRef = ref<{ textarea?: HTMLTextAreaElement } | null>(null)
const referenceSlotScrollerRef = ref<HTMLElement | null>(null)
const refreshTimer = ref<number | null>(null)
const selectedReferences = ref<Array<ReferenceSource | null>>([])
const activeReferenceSlot = ref(0)
const showReferenceMentionMenu = ref(false)
const referenceMentionStart = ref(-1)
const referenceMentionSearch = ref('')
const showImagePreviewDialog = ref(false)
const imagePreviewIndex = ref(0)
const customImagePreviewUrls = ref<string[]>([])
const showVideoDetailDialog = ref(false)
const selectedVideoDetail = ref<Asset | VideoGeneration | null>(null)
const showModelDrawer = ref(false)
const showOutputSettingsPopover = ref(false)
const modelSearchKeyword = ref('')
const modelProviderFilter = ref('')
const modelCapabilityFilter = ref('')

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
const videoModelDisplayName = (modelId?: string) => {
  if (!modelId) return ''
  return getModelDisplayName(getVideoToolModelConfig(modelId, availableVideoModels.value))
}
const isCurrentModelReferenceToVideo = computed(() => form.model.toLowerCase().includes('r2v'))
const isCurrentModelSeedance20 = computed(() => {
  const model = form.model.toLowerCase()
  return (
    model.includes('seedance-2-0') ||
    model.includes('seedance-2.0') ||
    model.includes('seedance2.0') ||
    model.includes('seedance20')
  )
})
const supportsRichMediaReferences = computed(() => isCurrentModelReferenceToVideo.value || isCurrentModelSeedance20.value)
const AUDIO_FILE_EXT_RE = /\.(mp3|wav|m4a|aac|ogg|oga|flac|amr)$/i
const getReferenceKindLabel = (mediaType?: ReferenceSource['mediaType']) => {
  if (mediaType === 'video') return '参考视频'
  if (mediaType === 'audio') return '音频参考'
  return '参考图'
}
const getReferenceDisplayPrefix = (mediaType?: ReferenceSource['mediaType']) => {
  if (mediaType === 'video') return 'video'
  if (mediaType === 'audio') return 'audio'
  return 'image'
}
const formatReferenceDisplayName = (reference: ReferenceSource, index: number) =>
  `${getReferenceDisplayPrefix(reference.mediaType)}${index + 1}`
const isAudioFile = (file: File) => file.type.startsWith('audio/') || AUDIO_FILE_EXT_RE.test(file.name)
const referenceUploadAccept = computed(() =>
  supportsRichMediaReferences.value
    ? 'image/png,image/jpeg,image/webp,video/mp4,video/quicktime,video/webm,audio/mpeg,audio/wav,audio/x-wav,audio/mp4,audio/aac,audio/ogg,audio/flac'
    : 'image/png,image/jpeg,image/webp'
)
const currentAspectRatioOptions = computed(() => currentModelConfig.value.aspectRatioOptions)
const numericDurationOptions = computed(() =>
  currentModelConfig.value.durationOptions.filter((item) => item > 0).sort((a, b) => a - b)
)
const durationSliderMin = computed(() => numericDurationOptions.value[0] || 1)
const durationSliderMax = computed(() => numericDurationOptions.value[numericDurationOptions.value.length - 1] || durationSliderMin.value)
const durationSliderDisabled = computed(() => numericDurationOptions.value.length <= 1)
const outputSummary = computed(() => `${form.aspectRatio} | ${form.resolution} | ${form.duration === -1 ? '智能' : `${form.duration}s`}`)
const referenceSlots = computed(() => createReferenceSlots(selectedReferences.value, currentModelConfig.value.maxReferenceImages))
const filledReferenceCount = computed(() => referenceSlots.value.filter(Boolean).length)
const remainingReferenceSlots = computed(() => Math.max(currentModelConfig.value.maxReferenceImages - filledReferenceCount.value, 0))
const showReferenceScrollControls = computed(() => currentModelConfig.value.maxReferenceImages > 4 || referenceSlots.value.length > 4)
const hasCreativeDraftContent = computed(() => form.prompt.trim().length > 0 || filledReferenceCount.value > 0)
const showPromptTemplates = computed(() => generationMode.value === 'text')
const availableModelProviders = computed(() =>
  Array.from(new Set(availableVideoModels.value.map((model) => model.provider).filter(Boolean))).sort()
)
const featuredVideoModels = computed(() => availableVideoModels.value.slice(0, 3))
const filteredVideoModels = computed(() => {
  const keyword = modelSearchKeyword.value.trim().toLowerCase()
  return availableVideoModels.value.filter((model) => {
    const matchesKeyword = !keyword || `${model.label} ${model.id} ${model.provider}`.toLowerCase().includes(keyword)
    const matchesProvider = !modelProviderFilter.value || model.provider === modelProviderFilter.value
    const matchesCapability =
      !modelCapabilityFilter.value ||
      (modelCapabilityFilter.value === 'text' && model.supportsText) ||
      (modelCapabilityFilter.value === 'image' && model.supportsImageReference) ||
      (modelCapabilityFilter.value === 'audio' && model.supportsAudioToggle) ||
      (modelCapabilityFilter.value === 'watermark' && model.supportsWatermarkToggle)
    return matchesKeyword && matchesProvider && matchesCapability
  })
})
const buildReferenceMentionName = (reference: ReferenceSource, index: number) => {
  const name = reference.name.trim().replace(/^@+/, '')
  return name || `${getReferenceKindLabel(reference.mediaType)}${index + 1}`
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
      const displayName = formatReferenceDisplayName(reference, index)

      return {
        index,
        reference,
        label: `${getReferenceKindLabel(reference.mediaType)}${index + 1}`,
        token: `@${displayName}`,
        displayName,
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
  if (isCurrentModelSeedance20.value) return '当前模型支持 0-9 张参考图、0-3 个参考视频、0-3 段参考音频'
  if (isCurrentModelReferenceToVideo.value) return `当前模型支持 1-${max} 个参考图/视频，可附带音频参考`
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

const providerNameMap: Record<string, string> = {
  aliyun: '万相',
  dashscope: '万相',
  doubao: '种子舞',
  volcengine: '种子舞',
  volces: '种子舞',
  openai: 'OpenAI',
  runway: 'Runway',
  pika: 'Pika',
  minimax: '海螺'
}

const getModelDisplayName = (model: VideoToolModelConfig) => {
  return model.label || model.id
}

const getModelSubtitle = (model: VideoToolModelConfig) => {
  const providerName = providerNameMap[model.provider.toLowerCase()] || model.provider
  const parts = [
    providerName,
    model.supportsText ? '文生' : '',
    model.supportsImageReference ? `参考${model.maxReferenceImages || 1}张` : '',
    model.supportsAudioToggle ? '带声音' : '',
    model.resolutionOptions.join('-'),
    `${model.durationOptions[0]}-${model.durationOptions[model.durationOptions.length - 1]}秒`
  ].filter(Boolean)
  return parts.join(' · ')
}

const getModelIconKind = (model: VideoToolModelConfig) => {
  const normalized = model.id.toLowerCase()
  const provider = model.provider.toLowerCase()
  if (normalized.includes('wan') || provider.includes('aliyun') || provider.includes('dashscope')) return 'wan'
  if (normalized.includes('seedance') || normalized.includes('doubao-seedance') || provider.includes('doubao') || provider.includes('volc')) return 'seedance'
  return 'default'
}

const getModelIconClass = (model: VideoToolModelConfig) => `is-${getModelIconKind(model)}`

const getModelAccent = (model: VideoToolModelConfig) => {
  const provider = model.provider.toLowerCase()
  if (provider.includes('aliyun') || provider.includes('dashscope') || model.id.toLowerCase().startsWith('wan')) {
    return 'linear-gradient(135deg, #7c3aed, #22d3ee)'
  }
  if (provider.includes('doubao') || provider.includes('volc')) {
    return 'linear-gradient(135deg, #0ea5e9, #2563eb)'
  }
  if (provider.includes('openai') || model.id.toLowerCase().includes('sora')) {
    return 'linear-gradient(135deg, #10b981, #111827)'
  }
  return 'linear-gradient(135deg, #ff36bf, #7c5cff)'
}

const getModelArtwork = (model: VideoToolModelConfig) => {
  const normalized = model.id.toLowerCase()
  const provider = model.provider.toLowerCase()
  if (normalized.includes('wan') || provider.includes('aliyun') || provider.includes('dashscope')) {
    return 'linear-gradient(135deg, rgba(232, 239, 255, 0.96), rgba(198, 224, 255, 0.88) 38%, rgba(129, 140, 248, 0.82)), radial-gradient(circle at 78% 22%, rgba(255, 255, 255, 0.9), transparent 18%), linear-gradient(22deg, transparent 46%, rgba(59, 130, 246, 0.18) 47%, transparent 58%)'
  }
  if (normalized.includes('seedance') || normalized.includes('doubao-seedance') || provider.includes('doubao') || provider.includes('volc')) {
    return 'linear-gradient(135deg, rgba(240, 249, 255, 0.96), rgba(186, 230, 253, 0.9) 44%, rgba(14, 165, 233, 0.8)), radial-gradient(circle at 70% 24%, rgba(255, 255, 255, 0.92), transparent 17%), linear-gradient(160deg, transparent 38%, rgba(14, 116, 144, 0.2) 39%, transparent 54%)'
  }
  return 'linear-gradient(135deg, rgba(248, 250, 252, 0.96), rgba(226, 232, 240, 0.92) 42%, rgba(148, 163, 184, 0.78)), radial-gradient(circle at 72% 26%, rgba(255, 255, 255, 0.88), transparent 18%)'
}

const getModelCapabilityTags = (model: VideoToolModelConfig) => {
  const tags: string[] = []
  if (model.supportsImageReference) tags.push('参考')
  if (model.supportsText) tags.push('起始/结束')
  if (model.supportsAudioToggle) tags.push('带声音')
  if (model.supportsWatermarkToggle) tags.push('水印')
  tags.push(model.resolutionOptions.join('-'))
  tags.push(`${model.durationOptions[0]}-${model.durationOptions[model.durationOptions.length - 1]}秒`)
  return tags
}

const isNewModel = (model: VideoToolModelConfig) => {
  const normalized = model.id.toLowerCase()
  return normalized.includes('2.7') || normalized.includes('3') || normalized.includes('251215')
}

const selectModel = (model: VideoToolModelConfig) => {
  form.model = model.id
  showModelDrawer.value = false
}

const resetModelFilters = () => {
  modelSearchKeyword.value = ''
  modelProviderFilter.value = ''
  modelCapabilityFilter.value = ''
}

const snapDurationToAllowed = (value?: number | number[]) => {
  const options = numericDurationOptions.value
  if (options.length === 0) return
  const rawValue = Array.isArray(value) ? value[0] : value
  const current = typeof rawValue === 'number' ? rawValue : form.duration
  form.duration = options.reduce((nearest, option) =>
    Math.abs(option - current) < Math.abs(nearest - current) ? option : nearest
  , options[0])
}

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

const imagePreviewUrls = computed(() => {
  const urls = displayImageItems.value.flatMap((item) => {
    if (item.kind === 'asset') return [getImageUrl(item.asset)]
    if (item.kind === 'generated') return [getImageUrl(item.image)]
    return item.images.map((image) => getImageUrl(image))
  })
  return Array.from(new Set(urls.filter(Boolean)))
})
const activeImagePreviewUrls = computed(() =>
  customImagePreviewUrls.value.length > 0 ? customImagePreviewUrls.value : imagePreviewUrls.value
)
const currentImagePreviewUrl = computed(() => activeImagePreviewUrls.value[imagePreviewIndex.value] || '')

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

const getDraftStorageKey = () => {
  const identity = authStore.user?.id || authStore.user?.email || 'anonymous'
  return `${VIDEO_TOOL_DRAFT_KEY_PREFIX}:${identity}`
}

const normalizePersistedReference = (reference?: PersistedReferenceSource | null): ReferenceSource | null => {
  if (!reference) return null
  const mediaType = reference.mediaType === 'video' || reference.mediaType === 'audio' ? reference.mediaType : 'image'
  const previewUrl = mediaType === 'audio' ? '' : fixImageUrl(reference.previewUrl || reference.localPath || reference.url || '')
  const url = fixImageUrl(reference.url || reference.localPath || reference.previewUrl || '')
  if (!url || (!previewUrl && mediaType !== 'audio')) return null
  return {
    name: String(reference.name || getReferenceKindLabel(mediaType)),
    url: url || previewUrl,
    localPath: reference.localPath,
    previewUrl: previewUrl || url,
    mediaType,
    sourceType: reference.sourceType,
    sourceId: reference.sourceId
  }
}

const persistToolDraft = () => {
  if (!hasCreativeDraftContent.value) {
    localStorage.removeItem(getDraftStorageKey())
    return
  }

  const references = selectedReferences.value.map((reference) =>
    reference
      ? {
          name: reference.name,
          url: reference.url,
          localPath: reference.localPath,
          previewUrl: reference.previewUrl,
          mediaType: reference.mediaType,
          sourceType: reference.sourceType,
          sourceId: reference.sourceId
        }
      : null
  )

  const draft: VideoToolDraft = {
    generationMode: generationMode.value,
    form: {
      prompt: form.prompt,
      model: form.model,
      duration: form.duration,
      resolution: form.resolution,
      aspectRatio: form.aspectRatio,
      motionLevel: form.motionLevel,
      cameraMotion: form.cameraMotion,
      generateAudio: form.generateAudio,
      watermark: form.watermark
    },
    references,
    activeReferenceSlot: activeReferenceSlot.value,
    updatedAt: new Date().toISOString()
  }

  localStorage.setItem(getDraftStorageKey(), JSON.stringify(draft))
}

const schedulePersistToolDraft = () => {
  if (draftSaveTimer) {
    window.clearTimeout(draftSaveTimer)
  }
  draftSaveTimer = window.setTimeout(persistToolDraft, 250)
}

const clearToolDraftStorage = () => {
  if (draftSaveTimer) {
    window.clearTimeout(draftSaveTimer)
    draftSaveTimer = undefined
  }
  localStorage.removeItem(getDraftStorageKey())
}

const restoreToolDraft = () => {
  const raw = localStorage.getItem(getDraftStorageKey())
  if (!raw) return
  try {
    const draft = JSON.parse(raw) as VideoToolDraft
    if (draft.generationMode === 'text' || draft.generationMode === 'image') {
      generationMode.value = draft.generationMode
    }

    const savedForm = draft.form || {}
    if (typeof savedForm.prompt === 'string') form.prompt = savedForm.prompt
    if (typeof savedForm.model === 'string') form.model = savedForm.model
    if (typeof savedForm.duration === 'number') form.duration = savedForm.duration
    if (typeof savedForm.resolution === 'string') form.resolution = savedForm.resolution
    if (typeof savedForm.aspectRatio === 'string') form.aspectRatio = savedForm.aspectRatio
    if (typeof savedForm.motionLevel === 'number') form.motionLevel = savedForm.motionLevel
    if (typeof savedForm.cameraMotion === 'string') form.cameraMotion = savedForm.cameraMotion
    if (typeof savedForm.generateAudio === 'boolean') form.generateAudio = savedForm.generateAudio
    if (typeof savedForm.watermark === 'boolean') form.watermark = savedForm.watermark

    if (Array.isArray(draft.references)) {
      selectedReferences.value = draft.references.map(normalizePersistedReference)
    }
    if (typeof draft.activeReferenceSlot === 'number') {
      activeReferenceSlot.value = Math.max(0, draft.activeReferenceSlot)
    }
  } catch {
    localStorage.removeItem(getDraftStorageKey())
  }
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
  if (!model.durationOptions.includes(form.duration) || form.duration <= 0) {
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
  scrollReferenceSlotIntoView(activeReferenceSlot.value)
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
  clearToolDraftStorage()
}

const openReferencePicker = () => referenceInputRef.value?.click()
const openImagePreview = (url: string) => {
  if (!url) return
  const baseUrls = imagePreviewUrls.value.length > 0 ? imagePreviewUrls.value : [url]
  const urls = baseUrls.includes(url) ? baseUrls : [url, ...baseUrls]
  customImagePreviewUrls.value = urls
  imagePreviewIndex.value = Math.max(urls.indexOf(url), 0)
  showImagePreviewDialog.value = true
}
const moveImagePreview = (step: number) => {
  const total = activeImagePreviewUrls.value.length
  if (total === 0) return
  imagePreviewIndex.value = (imagePreviewIndex.value + step + total) % total
}
const playPreviewVideo = (event: MouseEvent) => {
  const video = event.currentTarget as HTMLVideoElement | null
  if (!video) return
  video.play().catch(() => undefined)
}
const pausePreviewVideo = (event: MouseEvent) => {
  const video = event.currentTarget as HTMLVideoElement | null
  if (!video) return
  video.pause()
}
const scrollReferenceSlots = (direction: -1 | 1) => {
  const scroller = referenceSlotScrollerRef.value
  if (!scroller) return
  scroller.scrollBy({
    left: direction * Math.max(160, Math.round(scroller.clientWidth * 0.75)),
    behavior: 'smooth'
  })
}
const scrollReferenceSlotIntoView = (index: number) => {
  void nextTick(() => {
    const scroller = referenceSlotScrollerRef.value
    const slot = scroller?.querySelectorAll<HTMLElement>('.reference-slot')[index]
    slot?.scrollIntoView({ behavior: 'smooth', block: 'nearest', inline: 'center' })
  })
}
const handleReferenceSlotClick = (index: number) => {
  activeReferenceSlot.value = index
  scrollReferenceSlotIntoView(index)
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
const clearCreativeDraft = () => {
  form.prompt = ''
  selectedReferences.value = Array.from({ length: currentModelConfig.value.maxReferenceImages }, () => null)
  activeReferenceSlot.value = 0
  hideReferenceMentionMenu()
  clearToolDraftStorage()
  ElMessage.success('已清空提示词和参考素材')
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
  const insertedText = `${needsLeadingSpace ? ' ' : ''}@${option.displayName}${needsTrailingSpace ? ' ' : ' '}`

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
const buildReferenceMapForGeneration = () => {
  return referenceMentionOptions.value.map((option) => ({
    alias: option.token,
    canonical_name: option.canonicalName,
    display_name: option.displayName,
    image_key: `image_${option.index + 1}`,
    media_key: `${getReferenceDisplayPrefix(option.reference.mediaType)}_${option.index + 1}`,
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
  return form.prompt.trim()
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
const formatVideoErrorMessage = (message?: string) => {
  const raw = message?.trim()
  if (!raw) return '视频生成失败，请检查模型配置后重试'
  const lowered = raw.toLowerCase()
  if (
    lowered.includes('inappropriate content') ||
    lowered.includes('sensitive content') ||
    lowered.includes('content policy') ||
    lowered.includes('risk control')
  ) {
    return '生成结果触发了供应商内容安全拦截。请调整提示词或参考图，避免血腥、暴力、色情、未成年人、真实人物敏感描写等内容后重试。'
  }
  return raw
}
const resolveVideoError = (item: Asset | VideoGeneration) =>
  isGeneratedVideo(item) ? formatVideoErrorMessage(item.error_msg) : ''
const isReferenceVideoUrl = (url: string) => /\.(mp4|webm|mov|m4v)(\?|#|$)/i.test(url)
const parseJsonArray = <T,>(value?: string): T[] => {
  if (!value) return []
  try {
    const parsed = JSON.parse(value)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}
const resolveVideoReferenceItems = (video: VideoGeneration): VideoReferenceDetailItem[] => {
  const referenceMap = parseJsonArray<{
    alias?: string
    image_key?: string
    media_key?: string
    media_type?: ReferenceSource['mediaType']
    name?: string
    url?: string
    local_path?: string
  }>(video.reference_map)
  const mapped = referenceMap.flatMap((item, index): VideoReferenceDetailItem[] => {
    const url = fixImageUrl(item.local_path || item.url || '')
    if (!url) return []
    return [{
      key: `map-${index}-${url}`,
      url,
      label: item.media_key || item.image_key || `image_${index + 1}`,
      alias: item.alias || item.name,
      mediaType: item.media_type || (isReferenceVideoUrl(url) ? 'video' : 'image')
    }]
  })
  if (mapped.length > 0) return mapped

  const urls = parseJsonArray<string>(video.reference_image_urls)
  if (urls.length > 0) {
    return urls.flatMap((url, index): VideoReferenceDetailItem[] => {
      const fixedUrl = fixImageUrl(url)
      if (!fixedUrl) return []
      return [{
        key: `url-${index}-${fixedUrl}`,
        url: fixedUrl,
        label: `${isReferenceVideoUrl(fixedUrl) ? 'video' : 'image'}_${index + 1}`,
        mediaType: isReferenceVideoUrl(fixedUrl) ? 'video' : 'image'
      }]
    })
  }

  const singleUrl = fixImageUrl(video.image_url || video.first_frame_url || '')
  return singleUrl
    ? [{
        key: `single-${singleUrl}`,
        url: singleUrl,
        label: video.reference_mode === 'first_last' ? '首帧参考图' : '参考图',
        mediaType: isReferenceVideoUrl(singleUrl) ? 'video' : 'image'
      }]
    : []
}
const openVideoDetail = (video: Asset | VideoGeneration) => {
  selectedVideoDetail.value = video
  showVideoDetailDialog.value = true
}
const downloadMediaUrl = (url: string, filename: string) => {
  if (!url) {
    ElMessage.warning('当前文件不可下载')
    return
  }
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.rel = 'noopener'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}
const getVideoDownloadName = (video: Asset | VideoGeneration) => {
  const rawName = 'name' in video ? video.name : `video-${video.id}`
  const safeName = rawName.replace(/[\\/:*?"<>|]/g, '_').trim() || `video-${video.id}`
  return safeName.toLowerCase().endsWith('.mp4') ? safeName : `${safeName}.mp4`
}
const downloadDetailVideo = (video: Asset | VideoGeneration) => {
  const url = getVideoUrl(video)
  if (!url) {
    ElMessage.warning('当前视频不可下载')
    return
  }
  downloadMediaUrl(url, getVideoDownloadName(video))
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
    const sourceParams = referenceLibraryScope.value === 'team' && selectedReferenceTeamId.value
      ? { team_id: selectedReferenceTeamId.value }
      : {}
    const { items: imageItems } = await assetAPI.listAssets({ ...sourceParams, type: 'image', page: 1, page_size: 60 })
    if (!isCurrentModelReferenceToVideo.value) {
      materialImageAssets.value = imageItems.filter(isValidImageAsset)
      return
    }
    const { items: videoItems } = await assetAPI.listAssets({ ...sourceParams, type: 'video', page: 1, page_size: 60 })
    const { items: audioItems } = await assetAPI.listAssets({ ...sourceParams, type: 'audio', page: 1, page_size: 60 })
    materialImageAssets.value = [
      ...imageItems.filter(isValidImageAsset),
      ...videoItems.filter((item) => item.type === 'video' && hasVideo(item)),
      ...audioItems.filter((item) => item.type === 'audio' && !!item.url)
    ]
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '参考素材加载失败')
  } finally {
    referenceLibraryLoading.value = false
  }
}

const loadTeamMembershipsForReferenceLibrary = async () => {
  try {
    teamMemberships.value = await teamAPI.listTeams()
    if (!selectedReferenceTeamId.value && teamMemberships.value.length > 0) {
      selectedReferenceTeamId.value = teamMemberships.value[0].team_id
    }
  } catch {
    teamMemberships.value = []
  }
}

const handleReferenceScopeChange = async () => {
  selectedReferenceAssetIds.value = []
  if (referenceLibraryScope.value === 'team') {
    await loadTeamMembershipsForReferenceLibrary()
  }
  await loadReferenceAssets()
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
  const resolvedUrl = fixImageUrl(mediaType === 'image' ? localPath || url || '' : url || localPath || '')
  const previewUrl = mediaType === 'audio' ? '' : resolvedUrl
  if (!resolvedUrl || (!previewUrl && mediaType !== 'audio')) {
    return null
  }
  return {
    name,
    url: resolvedUrl,
    localPath,
    previewUrl: previewUrl || resolvedUrl,
    mediaType,
    sourceType,
    sourceId
  }
}

const useAssetAsReference = (asset: Asset) => {
  changeGenerationMode('image')
  const mediaType = asset.type === 'video' ? 'video' : asset.type === 'audio' ? 'audio' : 'image'
  if ((mediaType === 'video' || mediaType === 'audio') && !supportsRichMediaReferences.value) {
    ElMessage.warning(`当前模型不支持${getReferenceKindLabel(mediaType)}`)
    return
  }
  const reference = buildReferenceSource(
    asset.name,
    mediaType === 'video' ? getVideoUrl(asset) : mediaType === 'audio' ? asset.url : getImageUrl(asset),
    mediaType === 'video' ? undefined : asset.local_path,
    'asset',
    String(asset.id),
    mediaType
  )
  if (!reference) {
    ElMessage.warning(`${getReferenceKindLabel(mediaType)}不可用`)
    return
  }
  assignReferenceToSlot(reference, activeReferenceSlot.value || findNextEmptyReferenceSlot())
  ElMessage.success(`已设置为${getReferenceKindLabel(mediaType)}`)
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
  if (!supportsRichMediaReferences.value) {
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
const reuseVideoPromptAndReferences = (video: VideoGeneration) => {
  form.prompt = video.prompt?.trim() || ''
  const max = currentModelConfig.value.maxReferenceImages
  const referenceItems = resolveVideoReferenceItems(video)
  const references = referenceItems
    .map((item, index) => buildReferenceSource(
      item.alias || item.label || `视频参考 ${index + 1}`,
      item.url,
      undefined,
      'generated',
      `${video.id}:${item.key}`,
      item.mediaType || 'image'
    ))
    .filter((item): item is ReferenceSource => Boolean(item))
    .filter((item) => {
      if (item.mediaType === 'video' || item.mediaType === 'audio') {
        return supportsRichMediaReferences.value
      }
      return true
    })

  if (references.length > 0 && max > 0) {
    changeGenerationMode('image')
    const usableReferences = references.slice(0, max)
    selectedReferences.value = [
      ...usableReferences,
      ...Array.from({ length: Math.max(max - usableReferences.length, 0) }, () => null)
    ]
    const nextEmptyIndex = selectedReferences.value.findIndex((item) => !item)
    activeReferenceSlot.value = nextEmptyIndex >= 0 ? nextEmptyIndex : Math.max(usableReferences.length - 1, 0)
    scrollReferenceSlotIntoView(activeReferenceSlot.value)
    if (references.length > max) {
      ElMessage.warning(`已导入前 ${max} 个参考素材，超出部分未导入`)
      return
    }
    ElMessage.success('已导入该视频的提示词和参考素材')
    return
  }

  selectedReferences.value = Array.from({ length: max }, () => null)
  activeReferenceSlot.value = 0
  changeGenerationMode('text')
  ElMessage.success('已导入该视频的提示词')
}
const selectReferenceAsset = (asset: Asset) => {
  useAssetAsReference(asset)
  showReferenceDialog.value = false
}

const isReferenceAssetSelected = (asset: Asset) => selectedReferenceAssetIds.value.includes(String(asset.id))

const toggleReferenceAssetSelection = (asset: Asset) => {
  const assetId = String(asset.id)
  if (isReferenceAssetSelected(asset)) {
    selectedReferenceAssetIds.value = selectedReferenceAssetIds.value.filter((id) => id !== assetId)
    return
  }
  if (selectedReferenceAssetIds.value.length >= remainingReferenceSlots.value) {
    ElMessage.warning(`当前还可选择 ${remainingReferenceSlots.value} 个参考素材`)
    return
  }
  selectedReferenceAssetIds.value = [...selectedReferenceAssetIds.value, assetId]
}

const confirmReferenceAssetSelection = () => {
  const selectedAssets = selectedReferenceAssetIds.value
    .map((id) => materialImageAssets.value.find((asset) => String(asset.id) === id))
    .filter((asset): asset is Asset => Boolean(asset))
  selectedAssets.forEach((asset) => useAssetAsReference(asset))
  selectedReferenceAssetIds.value = []
  showReferenceDialog.value = false
}

const handleReferenceFileChange = async (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return
  uploadingReference.value = true
  try {
    const isVideoFile = file.type.startsWith('video/')
    const isAudioReferenceFile = isAudioFile(file)
    if ((isVideoFile || isAudioReferenceFile) && !supportsRichMediaReferences.value) {
      ElMessage.warning(`当前模型不支持上传${isAudioReferenceFile ? '音频参考' : '参考视频'}`)
      return
    }
    const mediaType: ReferenceSource['mediaType'] = isVideoFile ? 'video' : isAudioReferenceFile ? 'audio' : 'image'
    const result = isVideoFile
      ? await uploadAPI.uploadVideo(file)
      : isAudioReferenceFile
        ? await uploadAPI.uploadAudio(file)
        : await uploadAPI.uploadImage(file)
    const reference = buildReferenceSource(
      file.name,
      result.url,
      mediaType === 'video' ? undefined : result.local_path,
      'upload',
      result.local_path || result.url,
      mediaType
    )
    if (!reference) {
      ElMessage.error('参考素材上传后无法读取')
      return
    }
    assignReferenceToSlot(reference)
    ElMessage.success(`${getReferenceKindLabel(mediaType)}上传成功`)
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
  if (form.prompt.trim().length < 5) {
    ElMessage.warning('提示词至少输入 5 个字')
    return
  }

  const filledReferences = selectedReferences.value.filter((reference): reference is ReferenceSource => Boolean(reference))
  const hasVisualReference = filledReferences.some((reference) => reference.mediaType !== 'audio')
  const hasAudioReference = filledReferences.some((reference) => reference.mediaType === 'audio')
  const imageReferenceCount = filledReferences.filter((reference) => !reference.mediaType || reference.mediaType === 'image').length
  const videoReferenceCount = filledReferences.filter((reference) => reference.mediaType === 'video').length
  const audioReferenceCount = filledReferences.filter((reference) => reference.mediaType === 'audio').length

  if (generationMode.value === 'image' && !hasVisualReference) {
    ElMessage.warning(hasAudioReference ? '音频参考需要搭配至少一张参考图或参考视频' : '请至少选择一张参考图或参考视频')
    return
  }
  if (hasAudioReference && !supportsRichMediaReferences.value) {
    ElMessage.warning('当前模型不支持音频参考')
    return
  }
  if (isCurrentModelSeedance20.value) {
    if (imageReferenceCount > 9) {
      ElMessage.warning('seedance2.0 最多支持 9 张参考图')
      return
    }
    if (videoReferenceCount > 3) {
      ElMessage.warning('seedance2.0 最多支持 3 个参考视频')
      return
    }
    if (audioReferenceCount > 3) {
      ElMessage.warning('seedance2.0 最多支持 3 段参考音频')
      return
    }
  }

  const generationPrompt = buildPromptForGeneration()
  if (generationPrompt.length > GENERATION_PROMPT_MAX_LENGTH) {
    ElMessage.warning(`提示词超过 ${GENERATION_PROMPT_MAX_LENGTH} 字，请缩短后再提交`)
    return
  }

  submitting.value = true
  try {
    const payload: GenerateVideoRequest = {
      prompt: generationPrompt,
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
  } catch (error: any) {
    console.error('submit video generation failed', error)
    ElMessage.error(error?.message || '提交视频任务失败，请稍后重试')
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

watch(
  [
    generationMode,
    () => form.prompt,
    () => form.model,
    () => form.duration,
    () => form.resolution,
    () => form.aspectRatio,
    () => form.motionLevel,
    () => form.cameraMotion,
    () => form.generateAudio,
    () => form.watermark,
    selectedReferences
  ],
  () => {
    schedulePersistToolDraft()
  },
  { deep: true }
)

watch(showReferenceDialog, (visible) => {
  if (visible) {
    selectedReferenceAssetIds.value = []
    void handleReferenceScopeChange()
  }
})

onMounted(async () => {
  await pricingStore.loadPricing(true)
  restoreToolDraft()
  normalizeModelDependentState()
  await loadRightPanel()
  startAutoRefresh()
})

onBeforeUnmount(() => {
  if (refreshTimer.value) {
    window.clearInterval(refreshTimer.value)
  }
  if (draftSaveTimer) {
    window.clearTimeout(draftSaveTimer)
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

.content-wrapper {
  width: 100%;
  max-width: none;
  padding-right: 8px;
  padding-left: 0;
}

.tool-layout {
  display: grid;
  grid-template-columns: 360px minmax(0, 1fr);
  gap: 12px;
  width: calc(100% + 58px);
  margin-left: -58px;
}

.tool-form-card {
  position: sticky;
  top: 70px;
  align-self: start;
  max-height: calc(100vh - 82px);
  overflow: hidden;
}

.tool-form-card :deep(.el-card__body) {
  max-height: calc(100vh - 82px);
  overflow-y: auto;
  overflow-x: hidden;
  scrollbar-width: thin;
  scrollbar-color: #8cc5ff #f6fbff;
}

.tool-form-card :deep(.el-card__body::-webkit-scrollbar) {
  width: 8px;
}

.tool-form-card :deep(.el-card__body::-webkit-scrollbar-track) {
  border-radius: 999px;
  background: #f6fbff;
}

.tool-form-card :deep(.el-card__body::-webkit-scrollbar-thumb) {
  border: 2px solid #f6fbff;
  border-radius: 999px;
  background: #8cc5ff;
}

.tool-form-card :deep(.el-card__body::-webkit-scrollbar-thumb:hover) {
  background: #409eff;
}

.creator-panel-title {
  display: grid;
  grid-template-columns: 28px 1fr auto;
  align-items: center;
  gap: 10px;
  margin-bottom: 14px;
}

.creator-panel-title strong {
  font-size: 16px;
}

.panel-back-mini {
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: 999px;
  background: var(--el-fill-color-light);
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 20px;
  line-height: 1;
}

.tutorial-btn {
  border-radius: 999px;
  background: var(--el-fill-color-light);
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
  padding: 8px;
  background: #12151a;
  border-radius: 14px;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.04);
}

.mode-button {
  display: grid;
  grid-template-columns: 38px 1fr;
  align-items: center;
  gap: 10px;
  flex: 1;
  border: 0;
  background: rgba(255, 255, 255, 0.035);
  padding: 12px;
  border-radius: 12px;
  font-weight: 600;
  cursor: pointer;
  color: #d7dde6;
  text-align: left;
  font-size: 0;
}

.mode-button.is-active {
  background:
    radial-gradient(circle at 70% 20%, rgba(255, 47, 190, 0.35), transparent 45%),
    linear-gradient(135deg, rgba(255, 255, 255, 0.12), rgba(255, 255, 255, 0.04));
  box-shadow: 0 12px 28px rgba(255, 47, 190, 0.2);
  color: #fff;
}

.mode-button:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}

.mode-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 10px;
  color: #fff;
  background: linear-gradient(135deg, #00b7ff, #ff2fbe);
  font-size: 14px;
  font-weight: 800;
}

.mode-copy {
  display: grid;
  gap: 3px;
  min-width: 0;
}

.mode-copy strong {
  font-size: 13px;
  line-height: 1.2;
}

.mode-copy small {
  color: rgba(255, 255, 255, 0.62);
  font-size: 11px;
  line-height: 1.2;
}

.panel-section {
  margin-bottom: 10px;
  padding: 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: linear-gradient(180deg, #fff, #fbfcff);
}

.panel-section :deep(.el-form-item) {
  margin-bottom: 0;
}

.panel-section :deep(.el-form-item__label) {
  padding-bottom: 6px;
  font-weight: 700;
}

.params-section,
.motion-section {
  align-items: start;
}

.output-section {
  display: block;
}

.output-trigger-section :deep(.el-form-item__content) {
  display: block;
}

.output-trigger-card {
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  width: 100%;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: #fff;
  padding: 9px 10px;
  color: var(--text-primary);
  cursor: pointer;
  text-align: left;
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.2s ease;
}

.output-trigger-card:hover {
  border-color: rgba(64, 158, 255, 0.45);
  box-shadow: 0 8px 20px rgba(64, 158, 255, 0.12);
  transform: translateY(-1px);
}

.output-trigger-icon {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: #f3f8ff;
  color: #2563eb;
}

.output-trigger-icon span,
.output-trigger-icon::before,
.output-trigger-icon::after {
  content: '';
  display: block;
  width: 18px;
  height: 2px;
  border-radius: 999px;
  background: currentColor;
}

.output-trigger-icon {
  gap: 4px;
}

.output-trigger-copy {
  display: grid;
  gap: 2px;
  min-width: 0;
}

.output-trigger-copy small {
  color: var(--text-secondary);
  font-size: 12px;
}

.output-trigger-copy strong {
  overflow: hidden;
  color: var(--text-primary);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.output-trigger-arrow {
  color: var(--text-secondary);
  font-size: 22px;
  line-height: 1;
}

.output-section :deep(.el-form-item__content) {
  display: grid;
  gap: 12px;
}

.output-popup-panel {
  display: grid;
  gap: 14px;
}

.output-popup-panel h3 {
  margin: 0;
  color: var(--text-primary);
  font-size: 16px;
}

.output-control {
  display: grid;
  gap: 7px;
}

.output-label,
.output-label-row {
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 700;
}

.output-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.output-label-row strong {
  color: var(--text-primary);
  font-size: 13px;
}

.output-segment {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 1fr;
  gap: 4px;
  padding: 4px;
  border-radius: 12px;
  background: #eef5ff;
}

.ratio-segment {
  grid-auto-columns: minmax(46px, 1fr);
  overflow-x: auto;
  scrollbar-width: thin;
  scrollbar-color: #8cc5ff #f6fbff;
}

.ratio-segment::-webkit-scrollbar {
  height: 6px;
}

.ratio-segment::-webkit-scrollbar-track {
  border-radius: 999px;
  background: #f6fbff;
}

.ratio-segment::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: #8cc5ff;
}

.output-option {
  min-width: 0;
  height: 34px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: #526171;
  cursor: pointer;
  font-size: 12px;
  font-weight: 700;
  transition:
    background 0.2s ease,
    box-shadow 0.2s ease,
    color 0.2s ease;
}

.output-option.is-active {
  background: #fff;
  color: #0f172a;
  box-shadow: 0 6px 16px rgba(64, 158, 255, 0.18);
}

.ratio-output-option {
  display: grid;
  place-items: center;
  gap: 3px;
  height: 52px;
}

.ratio-icon {
  display: block;
  width: 18px;
  height: 14px;
  border: 2px solid currentColor;
  border-radius: 4px;
}

.ratio-icon-adaptive {
  width: 18px;
  height: 18px;
  border-style: dashed;
}

.ratio-icon-16-9,
.ratio-icon-21-9 {
  width: 22px;
  height: 12px;
}

.ratio-icon-4-3 {
  width: 18px;
  height: 14px;
}

.ratio-icon-1-1 {
  width: 16px;
  height: 16px;
}

.ratio-icon-3-4,
.ratio-icon-9-16 {
  width: 12px;
  height: 20px;
}

.duration-slider {
  padding: 0 7px 2px;
}

.duration-slider :deep(.el-slider__runway) {
  height: 38px;
  margin: 0;
  border-radius: 10px;
  background: #eef5ff;
}

.duration-slider :deep(.el-slider__bar) {
  height: 38px;
  border-radius: 10px;
  background: #d9ecff;
}

.duration-slider :deep(.el-slider__button-wrapper) {
  top: -1px;
  width: 16px;
  height: 40px;
}

.duration-slider :deep(.el-slider__button) {
  width: 4px;
  height: 32px;
  border: 0;
  border-radius: 999px;
  background: #409eff;
  box-shadow: 0 0 0 3px #fff;
}

:global(.output-settings-popper) {
  border: 1px solid #dbeafe !important;
  border-radius: 14px !important;
  padding: 16px !important;
  box-shadow: 0 18px 44px rgba(15, 23, 42, 0.16) !important;
}

.compact-reference-panel {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 16px;
  padding: 12px;
}

.reference-section .compact-reference-panel {
  border: 0;
  padding: 0;
  border-radius: 0;
  background: transparent;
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

.reference-slot-carousel {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  overflow: hidden;
}

.reference-slot-carousel.has-scroll-controls .reference-slot-row {
  flex: 1 1 0;
  width: 0;
  min-width: 0;
}

.reference-scroll-btn {
  flex: 0 0 26px;
  width: 26px;
  height: 56px;
  border: 1px solid rgba(64, 158, 255, 0.2);
  border-radius: 10px;
  background: linear-gradient(180deg, #fff, #f2f8ff);
  color: var(--el-color-primary);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.2s ease;
}

.reference-scroll-btn:hover {
  border-color: rgba(64, 158, 255, 0.48);
  box-shadow: 0 8px 18px rgba(64, 158, 255, 0.14);
  transform: translateY(-1px);
}

.reference-slot-row {
  align-items: stretch;
  gap: 3px;
  flex: 1 1 0;
  flex-wrap: nowrap;
  width: 0;
  min-width: 0;
  max-width: 100%;
  overflow-x: auto;
  overflow-y: hidden;
  padding: 2px 2px 6px;
  scroll-snap-type: x proximity;
  scrollbar-width: thin;
}

.reference-slot-row::-webkit-scrollbar {
  height: 5px;
}

.reference-slot-row::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: rgba(64, 158, 255, 0.32);
}

.reference-slot {
  position: relative;
  flex: 0 0 56px;
  width: 56px;
  height: 56px;
  border: 1px dashed var(--el-border-color);
  border-radius: 7px;
  background: #fff;
  overflow: hidden;
  cursor: pointer;
  scroll-snap-align: start;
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
.reference-library-item video,
.reference-library-audio {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.reference-slot-audio,
.reference-library-audio,
.reference-mention-audio-thumb,
.video-reference-audio {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  background:
    radial-gradient(circle at 30% 20%, rgba(255, 255, 255, 0.42), transparent 32%),
    linear-gradient(135deg, #eef7ff 0%, #dbeafe 45%, #fdf2f8 100%);
  color: #2563eb;
  font-weight: 700;
}

.reference-slot-audio {
  width: 100%;
  height: 100%;
  font-size: 11px;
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
  left: 2px;
  right: 2px;
  bottom: 2px;
  padding: 1px 3px;
  border-radius: 5px;
  background: rgba(0, 0, 0, 0.7);
  color: #fff;
  font-size: 10px;
  line-height: 1.35;
  overflow: hidden;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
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
  overflow: visible;
}

.reference-mention-menu {
  position: relative;
  z-index: 60;
  display: grid;
  gap: 7px;
  margin-top: 8px;
  padding: 8px;
  border: 1px solid #99f6e4;
  border-radius: 12px;
  background: #fff;
  box-shadow: 0 14px 34px rgba(15, 23, 42, 0.16);
}

.reference-mention-menu-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: #0f766e;
  font-size: 12px;
  font-weight: 800;
}

.reference-mention-menu-title small {
  color: var(--text-secondary);
  font-weight: 600;
}

.reference-mention-option,
.reference-mention-chip {
  position: relative;
  border: 1px solid #ccfbf1;
  background: #f8fffd;
  cursor: pointer;
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.2s ease;
}

.reference-mention-option {
  display: grid;
  grid-template-columns: 34px 68px minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 6px 8px;
  border-radius: 9px;
  text-align: left;
}

.reference-mention-option:hover,
.reference-mention-chip:hover {
  border-color: #2dd4bf;
  box-shadow: 0 8px 20px rgba(13, 148, 136, 0.14);
  transform: translateY(-1px);
}

.reference-mention-option img,
.reference-mention-option video,
.reference-mention-option .reference-mention-audio-thumb,
.reference-mention-chip img,
.reference-mention-chip video,
.reference-mention-chip .reference-mention-audio-thumb {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  object-fit: cover;
}

.mention-main {
  display: grid;
  gap: 1px;
  min-width: 0;
}

.mention-main strong {
  color: #0f766e;
  font-weight: 700;
}

.mention-main small {
  color: var(--text-secondary);
  font-size: 11px;
}

.mention-name {
  min-width: 0;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mention-index {
  padding: 2px 5px;
  border-radius: 5px;
  background: #eef2f7;
  color: #94a3b8;
  font-size: 11px;
  font-weight: 800;
}

.reference-mention-preview {
  position: absolute;
  left: calc(100% + 10px);
  top: -8px;
  z-index: 90;
  display: none;
  width: 156px;
  padding: 6px;
  border: 1px solid #99f6e4;
  border-radius: 10px;
  background: #fff;
  box-shadow: 0 18px 40px rgba(15, 23, 42, 0.2);
}

.reference-mention-preview img,
.reference-mention-preview video,
.reference-mention-preview-audio {
  width: 100%;
  height: 108px;
  border-radius: 8px;
  object-fit: cover;
  background: #f1f5f9;
}

.reference-mention-preview-audio {
  display: grid;
  place-items: center;
  color: #0f766e;
  font-size: 13px;
  font-weight: 800;
}

.reference-mention-preview em {
  display: block;
  margin-top: 5px;
  color: var(--text-secondary);
  font-size: 11px;
  font-style: normal;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.reference-mention-option:hover .reference-mention-preview,
.reference-mention-chip:hover .reference-mention-preview {
  display: block;
}

.reference-mention-hint {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: nowrap;
  margin-top: 8px;
  min-width: 0;
  max-width: 100%;
  overflow-x: auto;
  overflow-y: hidden;
  padding-bottom: 4px;
  color: var(--text-secondary);
  font-size: 12px;
  scrollbar-width: thin;
}

.reference-mention-chip {
  display: inline-grid;
  grid-template-columns: 24px auto;
  align-items: center;
  gap: 5px;
  flex: 0 0 auto;
  max-width: 110px;
  padding: 3px 7px 3px 3px;
  border-color: #2dd4bf;
  border-radius: 8px;
  background: #f0fdfa;
  color: #0f766e;
  font-size: 12px;
  font-weight: 800;
}

.reference-mention-chip img,
.reference-mention-chip video,
.reference-mention-chip .reference-mention-audio-thumb {
  width: 24px;
  height: 24px;
  border-radius: 7px;
}

.reference-mention-chip .chip-preview {
  left: 0;
  top: auto;
  bottom: calc(100% + 8px);
}

.form-row.two-columns {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.full-width {
  width: 100%;
}

.model-select-card {
  width: 100%;
  display: grid;
  grid-template-columns: 42px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  min-height: 56px;
  padding: 9px 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: #fff;
  color: var(--text-primary);
  cursor: pointer;
  text-align: left;
  transition:
    border-color 0.2s ease,
    box-shadow 0.2s ease,
    transform 0.2s ease;
}

.model-select-card:hover {
  border-color: rgba(64, 158, 255, 0.44);
  box-shadow: 0 12px 26px rgba(64, 158, 255, 0.12);
  transform: translateY(-1px);
}

.model-select-icon,
.model-row-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  background: #29313a;
}

.model-select-icon {
  width: 42px;
  height: 42px;
  border-radius: 13px;
}

.provider-icon-shape {
  position: relative;
  display: block;
  width: 22px;
  height: 22px;
}

.model-select-icon.is-seedance .provider-icon-shape,
.model-row-icon.is-seedance .provider-icon-shape {
  background:
    linear-gradient(#2f83ff, #2f83ff) 0 9px / 4px 12px no-repeat,
    linear-gradient(#2f83ff, #2f83ff) 6px 4px / 4px 17px no-repeat,
    linear-gradient(#39e2c0, #39e2c0) 12px 12px / 4px 9px no-repeat,
    linear-gradient(#3aa5ff, #3aa5ff) 18px 6px / 4px 15px no-repeat;
  border-radius: 2px;
}

.model-select-icon.is-wan .provider-icon-shape,
.model-row-icon.is-wan .provider-icon-shape {
  background: conic-gradient(from 20deg, #8b5cf6, #3b82f6, #a855f7, #8b5cf6);
  clip-path: polygon(50% 0, 62% 35%, 98% 20%, 76% 52%, 100% 82%, 62% 70%, 50% 100%, 38% 70%, 0 82%, 24% 52%, 2% 20%, 38% 35%);
}

.model-select-icon.is-default .provider-icon-shape,
.model-row-icon.is-default .provider-icon-shape {
  border-radius: 50%;
  background: linear-gradient(135deg, #14b8a6, #64748b);
}

.model-select-copy {
  display: grid;
  gap: 3px;
  min-width: 0;
}

.model-select-copy strong,
.model-select-copy small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.model-select-copy small {
  color: var(--text-secondary);
}

.model-select-arrow {
  color: var(--text-secondary);
  font-size: 24px;
  line-height: 1;
}

:deep(.model-drawer) {
  border-left: 1px solid rgba(148, 163, 184, 0.18);
  background: #f7f9fc;
  color: #142033;
}

:deep(.model-drawer .el-drawer__body) {
  padding: 0;
  background: #f7f9fc;
}

.model-drawer-shell {
  min-height: 100%;
  display: grid;
  align-content: start;
  gap: 16px;
  padding: 18px;
  background:
    radial-gradient(circle at 82% 10%, rgba(14, 165, 233, 0.16), transparent 28%),
    radial-gradient(circle at 12% 18%, rgba(129, 140, 248, 0.13), transparent 30%),
    linear-gradient(180deg, #fbfdff, #f4f7fb);
}

.model-drawer-header,
.model-filter-bar,
.model-row,
.model-row-tags {
  display: flex;
  align-items: center;
}

.model-drawer-header {
  justify-content: space-between;
  gap: 16px;
}

.model-drawer-header h2,
.model-drawer-header p {
  margin: 0;
}

.model-drawer-header h2 {
  font-size: 18px;
}

.model-drawer-header p {
  margin-top: 4px;
  color: #68758a;
  font-size: 13px;
}

.drawer-close-btn {
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 999px;
  background: rgba(226, 232, 240, 0.78);
  color: #64748b;
  cursor: pointer;
}

.featured-model-strip {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  padding: 6px;
  border: 1px solid rgba(148, 163, 184, 0.16);
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.72);
  box-shadow: 0 14px 36px rgba(15, 23, 42, 0.06);
}

.featured-model-card {
  position: relative;
  min-height: 138px;
  display: grid;
  align-content: end;
  gap: 4px;
  overflow: hidden;
  padding: 14px;
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 14px;
  color: #102033;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.08), rgba(15, 23, 42, 0.24)),
    var(--model-art);
  cursor: pointer;
  text-align: left;
}

.featured-model-card.is-active {
  border-color: #38bdf8;
  box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.28), 0 18px 36px rgba(14, 165, 233, 0.16);
}

.featured-model-visual {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(180deg, transparent 40%, rgba(15, 23, 42, 0.32)),
    radial-gradient(circle at 75% 26%, rgba(255, 255, 255, 0.5), transparent 18%);
}

.featured-model-card strong,
.featured-model-card small {
  position: relative;
  z-index: 1;
}

.featured-model-card strong {
  font-size: 16px;
  text-shadow: 0 1px 10px rgba(255, 255, 255, 0.28);
}

.featured-model-card small {
  color: rgba(30, 41, 59, 0.72);
}

.model-filter-bar {
  gap: 8px;
  flex-wrap: wrap;
}

.model-pill {
  height: 32px;
  padding: 0 13px;
  border: 0;
  border-radius: 999px;
  background: #142033;
  color: #fff;
  cursor: pointer;
  font-weight: 800;
}

.model-filter-select {
  width: 128px;
}

.model-search {
  width: 180px;
  margin-left: auto;
}

.model-list {
  display: grid;
  gap: 7px;
}

.model-row {
  width: 100%;
  display: grid;
  grid-template-columns: 44px minmax(180px, 1fr) auto;
  gap: 10px;
  min-height: 58px;
  padding: 8px 10px;
  border: 1px solid rgba(226, 232, 240, 0.82);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.82);
  color: #142033;
  cursor: pointer;
  text-align: left;
}

.model-row:hover,
.model-row.is-active {
  background: #fff;
}

.model-row.is-active {
  border-color: rgba(56, 189, 248, 0.65);
  box-shadow: 0 12px 26px rgba(14, 165, 233, 0.12);
}

.model-row-icon {
  width: 40px;
  height: 40px;
  border-radius: 13px;
}

.model-row-copy {
  display: grid;
  gap: 3px;
  min-width: 0;
}

.model-row-copy strong,
.model-row-copy small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.model-row-copy strong {
  display: flex;
  align-items: center;
  gap: 6px;
}

.model-row-copy em {
  padding: 1px 5px;
  border-radius: 999px;
  background: #dff7ed;
  color: #047857;
  font-style: normal;
  font-size: 10px;
}

.model-row-copy small {
  color: #68758a;
}

.model-row-tags {
  justify-content: flex-end;
  gap: 4px;
  flex-wrap: wrap;
  max-width: 290px;
}

.model-row-tags i {
  padding: 3px 6px;
  border-radius: 7px;
  background: #eef2f7;
  color: #64748b;
  font-style: normal;
  font-size: 11px;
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
  gap: 12px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.submit-btn {
  width: 190px;
  border: 0;
  border-radius: 12px;
  background: linear-gradient(135deg, #ff2fbe, #ff16a8);
  box-shadow: 0 12px 26px rgba(255, 47, 190, 0.26);
  font-weight: 800;
}

.history-header {
  justify-content: space-between;
  gap: 16px;
}

.history-panel {
  min-height: 640px;
}

.video-detail-panel {
  position: relative;
  min-height: min(78vh, 760px);
  display: grid;
  grid-template-columns: minmax(0, 1fr) 360px;
  gap: 24px;
}

.video-detail-close,
.video-detail-download {
  position: absolute;
  top: -52px;
  z-index: 2;
  height: 40px;
  padding: 0 16px;
  border: 0;
  border-radius: 12px;
  cursor: pointer;
  font-size: 13px;
  font-weight: 800;
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.18);
}

.video-detail-close {
  right: 0;
  background: #111827;
  color: #fff;
}

.video-detail-download {
  right: 86px;
  background: linear-gradient(135deg, #0ea5e9, #2563eb);
  color: #fff;
}

.video-detail-inline-download {
  display: none;
}

.video-detail-preview {
  width: 100%;
  height: 100%;
  min-height: 520px;
  grid-row: 1 / span 3;
  border-radius: 18px;
  background: #000;
  object-fit: contain;
}

.video-detail-section h3 {
  margin: 0;
  font-size: 15px;
}

.video-detail-section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 10px;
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

.video-reference-item img,
.video-reference-item video {
  width: 100%;
  aspect-ratio: 16 / 9;
  border-radius: 10px;
  object-fit: cover;
}

.video-reference-audio {
  width: 100%;
  aspect-ratio: 16 / 9;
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

:deep(.media-inspector-dialog) {
  --el-dialog-bg-color: transparent;
  --el-dialog-padding-primary: 0;
  margin-top: 4vh;
  border-radius: 26px;
  box-shadow: none;
}

:deep(.media-inspector-dialog .el-dialog__header) {
  display: none;
}

:deep(.media-inspector-dialog .el-dialog__body) {
  padding: 0;
}

.media-inspector {
  position: relative;
  min-height: min(82vh, 820px);
  display: grid;
  grid-template-columns: minmax(0, 1fr) 360px;
  gap: 24px;
  padding: 12px;
  border-radius: 26px;
  background: rgba(8, 10, 14, 0.94);
  color: #f8fafc;
  box-shadow: 0 28px 80px rgba(0, 0, 0, 0.42);
}

.media-stage {
  min-height: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 20px;
  background:
    radial-gradient(circle at 50% 20%, rgba(148, 163, 184, 0.2), transparent 36%),
    #050608;
}

.media-stage-image,
.media-stage-video {
  width: 100%;
  height: 100%;
  max-height: 78vh;
  display: block;
  object-fit: contain;
}

.media-info-panel {
  display: flex;
  flex-direction: column;
  gap: 30px;
  padding: 16px 10px 18px 0;
}

.media-top-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.media-top-actions button,
.media-nav {
  border: 0;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.1);
  color: #e5e7eb;
  cursor: pointer;
}

.media-top-actions button {
  height: 34px;
  padding: 0 14px;
}

.media-label {
  margin: 0 0 14px;
  color: #8b95a7;
  font-size: 12px;
  letter-spacing: 0.08em;
}

.media-info-panel strong {
  color: #fff;
  white-space: pre-wrap;
  line-height: 1.7;
}

.media-chip-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.media-chip-row span {
  padding: 5px 8px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.1);
  color: #f8fafc;
  font-size: 12px;
  font-weight: 700;
}

.media-nav {
  position: absolute;
  top: 50%;
  z-index: 2;
  width: 42px;
  height: 42px;
  font-size: 28px;
  transform: translateY(-50%);
}

.media-nav--prev {
  left: -54px;
}

.media-nav--next {
  right: -54px;
}

.media-reference-strip {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.media-reference-strip button {
  display: grid;
  gap: 6px;
  padding: 6px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.06);
  color: #e5e7eb;
  cursor: pointer;
  text-align: left;
}

.media-reference-strip img,
.media-reference-strip video {
  width: 100%;
  aspect-ratio: 16 / 9;
  border-radius: 10px;
  object-fit: cover;
}

.media-muted {
  color: #94a3b8;
}

:deep(.video-inspector-dialog .video-detail-panel) {
  padding: 12px;
  border-radius: 26px;
  background: rgba(8, 10, 14, 0.94);
  color: #f8fafc;
}

.shared-grid {
  display: grid;
  gap: 2px;
}

.masonry-grid {
  grid-template-columns: repeat(3, minmax(0, 1fr));
  align-items: start;
  grid-auto-flow: dense;
}

.video-grid {
  grid-template-columns: repeat(3, minmax(0, 1fr));
  grid-auto-flow: dense;
}

.media-card {
  position: relative;
  overflow: hidden;
  border: 0;
  border-radius: 6px;
  background: transparent;
  box-shadow: none;
}

.media-card--image {
  break-inside: avoid;
  cursor: pointer;
}

.media-card--group {
  padding: 0;
}

.media-image {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 9;
  min-height: 0;
  max-height: none;
  border-radius: 6px;
  object-fit: cover;
}

.media-overlay-actions {
  position: absolute;
  inset: auto 8px 8px 8px;
  display: flex;
  gap: 6px;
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
  gap: 2px;
}

.group-image {
  width: 100%;
  border-radius: 6px;
  aspect-ratio: 16 / 9;
  object-fit: cover;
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
  padding: 8px 4px 0;
}

.media-card--video {
  cursor: pointer;
}

.media-card--video .media-card-footer {
  position: absolute;
  inset: auto 0 0 0;
  padding: 28px 8px 8px;
  color: #fff;
  background: linear-gradient(180deg, transparent, rgba(15, 23, 42, 0.76));
  opacity: 0;
  transition: opacity 0.18s ease;
}

.media-card--video:hover .media-card-footer {
  opacity: 1;
}

.media-card--video .media-meta {
  color: rgba(255, 255, 255, 0.92);
  text-shadow: 0 1px 4px rgba(0, 0, 0, 0.38);
}

.media-status-pill {
  position: absolute;
  top: 8px;
  left: 8px;
  z-index: 1;
  padding: 3px 7px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.62);
  color: #fff;
  font-size: 11px;
  line-height: 1;
  opacity: 0;
  transition: opacity 0.18s ease;
}

.media-card--video:hover .media-status-pill {
  opacity: 1;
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
  border-radius: 6px;
  object-fit: cover;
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

.reference-library-toolbar,
.reference-dialog-footer {
  display: flex;
  align-items: center;
  gap: 10px;
}

.reference-library-toolbar {
  justify-content: space-between;
  margin-bottom: 14px;
}

.reference-team-select {
  width: 180px;
  margin-right: auto;
}

.reference-selected-count {
  color: var(--text-secondary);
  font-size: 12px;
}

.reference-library-item {
  position: relative;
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

.reference-library-item.is-selected {
  border-color: var(--el-color-primary);
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.16);
}

.reference-library-item img,
.reference-library-item video {
  aspect-ratio: 1;
  border-radius: 12px;
}

.reference-library-item small {
  color: var(--text-secondary);
  font-size: 11px;
}

.reference-checkmark {
  position: absolute;
  top: 12px;
  right: 12px;
  width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.42);
  color: #fff;
  opacity: 0;
  transition: opacity 0.2s ease;
}

.reference-library-item.is-selected .reference-checkmark {
  background: var(--el-color-primary);
  opacity: 1;
}

.reference-dialog-footer {
  justify-content: flex-end;
}

@media (max-width: 1200px) {
  .tool-layout {
    grid-template-columns: 1fr;
  }

  .masonry-grid,
  .video-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .masonry-grid,
  .video-grid {
    grid-template-columns: 1fr;
  }
}
</style>
