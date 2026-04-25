<template>
  <div class="toolbox-workspace">
    <aside class="toolbox-sidebar">
      <div class="sidebar-brand">
        <div class="brand-mark">星</div>
        <div class="brand-copy">
          <strong>星巨 Drama</strong>
          <span>创作工具箱</span>
        </div>
      </div>

      <button class="home-entry" type="button" @click="router.push('/')">
        <el-icon><House /></el-icon>
        <span>返回首页</span>
      </button>

      <nav class="sidebar-section">
        <p class="section-label">创造</p>
        <button
          v-for="item in createNav"
          :key="item.key"
          type="button"
          class="side-nav-item"
          :class="{ 'is-active': activeCategory === item.key }"
          @click="activeCategory = item.key"
        >
          <el-icon>
            <component :is="item.icon" />
          </el-icon>
          <span>{{ item.label }}</span>
        </button>
      </nav>

      <nav class="sidebar-section">
        <p class="section-label">资产</p>
        <button class="side-nav-item" type="button" @click="router.push('/teams')">
          <el-icon><User /></el-icon>
          <span>角色与团队</span>
        </button>
        <button class="side-nav-item" type="button" @click="router.push('/asset-library')">
          <el-icon><Files /></el-icon>
          <span>媒体素材</span>
        </button>
      </nav>

      <nav class="sidebar-section">
        <p class="section-label">启发</p>
        <button class="side-nav-item is-muted" type="button">
          <el-icon><Collection /></el-icon>
          <span>模板</span>
        </button>
        <button class="side-nav-item is-muted" type="button">
          <el-icon><Reading /></el-icon>
          <span>教程</span>
        </button>
      </nav>

      <nav class="sidebar-section pinned-section">
        <p class="section-label">已置顶工具</p>
        <button
          class="side-nav-item all-tool-entry"
          type="button"
          :class="{ 'is-active': !showPinnedOnly }"
          @click="showPinnedOnly = false"
        >
          <el-icon><Grid /></el-icon>
          <span>所有工具</span>
        </button>

        <button
          v-for="tool in pinnedTools"
          :key="`pinned-${tool.key}`"
          type="button"
          class="pinned-tool"
          @click="openTool(tool)"
        >
          <span class="pinned-thumb" :style="{ background: tool.accent }">
            <el-icon>
              <component :is="tool.icon" />
            </el-icon>
          </span>
          <span>{{ tool.title }}</span>
        </button>

        <p v-if="pinnedTools.length === 0" class="pin-empty">点击图钉后会出现在这里</p>
      </nav>
    </aside>

    <main class="toolbox-main">
      <header class="toolbox-topbar">
        <div class="topbar-left">
          <button type="button" class="back-button" @click="goBack">
            <el-icon><ArrowLeft /></el-icon>
          </button>
          <div>
            <p class="breadcrumb">工具箱 / {{ activeCategoryLabel }}</p>
            <h1>所有工具</h1>
          </div>
        </div>
        <div class="topbar-actions">
          <button type="button" class="ghost-button" @click="showPinnedOnly = !showPinnedOnly">
            {{ showPinnedOnly ? '显示全部' : '只看置顶' }}
          </button>
          <button type="button" class="ghost-button" @click="expandAll = !expandAll">
            {{ expandAll ? '收起分类' : '全部展开' }}
          </button>
        </div>
      </header>

      <section class="spotlight-panel">
        <div class="spotlight-copy">
          <span class="eyebrow">SMART TOOLBOX</span>
          <h2>{{ spotlightTitle }}</h2>
          <p>{{ spotlightDescription }}</p>
        </div>
        <button type="button" class="primary-launch" @click="openTool(featuredTool)">
          进入推荐工具
        </button>
      </section>

      <section class="all-tools-panel">
        <div class="panel-heading">
          <div>
            <h2>所有工具</h2>
            <p>点击图钉会变色，并把工具同步到左侧“已置顶工具”。可用工具会直接进入页面，灰色工具后续开放。</p>
          </div>
          <button type="button" class="text-button" @click="expandAll = true">全部展开</button>
        </div>

        <div class="tool-category-grid">
          <article
            v-for="category in visibleCategories"
            :key="category.key"
            class="tool-category-card"
          >
            <header class="category-header">
              <div>
                <div class="category-title">
                  <el-icon>
                    <component :is="category.icon" />
                  </el-icon>
                  <strong>{{ category.label }}</strong>
                </div>
                <small>{{ category.description }}</small>
              </div>
              <span class="category-count">{{ category.tools.length }}</span>
            </header>

            <div class="tool-list">
              <button
                v-for="tool in category.tools"
                :key="tool.key"
                type="button"
                class="tool-row"
                :class="{ 'is-disabled': tool.disabled }"
                @click="openTool(tool)"
              >
                <button
                  type="button"
                  class="pin-button"
                  :class="{ 'is-pinned': isPinned(tool.key) }"
                  :title="isPinned(tool.key) ? '取消置顶' : '置顶到左侧'"
                  @click.stop="togglePin(tool.key)"
                >
                  <el-icon><Pointer /></el-icon>
                </button>
                <span class="tool-icon" :style="{ background: tool.accent }">
                  <el-icon>
                    <component :is="tool.icon" />
                  </el-icon>
                </span>
                <span class="tool-copy">
                  <strong>{{ tool.title }}</strong>
                  <small>{{ tool.description }}</small>
                </span>
                <span class="tool-status">{{ tool.disabled ? '即将开放' : '进入' }}</span>
              </button>
            </div>
          </article>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowLeft,
  Brush,
  Collection,
  Files,
  Film,
  Grid,
  Headset,
  House,
  MagicStick,
  Microphone,
  Picture,
  Pointer,
  Reading,
  User,
  VideoCamera
} from '@element-plus/icons-vue'

type ToolCategoryKey = 'video' | 'image' | 'style' | 'world' | 'audio'

interface ToolboxItem {
  key: string
  title: string
  description: string
  category: ToolCategoryKey
  icon: any
  accent: string
  route?: string | { path: string; query?: Record<string, string> }
  disabled?: boolean
}

interface ToolboxCategory {
  key: ToolCategoryKey
  label: string
  description: string
  icon: any
  tools: ToolboxItem[]
}

const router = useRouter()
const pinnedStorageKey = 'xinggen.toolbox.pinned'
const expandAll = ref(true)
const showPinnedOnly = ref(false)
const activeCategory = ref<ToolCategoryKey>('video')

const categories: ToolboxCategory[] = [
  {
    key: 'video',
    label: '视频',
    description: '生成、重塑、同步和增强视频镜头',
    icon: VideoCamera,
    tools: [
      {
        key: 'image-to-video',
        title: '帧到视频',
        description: '上传参考图生成镜头',
        category: 'video',
        icon: Picture,
        accent: 'linear-gradient(135deg, #23c4ff, #6f7cff)',
        route: { path: '/tools/text-to-video', query: { mode: 'image' } }
      },
      {
        key: 'text-to-video',
        title: '文字转视频',
        description: '输入提示词生成视频',
        category: 'video',
        icon: Film,
        accent: 'linear-gradient(135deg, #ff36bf, #8f5cff)',
        route: '/tools/text-to-video'
      },
      {
        key: 'smart-cover',
        title: '智能封面',
        description: '从视频中提炼封面',
        category: 'video',
        icon: MagicStick,
        accent: 'linear-gradient(135deg, #ff9f43, #ff4d6d)',
        disabled: true
      },
      {
        key: 'edit-video',
        title: '编辑视频',
        description: '剪辑、替换和扩展镜头',
        category: 'video',
        icon: Brush,
        accent: 'linear-gradient(135deg, #22c55e, #14b8a6)',
        disabled: true
      },
      {
        key: 'motion-sync',
        title: '运动同步',
        description: '同步人物和镜头运动',
        category: 'video',
        icon: VideoCamera,
        accent: 'linear-gradient(135deg, #38bdf8, #2563eb)',
        disabled: true
      },
      {
        key: 'lip-sync',
        title: '唇语同步',
        description: '让角色口型匹配音频',
        category: 'video',
        icon: Microphone,
        accent: 'linear-gradient(135deg, #f97316, #ec4899)',
        disabled: true
      }
    ]
  },
  {
    key: 'image',
    label: '图像',
    description: '生成、参考、编辑和放大图片素材',
    icon: Picture,
    tools: [
      {
        key: 'text-to-image',
        title: '创建图像',
        description: '输入提示词生成图片',
        category: 'image',
        icon: Picture,
        accent: 'linear-gradient(135deg, #06b6d4, #3b82f6)',
        route: { path: '/tools/text-to-image', query: { mode: 'text' } }
      },
      {
        key: 'reference-to-image',
        title: '图像变化',
        description: '基于参考图生成新图',
        category: 'image',
        icon: MagicStick,
        accent: 'linear-gradient(135deg, #ff36bf, #f59e0b)',
        route: { path: '/tools/text-to-image', query: { mode: 'reference' } }
      },
      {
        key: 'edit-image',
        title: '编辑图像',
        description: '局部重绘和细节修正',
        category: 'image',
        icon: Brush,
        accent: 'linear-gradient(135deg, #a855f7, #ec4899)',
        disabled: true
      },
      {
        key: 'upscale-image',
        title: '图像放大',
        description: '提升清晰度和尺寸',
        category: 'image',
        icon: Grid,
        accent: 'linear-gradient(135deg, #22c55e, #84cc16)',
        disabled: true
      }
    ]
  },
  {
    key: 'audio',
    label: '声音的',
    description: '声音、音乐、旁白和语音克隆',
    icon: Headset,
    tools: [
      {
        key: 'voice-over',
        title: '制作旁白',
        description: '为剧情生成旁白',
        category: 'audio',
        icon: Microphone,
        accent: 'linear-gradient(135deg, #60a5fa, #a78bfa)',
        disabled: true
      },
      {
        key: 'music-create',
        title: '创作音乐',
        description: '生成场景配乐',
        category: 'audio',
        icon: Headset,
        accent: 'linear-gradient(135deg, #f43f5e, #f97316)',
        disabled: true
      },
      {
        key: 'voice-clone',
        title: '语音克隆',
        description: '复刻角色声音',
        category: 'audio',
        icon: User,
        accent: 'linear-gradient(135deg, #14b8a6, #0ea5e9)',
        disabled: true
      }
    ]
  },
  {
    key: 'world',
    label: '世界',
    description: '世界观、场景和角色上下文资产',
    icon: Collection,
    tools: [
      {
        key: 'create-world',
        title: '创建世界',
        description: '沉淀统一世界观',
        category: 'world',
        icon: Collection,
        accent: 'linear-gradient(135deg, #8b5cf6, #06b6d4)',
        disabled: true
      },
      {
        key: 'camera-world',
        title: '3D世界摄像头',
        description: '规划空间镜头运动',
        category: 'world',
        icon: VideoCamera,
        accent: 'linear-gradient(135deg, #64748b, #0f172a)',
        disabled: true
      },
      {
        key: 'scene-actor',
        title: '场景演员',
        description: '管理角色和场景关系',
        category: 'world',
        icon: User,
        accent: 'linear-gradient(135deg, #facc15, #f97316)',
        disabled: true
      }
    ]
  },
  {
    key: 'style',
    label: '特点',
    description: '角色、风格、模板和创作灵感',
    icon: MagicStick,
    tools: [
      {
        key: 'character-create',
        title: '创建角色',
        description: '沉淀角色设定资产',
        category: 'style',
        icon: User,
        accent: 'linear-gradient(135deg, #ff36bf, #ef4444)',
        disabled: true
      },
      {
        key: 'library-browse',
        title: '浏览图书馆',
        description: '查看模板和教程',
        category: 'style',
        icon: Reading,
        accent: 'linear-gradient(135deg, #38bdf8, #818cf8)',
        disabled: true
      }
    ]
  }
]

const createNav = computed(() =>
  categories.map((category) => ({
    key: category.key,
    label: category.label,
    icon: category.icon
  }))
)

const loadPinnedKeys = () => {
  try {
    const raw = window.localStorage.getItem(pinnedStorageKey)
    const parsed = raw ? JSON.parse(raw) : null
    if (Array.isArray(parsed)) {
      return parsed.filter((item): item is string => typeof item === 'string')
    }
  } catch {
    // Ignore invalid local storage and fall back to sensible defaults.
  }
  return ['text-to-video', 'image-to-video', 'text-to-image']
}

const pinnedKeys = ref<string[]>(loadPinnedKeys())
const allTools = computed(() => categories.flatMap((category) => category.tools))
const activeCategoryData = computed(() => categories.find((item) => item.key === activeCategory.value) || categories[0])
const activeCategoryLabel = computed(() => activeCategoryData.value.label)
const spotlightTitle = computed(() => `${activeCategoryData.value.label}工具集`)
const spotlightDescription = computed(() => activeCategoryData.value.description)
const featuredTool = computed(() => activeCategoryData.value.tools.find((tool) => !tool.disabled) || allTools.value[0])
const pinnedTools = computed(() =>
  pinnedKeys.value
    .map((key) => allTools.value.find((tool) => tool.key === key))
    .filter((tool): tool is ToolboxItem => Boolean(tool))
)

const visibleCategories = computed(() => {
  const source = expandAll.value ? categories : categories.filter((item) => item.key === activeCategory.value)
  if (!showPinnedOnly.value) return source

  return source
    .map((category) => ({
      ...category,
      tools: category.tools.filter((tool) => isPinned(tool.key))
    }))
    .filter((category) => category.tools.length > 0)
})

const isPinned = (key: string) => pinnedKeys.value.includes(key)

const togglePin = (key: string) => {
  pinnedKeys.value = isPinned(key)
    ? pinnedKeys.value.filter((item) => item !== key)
    : [key, ...pinnedKeys.value].slice(0, 12)
}

const openTool = (tool: ToolboxItem | undefined) => {
  if (!tool || tool.disabled || !tool.route) return
  router.push(tool.route)
}

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
    return
  }
  router.push('/')
}

watch(
  pinnedKeys,
  (keys) => {
    window.localStorage.setItem(pinnedStorageKey, JSON.stringify(keys))
  },
  { deep: true }
)
</script>

<style scoped>
.toolbox-workspace {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 18px;
  padding: 14px;
  background:
    radial-gradient(circle at 16% 10%, rgba(0, 163, 255, 0.14), transparent 24%),
    radial-gradient(circle at 68% 16%, rgba(255, 47, 190, 0.12), transparent 22%),
    #0b0d10;
  color: #f5f7fb;
}

.toolbox-sidebar,
.spotlight-panel,
.all-tools-panel {
  border: 1px solid rgba(255, 255, 255, 0.08);
  background: rgba(21, 24, 29, 0.96);
  box-shadow: 0 24px 80px rgba(0, 0, 0, 0.3);
}

.toolbox-sidebar {
  position: sticky;
  top: 14px;
  height: calc(100vh - 28px);
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 16px;
  border-radius: 24px;
  overflow-y: auto;
}

.sidebar-brand {
  display: grid;
  grid-template-columns: 40px 1fr;
  align-items: center;
  gap: 10px;
}

.brand-mark,
.pinned-thumb,
.tool-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-weight: 900;
}

.brand-mark {
  width: 40px;
  height: 40px;
  border-radius: 14px;
  background: linear-gradient(135deg, #00a3ff, #23d5ff);
}

.brand-copy strong,
.brand-copy span {
  display: block;
}

.brand-copy strong {
  font-size: 16px;
}

.brand-copy span,
.section-label,
.pin-empty,
.breadcrumb,
.spotlight-panel p,
.panel-heading p,
.category-header small,
.tool-copy small,
.tool-status {
  color: #8f99a8;
}

.home-entry,
.side-nav-item,
.pinned-tool,
.back-button,
.ghost-button,
.text-button,
.primary-launch,
.tool-row,
.pin-button {
  border: 0;
  cursor: pointer;
  font-family: inherit;
}

.home-entry,
.side-nav-item,
.pinned-tool {
  width: 100%;
  display: grid;
  grid-template-columns: 26px 1fr;
  align-items: center;
  gap: 8px;
  padding: 10px;
  border-radius: 12px;
  color: #dce5ee;
  background: transparent;
  text-align: left;
}

.home-entry {
  background: rgba(255, 255, 255, 0.06);
}

.sidebar-section {
  display: grid;
  gap: 6px;
}

.section-label {
  margin: 0 0 2px;
  font-size: 12px;
}

.side-nav-item:hover,
.home-entry:hover,
.pinned-tool:hover,
.side-nav-item.is-active {
  background: rgba(255, 255, 255, 0.08);
  color: #fff;
}

.side-nav-item.is-muted {
  opacity: 0.72;
}

.pinned-section {
  margin-top: auto;
}

.all-tool-entry.is-active,
.pinned-tool:hover {
  box-shadow: inset 0 0 0 1px rgba(255, 47, 190, 0.55);
  background: linear-gradient(90deg, rgba(255, 47, 190, 0.22), rgba(255, 255, 255, 0.06));
}

.pinned-thumb {
  width: 26px;
  height: 26px;
  border-radius: 8px;
}

.pin-empty {
  margin: 4px 0 0;
  font-size: 12px;
}

.toolbox-main {
  display: grid;
  align-content: start;
  gap: 16px;
}

.toolbox-topbar,
.topbar-left,
.topbar-actions,
.panel-heading,
.category-header {
  display: flex;
  align-items: center;
}

.toolbox-topbar,
.panel-heading,
.category-header {
  justify-content: space-between;
}

.toolbox-topbar {
  min-height: 52px;
}

.topbar-left {
  gap: 12px;
}

.back-button {
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  color: #f8fafc;
  background: rgba(255, 255, 255, 0.08);
}

.back-button:hover {
  background: rgba(255, 255, 255, 0.14);
}

.breadcrumb,
.toolbox-topbar h1,
.spotlight-panel h2,
.panel-heading h2 {
  margin: 0;
}

.breadcrumb {
  font-size: 12px;
}

.toolbox-topbar h1 {
  font-size: 20px;
}

.topbar-actions {
  gap: 8px;
}

.ghost-button,
.text-button {
  padding: 9px 13px;
  border-radius: 12px;
  color: #e7edf6;
  background: rgba(255, 255, 255, 0.08);
}

.text-button {
  color: #ff5ccd;
  background: transparent;
}

.spotlight-panel {
  display: flex;
  justify-content: space-between;
  gap: 24px;
  padding: 24px;
  border-radius: 26px;
  background:
    radial-gradient(circle at 82% 14%, rgba(255, 47, 190, 0.28), transparent 30%),
    linear-gradient(135deg, rgba(28, 32, 39, 0.98), rgba(17, 20, 25, 0.98));
}

.eyebrow {
  display: inline-block;
  margin-bottom: 8px;
  color: #ff36bf;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 0.14em;
}

.spotlight-panel h2 {
  font-size: 30px;
}

.spotlight-panel p {
  max-width: 600px;
  line-height: 1.7;
}

.primary-launch {
  align-self: end;
  padding: 13px 20px;
  border-radius: 14px;
  color: #fff;
  background: linear-gradient(135deg, #ff25c2, #7c5cff);
  box-shadow: 0 16px 34px rgba(255, 37, 194, 0.22);
  font-weight: 900;
}

.all-tools-panel {
  padding: 18px;
  border-radius: 26px;
}

.panel-heading {
  gap: 16px;
  margin-bottom: 16px;
}

.tool-category-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(240px, 1fr));
  gap: 12px;
}

.tool-category-card {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid rgba(255, 255, 255, 0.07);
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.045);
}

.category-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 3px;
}

.category-count {
  min-width: 28px;
  padding: 3px 8px;
  border-radius: 999px;
  color: #b9c3cf;
  background: rgba(255, 255, 255, 0.08);
  text-align: center;
  font-size: 12px;
}

.tool-list {
  display: grid;
  gap: 4px;
}

.tool-row {
  display: grid;
  grid-template-columns: 28px 34px minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  min-height: 52px;
  padding: 8px;
  border-radius: 12px;
  color: #e8edf5;
  background: transparent;
  text-align: left;
}

.tool-row:hover {
  background: rgba(255, 255, 255, 0.075);
}

.tool-row.is-disabled {
  opacity: 0.55;
}

.pin-button {
  width: 26px;
  height: 26px;
  padding: 0;
  border-radius: 8px;
  color: #7d8794;
  background: transparent;
}

.pin-button:hover,
.pin-button.is-pinned {
  color: #ff36bf;
}

.pin-button.is-pinned {
  filter: drop-shadow(0 0 8px rgba(255, 54, 191, 0.5));
}

.tool-icon {
  width: 34px;
  height: 34px;
  border-radius: 11px;
}

.tool-copy {
  display: grid;
  gap: 2px;
  min-width: 0;
}

.tool-copy strong,
.tool-copy small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tool-status {
  font-size: 12px;
}

@media (max-width: 1180px) {
  .toolbox-workspace {
    grid-template-columns: 1fr;
  }

  .toolbox-sidebar {
    position: static;
    height: auto;
  }

  .tool-category-grid {
    grid-template-columns: repeat(2, minmax(220px, 1fr));
  }
}

@media (max-width: 720px) {
  .toolbox-workspace {
    padding: 8px;
  }

  .toolbox-topbar,
  .spotlight-panel,
  .panel-heading {
    flex-direction: column;
    align-items: flex-start;
  }

  .tool-category-grid {
    grid-template-columns: 1fr;
  }
}
</style>
