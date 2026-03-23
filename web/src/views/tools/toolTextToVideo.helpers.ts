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
}

export type VideoGenerationMode = 'text' | 'image'

export interface VideoToolModelConfig {
  id: string
  label: string
  provider: string
  supportsText: boolean
  supportsImageReference: boolean
  maxReferenceImages: number
  durationOptions: number[]
  resolutionOptions: string[]
  aspectRatioOptions: string[]
  defaultDuration: number
  defaultResolution: string
  defaultAspectRatio: string
}

export interface VideoReferencePayload {
  reference_mode: 'none' | 'single' | 'multiple'
  image_url?: string
  image_local_path?: string
  reference_image_urls?: string[]
}

export const VIDEO_TOOL_MODELS: VideoToolModelConfig[] = [
  {
    id: 'doubao-seedance-1-5-pro-251215',
    label: 'doubao-seedance-1-5-pro-251215',
    provider: 'doubao',
    supportsText: true,
    supportsImageReference: true,
    maxReferenceImages: 2,
    durationOptions: [5, 10],
    resolutionOptions: ['720p', '1080p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9'
  },
  {
    id: 'doubao-seedance-1-0-lite-t2v-250428',
    label: 'doubao-seedance-1-0-lite-t2v-250428',
    provider: 'doubao',
    supportsText: true,
    supportsImageReference: false,
    maxReferenceImages: 0,
    durationOptions: [5],
    resolutionOptions: ['720p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9'
  },
  {
    id: 'doubao-seedance-1-0-pro-fast-251015',
    label: 'doubao-seedance-1-0-pro-fast-251015',
    provider: 'doubao',
    supportsText: true,
    supportsImageReference: true,
    maxReferenceImages: 4,
    durationOptions: [5, 10],
    resolutionOptions: ['720p', '1080p'],
    aspectRatioOptions: ['16:9', '9:16'],
    defaultDuration: 5,
    defaultResolution: '720p',
    defaultAspectRatio: '16:9'
  }
]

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

export const getVideoToolModelConfig = (modelId: string) =>
  VIDEO_TOOL_MODELS.find((item) => item.id === modelId) || VIDEO_TOOL_MODELS[0]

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

export const createReferenceSlots = (
  references: Array<VideoReferenceSource | null>,
  maxReferenceImages: number
) => {
  const slotCount = Math.max(maxReferenceImages, 0)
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

  if (validReferences.length === 0) {
    return { reference_mode: 'none' }
  }

  if (validReferences.length === 1) {
    const [reference] = validReferences
    return {
      reference_mode: 'single',
      image_url: reference.url,
      image_local_path: reference.localPath
    }
  }

  return {
    reference_mode: 'multiple',
    reference_image_urls: validReferences.map((reference) => reference.localPath || reference.url)
  }
}
