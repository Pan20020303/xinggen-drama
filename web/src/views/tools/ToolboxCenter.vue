<template>
  <div class="page-container">
    <div class="content-wrapper animate-fade-in">
      <AppHeader :fixed="false">
        <template #left>
          <div class="page-title">
            <h1>工具箱</h1>
            <span class="subtitle">集中放置常用创作工具和快捷入口</span>
          </div>
        </template>
      </AppHeader>

      <div class="toolbox-grid">
        <el-card class="tool-card" shadow="hover" @click="goTextToImage">
          <template #header>
            <div class="card-title">文生图</div>
          </template>
          <p>输入提示词直接生成图片，结果可归档到素材库做统一资产管理。</p>
          <el-button type="primary">进入工具</el-button>
        </el-card>

        <el-card class="tool-card" shadow="hover" @click="goReferenceToImage">
          <template #header>
            <div class="card-title">参考生图</div>
          </template>
          <p>上传参考图或从素材库选择参考图，进入工具后直接落在参考生图模式。</p>
          <el-button type="primary">进入工具</el-button>
        </el-card>

        <el-card class="tool-card" shadow="hover" @click="goTextToVideo">
          <template #header>
            <div class="card-title">文生视频</div>
          </template>
          <p>输入视频提示词直接发起视频生成任务，可快速使用预设模板和骰子随机灵感。</p>
          <el-button type="primary">进入工具</el-button>
        </el-card>

        <el-card class="tool-card" shadow="hover">
          <template #header>
            <div class="card-title">素材处理</div>
          </template>
          <p>后续可放置图片裁剪、批量压缩、格式转换等工具。</p>
          <el-button disabled>即将开放</el-button>
        </el-card>

        <el-card class="tool-card" shadow="hover">
          <template #header>
            <div class="card-title">创作捷径</div>
          </template>
          <p>后续可集中放置常用工作流入口，减少页面跳转成本。</p>
          <el-button disabled>即将开放</el-button>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { AppHeader } from '@/components/common'

const router = useRouter()

const goTextToImage = () => {
  router.push({ path: '/tools/text-to-image', query: { mode: 'text' } })
}

const goReferenceToImage = () => {
  router.push({ path: '/tools/text-to-image', query: { mode: 'reference' } })
}

const goTextToVideo = () => {
  router.push('/tools/text-to-video')
}
</script>

<style scoped>
.toolbox-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 20px;
}

.tool-card {
  min-height: 220px;
  cursor: pointer;
}

.card-title {
  font-size: 18px;
  font-weight: 700;
}

.tool-card p {
  margin: 0 0 20px;
  color: var(--text-secondary);
  line-height: 1.7;
}
</style>
