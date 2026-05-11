export interface VideoPromptTemplate {
  key: string
  label: string
  prompt: string
}

export interface VideoPromptChip {
  key: string
  label: string
}

export interface VideoReferenceSource {
  url: string
  localPath?: string
  mediaType?: 'image' | 'video' | 'audio'
}

export type VideoGenerationMode = 'text' | 'image'

export interface VideoToolModelConfig {
  id: string
  label: string
  provider: string
  supportsText: boolean
  supportsImageReference: boolean
  supportsAudioToggle: boolean
  supportsWatermarkToggle: boolean
  maxReferenceImages: number
  durationOptions: number[]
  resolutionOptions: string[]
  aspectRatioOptions: string[]
  defaultDuration: number
  defaultResolution: string
  defaultAspectRatio: string
  defaultGenerateAudio: boolean
  defaultWatermark: boolean
}

export interface VideoReferencePayload {
  reference_mode: 'none' | 'single' | 'multiple'
  image_url?: string
  image_local_path?: string
  reference_image_urls?: string[]
  reference_video_urls?: string[]
  reference_voice_urls?: string[]
}

export interface VideoToolPlatformConfig {
  service_type?: string
  provider?: string
  name?: string
  model?: string[]
  is_active?: boolean
}

const createNumberRange = (start: number, end: number) =>
  Array.from({ length: Math.max(end - start + 1, 0) }, (_, index) => start + index)

export const VIDEO_TOOL_MODELS: VideoToolModelConfig[] = [
  {
    id: 'doubao-seedance-1-5-pro-251215',
    label: 'doubao-seedance-1-5-pro-251215',
    provider: 'doubao',
    supportsText: true,
    supportsImageReference: true,
    supportsAudioToggle: false,
    supportsWatermarkToggle: false,
    maxReferenceImages: 2,
    durationOptions: [5, 10],
    resolutionOptions: ['720p', '1080p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9',
    defaultGenerateAudio: false,
    defaultWatermark: false
  },
  {
    id: 'doubao-seedance-1-0-lite-t2v-250428',
    label: 'doubao-seedance-1-0-lite-t2v-250428',
    provider: 'doubao',
    supportsText: true,
    supportsImageReference: false,
    supportsAudioToggle: false,
    supportsWatermarkToggle: false,
    maxReferenceImages: 0,
    durationOptions: [5],
    resolutionOptions: ['720p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9',
    defaultGenerateAudio: false,
    defaultWatermark: false
  },
  {
    id: 'doubao-seedance-1-0-pro-fast-251015',
    label: 'doubao-seedance-1-0-pro-fast-251015',
    provider: 'doubao',
    supportsText: true,
    supportsImageReference: true,
    supportsAudioToggle: false,
    supportsWatermarkToggle: false,
    maxReferenceImages: 4,
    durationOptions: [5, 10],
    resolutionOptions: ['720p', '1080p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9',
    defaultGenerateAudio: false,
    defaultWatermark: false
  }
]

export const inferVideoToolModelConfig = (
  modelId: string,
  provider?: string,
  displayName?: string
): VideoToolModelConfig => {
  const normalizedModel = (modelId || '').trim().toLowerCase()
  const normalizedDisplayName = (displayName || '').trim().toLowerCase()
  const normalizedModelIdentity = normalizedDisplayName || normalizedModel
  const normalizedProvider = (provider || '').trim().toLowerCase()

  if (
    normalizedModelIdentity.includes('seedance-2-0') ||
    normalizedModelIdentity.includes('seedance-2.0') ||
    normalizedModelIdentity.includes('seedance2.0') ||
    normalizedModelIdentity.includes('seedance20')
  ) {
    const isFast = normalizedModelIdentity.includes('fast')
    return {
      id: modelId,
      label: modelId,
      provider: normalizedProvider || 'doubao',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: true,
      supportsWatermarkToggle: true,
      maxReferenceImages: 15,
      durationOptions: [-1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15],
      resolutionOptions: isFast ? ['480p', '720p'] : ['480p', '720p', '1080p'],
      aspectRatioOptions: ['adaptive', '16:9', '4:3', '1:1', '3:4', '9:16', '21:9'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: 'adaptive',
      defaultGenerateAudio: true,
      defaultWatermark: false
    }
  }

  const matched = VIDEO_TOOL_MODELS.find((item) => item.id === modelId)
  if (matched) {
    return matched
  }

  if (normalizedModel.includes('lite-t2v')) {
    return {
      id: modelId,
      label: modelId,
      provider: normalizedProvider || 'doubao',
      supportsText: true,
      supportsImageReference: false,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 0,
      durationOptions: [5],
      resolutionOptions: ['720p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (normalizedModel.includes('lite-i2v')) {
    return {
      id: modelId,
      label: modelId,
      provider: normalizedProvider || 'doubao',
      supportsText: false,
      supportsImageReference: true,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 6,
      durationOptions: [5],
      resolutionOptions: ['720p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (normalizedModel.startsWith('ant-')) {
    return {
      id: modelId,
      label: modelId,
      provider: normalizedProvider || 'openai',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: true,
      supportsWatermarkToggle: true,
      maxReferenceImages: 10,
      durationOptions: [-1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15],
      resolutionOptions: ['480p', '720p'],
      aspectRatioOptions: ['adaptive', '16:9', '4:3', '1:1', '3:4', '9:16', '21:9'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: true,
      defaultWatermark: true
    }
  }

  if (
    normalizedProvider === 'aliyun' ||
    normalizedProvider === 'dashscope' ||
    normalizedProvider === 'happyhorse' ||
    normalizedModel.startsWith('happyhorse') ||
    normalizedModel.startsWith('wan')
  ) {
    const isHappyHorse =
      normalizedProvider === 'happyhorse' ||
      normalizedModel.includes('happyhorse')
    const isImageToVideo = normalizedModel.includes('i2v')
    const isReferenceToVideo = normalizedModel.includes('r2v')
    const isTextToVideo = normalizedModel.includes('t2v')
    const isWan27 =
      normalizedModel.includes('wan2.7') ||
      normalizedModel.includes('wan-2.7') ||
      normalizedModel.includes('wanx2.7') ||
      normalizedModel.includes('wanx-2.7') ||
      normalizedModel.includes('2.7')
    const maxReferences = isHappyHorse ? 9 : isReferenceToVideo ? 5 : isImageToVideo ? 2 : 0
    const durationOptions = isWan27
      ? createNumberRange(1, 15)
      : isHappyHorse
        ? createNumberRange(3, 15)
      : isReferenceToVideo
        ? [2, 3, 4, 5, 6, 7, 8, 9, 10]
        : [5, 10]
    const aspectRatioOptions = isReferenceToVideo
      ? ['16:9', '9:16', '1:1', '4:3', '3:4']
      : ['16:9', '9:16']
    return {
      id: modelId,
      label: modelId,
      provider: normalizedProvider || 'aliyun',
      supportsText: isHappyHorse ? false : !isImageToVideo || isTextToVideo || isReferenceToVideo,
      supportsImageReference: isHappyHorse ? true : isImageToVideo || isReferenceToVideo,
      supportsAudioToggle: false,
      supportsWatermarkToggle: true,
      maxReferenceImages: maxReferences,
      durationOptions,
      resolutionOptions: ['720p', '1080p'],
      aspectRatioOptions,
      defaultDuration: 5,
      defaultResolution: '1080p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (
    normalizedProvider === 'doubao' ||
    normalizedProvider === 'volces' ||
    normalizedProvider === 'volcengine' ||
    normalizedModel.startsWith('doubao-') ||
    normalizedModel.startsWith('seedance')
  ) {
    return {
      id: modelId,
      label: modelId,
      provider: normalizedProvider || 'doubao',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 4,
      durationOptions: [5, 10],
      resolutionOptions: ['720p', '1080p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (normalizedProvider === 'runway' || normalizedModel.startsWith('runway')) {
    return {
      id: modelId,
      label: modelId,
      provider: 'runway',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 2,
      durationOptions: [5, 10],
      resolutionOptions: ['720p', '1080p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (normalizedProvider === 'pika' || normalizedModel.startsWith('pika')) {
    return {
      id: modelId,
      label: modelId,
      provider: 'pika',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 6,
      durationOptions: [5, 10],
      resolutionOptions: ['720p', '1080p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (
    normalizedProvider === 'minimax' ||
    normalizedModel.startsWith('minimax') ||
    normalizedModel.startsWith('hailuo')
  ) {
    return {
      id: modelId,
      label: modelId,
      provider: 'minimax',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 1,
      durationOptions: [5, 10],
      resolutionOptions: ['720p', '1080p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  if (normalizedProvider === 'openai' || normalizedModel.startsWith('sora')) {
    return {
      id: modelId,
      label: modelId,
      provider: 'openai',
      supportsText: true,
      supportsImageReference: true,
      supportsAudioToggle: false,
      supportsWatermarkToggle: false,
      maxReferenceImages: 2,
      durationOptions: [5, 10],
      resolutionOptions: ['720p', '1080p'],
      aspectRatioOptions: ['16:9', '9:16'],
      defaultDuration: 5,
      defaultResolution: '720p',
      defaultAspectRatio: '16:9',
      defaultGenerateAudio: false,
      defaultWatermark: false
    }
  }

  return {
    id: modelId,
    label: modelId,
    provider: provider || 'doubao',
    supportsText: true,
    supportsImageReference: true,
    supportsAudioToggle: false,
    supportsWatermarkToggle: false,
    maxReferenceImages: 1,
    durationOptions: [5],
    resolutionOptions: ['720p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9',
    defaultGenerateAudio: false,
    defaultWatermark: false
  }
}

export const resolveVideoToolModels = (platformConfigs?: VideoToolPlatformConfig[]) => {
  const dynamicModels = (platformConfigs || [])
    .filter((cfg) => cfg.service_type === 'video' && cfg.is_active && Array.isArray(cfg.model))
    .flatMap((cfg) => (cfg.model || []).map((modelId) => ({
      ...inferVideoToolModelConfig(modelId, cfg.provider, cfg.name),
      label: cfg.name?.trim() || modelId
    })))

  const deduped = Array.from(new Map(dynamicModels.map((item) => [item.id, item])).values())
  return deduped.length > 0 ? deduped : VIDEO_TOOL_MODELS
}

export const VIDEO_PROMPT_TEMPLATES: VideoPromptTemplate[] = [
  {
    key: 'city-walk',
    label: '城市漫游',
    prompt: '黄昏城市街头，镜头平稳前移，行人与车流自然穿梭，霓虹灯逐渐亮起，空气中带一点潮湿反光，整体节奏克制而有电影感。'
  },
  {
    key: 'ocean-voyage',
    label: '海边航行',
    prompt: '第一人称站在船头，海风掠过镜头，远处海面被夕阳切开层层金光，镜头轻微摇摆并缓慢推进，海鸥偶尔掠过天空，氛围开阔安静。'
  },
  {
    key: 'cycling',
    label: '骑行通勤',
    prompt: '清晨城市通勤场景，跟拍一位骑自行车的人穿过林荫路和街角，光影快速掠过地面，人物动作轻松自然，镜头切换稳定流畅。'
  },
  {
    key: 'forest-stream',
    label: '森林溪流',
    prompt: '森林深处的溪流缓慢流动，阳光从树叶缝隙中洒下，镜头低角度贴近水面平移，水波、雾气和飞虫形成丰富层次，整体宁静治愈。'
  },
  {
    key: 'street-night',
    label: '夜色街景',
    prompt: '雨后夜晚街道，镜头从街角缓慢推进，地面积水映出路灯和招牌反光，行人撑伞经过，画面节奏松弛，电影级夜景质感。'
  }
]

export const createVideoPromptChips = (templates: VideoPromptTemplate[]): VideoPromptChip[] =>
  templates.map((item) => ({ key: item.key, label: item.label }))

export const fillVideoPromptFromTemplate = (template: VideoPromptTemplate) => template.prompt

export const pickRandomVideoPromptTemplate = (templates: VideoPromptTemplate[]) => {
  if (templates.length === 0) {
    throw new Error('video prompt templates are empty')
  }

  const index = Math.floor(Math.random() * templates.length)
  return templates[index]
}

export const getVideoToolModelConfig = (
  modelId: string,
  models: VideoToolModelConfig[] = VIDEO_TOOL_MODELS
) => models.find((item) => item.id === modelId) || models[0] || VIDEO_TOOL_MODELS[0]

export const resolveAllowedVideoMode = (
  requestedMode: VideoGenerationMode,
  model: VideoToolModelConfig
): VideoGenerationMode => {
  if (requestedMode === 'image' && !model.supportsImageReference) {
    return 'text'
  }
  if (requestedMode === 'text' && !model.supportsText && model.supportsImageReference) {
    return 'image'
  }
  return requestedMode
}

export const createReferenceSlots = <T extends VideoReferenceSource>(
  references: Array<T | null>,
  maxReferenceImages: number
) => {
  const max = Math.max(maxReferenceImages, 0)
  const lastFilledIndex = references.reduce(
    (lastIndex, reference, index) => (reference ? index : lastIndex),
    -1
  )
  const slotCount = Math.min(max, Math.max(1, lastFilledIndex + 2))
  return Array.from({ length: slotCount }, (_, index) => references[index] ?? null)
}

export const buildVideoReferencePayload = (
  mode: VideoGenerationMode,
  references: Array<VideoReferenceSource | null>,
  maxReferenceImages: number
): VideoReferencePayload => {
  if (mode !== 'image' || maxReferenceImages <= 0) {
    return { reference_mode: 'none' }
  }

  const validReferences = references
    .filter((item): item is VideoReferenceSource => !!item && !!item.url)
    .slice(0, maxReferenceImages)

  const imageReferences = validReferences.filter((reference) => !reference.mediaType || reference.mediaType === 'image')
  const videoReferences = validReferences.filter((reference) => reference.mediaType === 'video')
  const visualReferences = [...imageReferences, ...videoReferences]
  const audioReferences = validReferences.filter((reference) => reference.mediaType === 'audio')

  if (visualReferences.length === 0) {
    return { reference_mode: 'none' }
  }

  if (imageReferences.length === 1 && videoReferences.length === 0 && audioReferences.length === 0) {
    const [reference] = imageReferences
    return {
      reference_mode: 'single',
      image_url: reference.url,
      image_local_path: reference.localPath
    }
  }

  const payload: VideoReferencePayload = {
    reference_mode: 'multiple'
  }
  if (imageReferences.length > 0) {
    payload.reference_image_urls = imageReferences.map((reference) => reference.localPath || reference.url)
  }
  if (videoReferences.length > 0) {
    payload.reference_video_urls = videoReferences.map((reference) => reference.url)
  }
  if (audioReferences.length > 0) {
    payload.reference_voice_urls = audioReferences.map((reference) => reference.url)
  }
  return payload
}
