# 前端界面盘点与 Stitch 交接说明（2026-03-20）

## 目标

本文件用于给 Stitch 提供一份可执行的前端 UI 重设计盘点。范围覆盖：

- 当前 Vue Router 已挂载的所有页面
- 当前全局框架与通用组件
- 关键业务弹窗与侧边工具
- 代码仓库中仍然存在、但当前未挂路由的历史页面/旧工作流

说明：

- 当前产品的主线是：项目列表 -> 项目管理 -> 章节工作流 -> 专业编辑器/工具箱/素材库。
- 全局为 Element Plus + 自定义样式系统。
- 当前存在多代 UI 混用：简洁白底、深色工具页、专业制作页、后台管理页风格均不统一。
- 本清单重点记录信息架构、页面模块、核心状态与典型交互，不做视觉方案限定。

---

## 一、全局框架

### 1.1 全局路由壳层

文件：`web/src/App.vue`

全局规则：

- 登录页、注册页、管理后台、专业制作页不显示左侧悬浮导航。
- 其他业务页默认显示左侧悬浮导航。
- 桌面端在有侧边悬浮导航时，主内容区域整体右移约 `96px`。

### 1.2 全局头部

文件：`web/src/components/common/AppHeader.vue`

通用元素：

- 左侧：Logo 或返回按钮 + 页面标题/副标题
- 中间：可插入步骤条、状态条、自定义业务导航
- 右侧：语言切换、主题切换、积分入口、头像下拉、页面自定义按钮

关联弹窗：

- `CreditDetailsDialog.vue`：点击积分后打开

### 1.3 左侧悬浮导航

文件：`web/src/components/common/FloatingQuickNav.vue`

非项目上下文：

- 首页
- 素材库
- 积分
- 工具箱
- 我的

项目上下文（进入 `/dramas/:id` 相关页面后切换）：

- 项目概览
- 章节管理
- 角色管理
- 场景列表
- 道具列表
- 资源列表

### 1.4 通用业务组件

路径：`web/src/components/common/`

关键组件：

- `ProjectCard.vue`：项目卡片
- `CreateDramaDialog.vue`：创建项目弹窗
- `CreditDetailsDialog.vue`：积分明细弹窗
- `ImageCropDialog.vue`：图片裁剪
- `ImagePreview.vue`：图片预览
- `StatCard.vue`：统计卡片
- `EmptyState.vue`：空状态
- `PageHeader.vue`：页面头部包装

---

## 二、当前在线页面（按路由）

## 2.1 认证与入口页

### A. 普通用户登录页

路由：`/login`
文件：`web/src/views/Login.vue`

页面结构：

- 背景插画场景（通过 `AuthSceneLayout`）
- 表单卡片
- 字段：邮箱、密码、图形验证码
- 主按钮：登录
- 次级链接：去注册、切换管理端登录
- 底部协议提示

关键状态：

- 验证码初始加载、点击刷新、登录失败自动刷新
- guest only

设计要点：

- 当前是品牌化登录页，适合重新定义品牌视觉
- 可把验证码、次级入口、协议文案做成更明确的信息层次

### B. 普通用户注册页

路由：`/register`
文件：`web/src/views/Register.vue`

页面结构：

- 与登录页同一布局壳层
- 字段：邮箱、密码、确认密码、图形验证码
- 主按钮：注册
- 次级链接：直接登录

关键状态：

- 注册失败刷新验证码
- guest only

### C. 管理端登录页

路由：`/admin/login`
文件：`web/src/views/admin/AdminLogin.vue`

页面结构：

- 与普通登录共用 `AuthSceneLayout`
- 字段：管理员邮箱、密码
- 主按钮：登录管理端
- 次级入口：返回普通用户登录

关键状态：

- admin guest only

---

## 2.2 首页 / 项目页

### D. 项目列表页

路由：`/`
文件：`web/src/views/drama/DramaList.vue`

页面结构：

- 顶部头部：标题、项目总数、创建新项目按钮
- 主体：项目卡片网格
- 卡片操作：上传封面、编辑、删除
- 空状态：无项目时引导创建
- 底部：吸底分页器
- 关联弹窗：
  - 创建项目弹窗 `CreateDramaDialog`
  - 编辑项目弹窗（内嵌）

卡片信息：

- 封面图
- 标题
- 描述
- 更新时间
- 章节数

关键状态：

- 加载中
- 无数据
- 上传封面成功/失败
- 编辑项目
- 删除确认

设计要点：

- 这是第一落点页，决定产品第一印象
- 项目卡片、筛选、分页、搜索值得统一重做

### E. 创建项目页（单独页）

路由：`/dramas/create`
文件：`web/src/views/drama/DramaCreate.vue`

页面结构：

- 顶部：返回 + 页面标题
- 中部：单卡片表单
- 字段：项目标题、项目描述
- 按钮：取消、创建项目

说明：

- 当前线上主流程更多用的是 `CreateDramaDialog` 弹窗，这个页仍保留。

### F. 创建项目弹窗

文件：`web/src/components/common/CreateDramaDialog.vue`

结构：

- 标题 + 描述文案
- 字段：项目标题、项目描述、风格
- 风格默认：`custom`（无风格 / 用户自定义）
- 按钮：取消、创建项目

这是重设计时必须保留的关键弹窗。

---

## 2.3 项目管理页

### G. 项目管理总览页

路由：`/dramas/:id`
文件：`web/src/views/drama/DramaManagement.vue`

页面结构：

- 顶部：返回项目列表 + 当前项目标题/描述
- 内容区由 `tab` 驱动，但顶部 tab header 已隐藏，实际靠左侧悬浮导航切换

内部页面分区：

1. `overview` 项目概览
- 统计卡片：章节数、角色数、场景数、道具数
- 项目信息卡：名称、创建时间、描述、状态
- 无章节时有创建首章引导

2. `episodes` 章节管理
- 顶部：章节列表标题 + 创建新章节
- 列表：章节文件夹卡片（非表格）
- 卡片字段：章节编号、标题、镜头数、创建时间、状态
- 操作：进入编辑、删除
- 空状态：无章节

3. `characters` 角色管理
- 顶部：提取角色、添加角色
- 角色卡片：头像/图像、角色名、角色类型、描述
- 操作：编辑、生成形象、删除
- 空状态

4. `scenes` 场景列表
- 场景卡：缩略图、名称、描述
- 操作：编辑等

5. `props` 道具列表
- 道具资产卡片（结构与角色/场景相似）

6. `assets` 资源列表
- 项目级资源展示

关联弹窗/选择器：

- 添加角色
- 提取角色
- 编辑角色
- 编辑场景
- 编辑道具
- 删除确认

设计要点：

- 当前是“单页多分区”架构，适合重设计为更稳定的二级信息架构
- 左侧项目导航已存在，应作为项目工作台主导航来源

---

## 2.4 章节工作流页

### H. 章节制作工作流

路由：`/dramas/:id/episode/:episodeNumber`
文件：`web/src/views/drama/EpisodeWorkflow.vue`

这是当前最复杂的业务页之一。

整体结构：

- 顶部：返回项目、章节标题、三步步骤条
  - 1 章节内容
  - 2 生成图片
  - 3 拆分分镜
- 中部根据 `currentStep` 切换三个阶段

#### 阶段 1：章节内容

模块：

- 大文本输入区
- 按钮：保存章节、润色文章
- 润色文章已改成 SSE 流式返回
- 已保存后显示章节内容只读态
- 提取结果提示：角色标签、场景标签

关键状态：

- 草稿编辑
- 保存成功
- 润色中（流式）
- 已提取角色/场景

#### 阶段 2：生成图片

模块：

- 角色图片区
  - 批量选择
  - 批量生成
  - 每个角色卡片支持：编辑提示词、AI 生成、上传图片、从素材库选择、加入素材库、删除
- 场景图片区
  - 批量选择
  - 批量生成
  - 每个场景卡片支持类似操作
- 图片创建弹窗（当前用于角色/场景图）

#### 阶段 3：拆分分镜

模块：

- 分镜列表/生成区
- 对分镜内容做拆分、编辑、继续到专业编辑器

当前重要弹窗与交互：

- 图片创建弹窗：文生图/图生图、提示词、模型、比例、参考图、历史结果
- 从素材库选择图片
- 上传图片
- 提示词编辑

设计要点：

- 这是主生产流程页，信息密度极高
- 建议重设计时拆成更清晰的“三阶段工作台”，而不是把所有操作平铺在同一视觉层

### I. 专业制作页

路由：`/dramas/:dramaId/episode/:episodeNumber/professional`
文件：`web/src/views/drama/ProfessionalEditor.vue`

整体结构：三栏式专业编辑器

1. 左栏：脚本结构 / 分镜列表
- 分镜条目列表
- 新增分镜
- 删除分镜
- 选中态

2. 中栏：时间线编辑区
- `VideoTimelineEditor`
- 视频素材时间轴
- 合成结果预览
- 空状态

3. 右栏：编辑面板 tab
- 镜头属性
- 镜头图片
- 视频生成
- 音效与配乐
- 视频合成

镜头属性 tab 细节：

- 场景 Scene
- 登场角色 Cast
- 道具 Props
- 视觉设置：景别、运镜、角度
- 叙事内容：Action / Result / Dialogue 等

镜头图片 tab 细节（从截图和代码可知）：

- 参考帧类型：首帧、尾帧、动作序列、关键帧
- 多参考图插槽
- 提示词
- 提取提示词 / 提示词优化
- 上传图片 / 从素材选择
- 生成结果列表

这是另一个核心高复杂度界面，适合 Stitch 重点拆解。

---

## 2.5 资产、账户、计费与工具

### J. 素材库页

路由：`/asset-library`（兼容 `/character-library`）
文件：`web/src/views/workflow/CharacterLibraryCenter.vue`

页面结构：

- 顶部：标题、副标题
- 工具栏：
  - tab：图片素材 / 视频素材 / 音频素材
  - 搜索框
- 主体：素材卡网格
- 卡片：预览、名称、类型 tag、收藏、分类、时间、查看、删除
- 底部：分页

关键状态：

- 收藏/取消收藏
- 查看素材
- 删除素材
- 空状态

### K. 账户中心

路由：`/settings/account`
文件：`web/src/views/settings/AccountCenter.vue`

页面结构：四张卡片

1. 头像设置
- 上传头像
- 清空头像
- 顶部头像预览

2. 基础信息
- 用户 ID、邮箱、角色、积分、创建时间

3. 修改密码
- 旧密码、新密码、确认密码

4. 快捷入口
- 进入项目列表
- 退出登录

### L. 积分购买页

路由：`/billing/purchase`
文件：`web/src/views/billing/CreditPurchase.vue`

页面结构：

- 顶部：页面标题
- 主体卡片内 tab：
  - 积分加量
  - 兑换码

积分加量模块：

- hero 区文案
- 三列方案卡：体验版 / 旗舰版 / 企业版
- 购买须知

兑换码模块：

- 输入兑换码
- 兑换按钮
- 提示文案

### M. 积分详情弹窗

文件：`web/src/components/common/CreditDetailsDialog.vue`

结构：

- 概览卡：剩余积分、本页获得、本页消耗、加购积分按钮
- tab：全部 / 获得 / 消耗
- 流水列表
- 分页

### N. 工具箱首页

路由：`/tools`
文件：`web/src/views/tools/ToolboxCenter.vue`

当前卡片：

- 文生图
- 参考生图
- 文生视频
- 素材处理（占位）
- 创作捷径（占位）

### O. 图片生成工具页

路由：`/tools/text-to-image`
文件：`web/src/views/tools/ToolTextToImage.vue`

整体结构：左右工作台

左侧表单：

- 模式切换：文生图 / 参考生图
- 参考图上传与素材选择
- 提示词
- 模型
- 比例
- 宽高
- 数量
- 预计积分
- 立即生成

右侧共享面板：

- 标签：图片 / 视频 / 音频
- 筛选：我的收藏 / 进行中
- 批量删除
- 瀑布流图片列表
- 批量生成组图组合卡片
- 悬停浮层按钮：收藏、加入素材库、模板复用
- 点击图片打开详情弹窗/侧栏
- 工具生成结果、素材库资产、批量删除、组图预览

这是 Stitch 重设计中的核心页面之一。

### P. 视频生成工具页

路由：`/tools/text-to-video`
文件：`web/src/views/tools/ToolTextToVideo.vue`

整体结构：复用图片工具的右侧面板，左侧为模型驱动表单

左侧表单：

- 模式切换：文生视频 / 图生视频
- 模型选择（模型能力不同）
- 图生视频时：紧凑参考图插槽（模型决定 1~N 个）
- 提示词
  - 文生视频：模板 chips + 骰子
  - 图生视频：提示词优化按钮，不显示模板 chips
- 时长
- 清晰度
- 比例
- 镜头运动
- 运动强度
- 预计积分
- 立即生成

右侧共享面板：

- 同图片工具：图片 / 视频 / 音频
- 图片素材可直接 `用作参考图`
- 视频生成结果可批量删除

这是当前最新改动最多的页面之一。

---

## 2.6 后台管理页

### Q. 管理后台 Layout

路由：`/admin`
文件：`web/src/views/admin/AdminLayout.vue`

作用：

- 提供后台统一布局与子路由出口
- 默认跳转 `/admin/users`

### R. 用户管理

路由：`/admin/users`
文件：`web/src/views/admin/AdminUsers.vue`

页面结构：

- 顶部：标题 + 说明 + 语言/主题/退出
- 主卡片：用户列表表格
- 表格字段：用户ID、邮箱、角色、状态、积分、创建时间、操作
- 操作弹窗：
  - 更新用户状态
  - 更新用户角色
- 分页

### S. 计费管理

路由：`/admin/billing`
文件：`web/src/views/admin/AdminBilling.vue`

页面结构：左右两块

1. 手动充值卡
- 用户 ID
- 充值积分
- 备注
- 执行充值

2. 积分流水表
- 用户 ID 过滤
- 查询 / 重置
- 流水表格
- 分页

### T. AI 模型配置

路由：`/admin/ai-config`
文件：`web/src/views/admin/AdminAIConfig.vue`

页面结构：

- 顶部：标题说明
- tab：文本 / 图片 / 视频
- 表格：模型配置列表
- 操作：刷新、新增配置、编辑、删除、启停、测试连接
- 弹窗表单字段：
  - 服务类型
  - 名称
  - Provider
  - BaseURL
  - API Key
  - Model
  - 单次扣分
  - 优先级
  - 默认/启用
  - Endpoint
  - Query Endpoint（视频）
  - Settings JSON

### U. Token 统计

路由：`/admin/token-stats`
文件：`web/src/views/admin/AdminTokenStats.vue`

页面结构：

- 顶部标题
- 筛选卡：服务类型、时间范围、查询、重置
- 概览卡：Prompt / Completion / Total / 模型数
- 表格：按模型汇总

---

## 三、仍存在但当前不在主路由中的页面 / 旧工作流

这些页面还在代码库中，可能是旧版流程、拆分中的子页面，Stitch 设计时需要决定保留、合并还是废弃。

### V. CharacterExtraction

文件：`web/src/views/workflow/CharacterExtraction.vue`

旧版角色提取流程页。

### W. CharacterImages

文件：`web/src/views/workflow/CharacterImages.vue`

旧版角色图片生成页。

### X. DramaSettings

文件：`web/src/views/workflow/DramaSettings.vue`

项目设置页。

### Y. ScriptEdit

文件：`web/src/views/script/ScriptEdit.vue`

旧版剧本编辑页。

### Z. StoryboardEdit

文件：`web/src/views/storyboard/StoryboardEdit.vue`

旧版分镜编辑页。

### AA. Generation / ImageGeneration

文件：`web/src/views/generation/ImageGeneration.vue`

旧版图片生成页，带历史组件：

- `GenerateImageDialog.vue`
- `ImageDetailDialog.vue`

### AB. TimelineEditor

文件：`web/src/views/editor/TimelineEditor.vue`

旧版时间线页。

### AC. Dashboard / DramaWorkflow / VideoGeneration / SceneImages / StoryboardGeneration / settings/AIConfig / settings/SystemSettings

这些页面在当前路由中未使用，但仍存在代码：

- `web/src/views/dashboard/Dashboard.vue`
- `web/src/views/drama/DramaWorkflow.vue`
- `web/src/views/generation/VideoGeneration.vue`
- `web/src/views/workflow/SceneImages.vue`
- `web/src/views/workflow/StoryboardGeneration.vue`
- `web/src/views/settings/AIConfig.vue`
- `web/src/views/settings/SystemSettings.vue`

建议 Stitch 设计前先确认：

- 是否彻底废弃
- 是否吸收为当前主工作流的子模块
- 是否需要迁移视觉但不保留独立入口

---

## 四、关键弹窗与覆盖层（Stitch 不能漏）

### 4.1 项目与账户

- `CreateDramaDialog.vue`：创建项目
- `CreditDetailsDialog.vue`：积分明细
- 头像上传/清空

### 4.2 章节工作流相关

- 图片创建弹窗（角色/场景图）
- 提示词编辑弹窗
- 从素材库选择图
- 上传图裁剪/预览
- 分镜结果与镜头图选择器

### 4.3 工具页相关

- 图片详情面板 / 弹窗
- 组图预览与轮播
- 参考图素材选择弹窗
- 视频生成右侧共享素材面板

### 4.4 后台相关

- 用户状态弹窗
- 用户角色弹窗
- AI 配置创建/编辑弹窗

---

## 五、当前产品的信息架构问题（给 Stitch 的重点提醒）

### 5.1 风格割裂

当前至少存在四套视觉语义：

- 普通白底项目管理/工作流
- 深色图片/视频工具
- 专业编辑器
- 后台管理控制台

### 5.2 信息层级不稳定

典型问题：

- 同一业务对象既出现在页面，也出现在弹窗，也出现在右侧面板
- 旧页面和新页面并存，用户路径不唯一
- 图片、视频、素材、参考图在不同页面中的角色定义不一致

### 5.3 需要统一的设计系统对象

Stitch 设计时建议先抽象以下对象：

- `Project` 项目
- `Episode` 章节
- `Shot / Storyboard` 镜头/分镜
- `Character / Scene / Prop` 结构化内容资产
- `Asset` 素材库资产
- `Generated Result` 工具或流程生成结果
- `Credit` 积分与计费记录
- `AI Model Config` 模型配置

---

## 六、建议给 Stitch 的交付方式

建议 Stitch 先按下面的页面组重做，而不是逐页零散出图：

### Group 1：认证与入口

- 登录
- 注册
- 管理端登录

### Group 2：主工作台

- 项目列表
- 创建项目弹窗
- 项目管理（含项目内左侧导航）

### Group 3：章节制作工作流

- 章节内容
- 生成图片
- 拆分分镜
- 图片创建弹窗 / 提示词弹窗

### Group 4：专业编辑器

- 左分镜列表
- 中时间线
- 右编辑 panel 多 tab

### Group 5：资产与工具

- 素材库
- 工具箱首页
- 图片生成工具
- 视频生成工具

### Group 6：账户与商业化

- 账户中心
- 积分详情弹窗
- 积分购买页

### Group 7：管理后台

- 用户管理
- 计费管理
- 模型配置
- Token 统计

---

## 七、可以直接交给 Stitch 的设计任务说明

下面这段可以直接作为 Stitch 的输入基础：

> 请为一个 AI 漫剧创作平台重新设计前端 UI。平台包含普通用户端、专业制作端、工具箱和后台管理端。请先统一信息架构与设计系统，再逐组输出关键页面。重点页面包括：项目列表、项目管理、章节三步工作流、专业编辑器、素材库、图片生成工具、视频生成工具、账户中心、积分购买页、后台管理。当前产品存在白底业务页、深色工具页、专业编辑器、后台控制台四套割裂风格，需要统一为一套可扩展的系统。请优先保证：层级清晰、导航稳定、资产与生成结果关系清晰、复杂工作流可持续扩展。

---

## 八、补充说明

- 当前前端技术栈：Vue 3 + Vue Router + Element Plus
- 当前全局头部和左侧悬浮导航已存在，但需要重构为统一规范
- 图片/视频工具页近几次改动最多，属于最新页面，可作为未来设计系统试点
- 专业编辑器与章节工作流是最复杂的业务区，Stitch 需要优先做模块化重构，而不是只做视觉皮肤
