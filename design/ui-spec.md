# OmniCraft UI 设计规格

> ℹ️ **生成状态**：本文件由 Gemini 批量生成，已完成初始内容填充。全局规范（Design Tokens、Interaction Patterns）和组件规范（Component 章节）可直接用于实现。以下偏差需 Agent 实现时注意：
>
> 1. **部分页面「核心组件清单」仍为模板默认值**（`EmptyState/LoadingSpinner`），Agent 应参考对应 Task 的 `ui_spec_ref` 和 `design/design-system.md` 组件规范获取真实组件列表。
> 2. **表单类页面的「响应式规则」已修正**（login/register/settings/judge exam/rehab/messages/appeals 等 15 个页面），但个别页面可能仍有遗留。
>
> Agent 在实现前端时，优先以 `## Component:` 具体组件的规范和 `design/design-system.md` 为准；发现不一致时以设计规范为准。（注：历史 `UI Design.md` 已归档至 `docs/archive/`，不再作为视觉权威。）

---

<!-- Gemini 生成内容从此行开始 -->

## Section Index（索引）

> 本索引由 2026-07-23 文档瘦身生成，后续由 doc-validator（UI 治理门 U-12）接管自动校验，请勿手改。
> 使用方式：`grep -n "## Component: TagBadge" design/ui-spec.md` 定位后按节阅读。

### Global（2）
- Global Design Tokens
- Global Interaction Patterns

### Pages（50）
- Page: 访客落地页
- Page: / 首页
- Page: /recommend 推荐流
- Page: /search 搜索页
- Page: /ips IP 库
- Page: /login 登录页
- Page: /register 注册页
- Page: /ip/[ipId] IP 详情页（含类目就地切换，U-01 并入原独立类目页）
- Page: /ip/[ipId]/discussions 讨论区列表
- Page: /ip/[ipId]/discussions/[discussionId] 讨论详情
- Page: /ip/[ipId]/discussions/new 发帖页
- Page: /content/[contentId] 内容详情页
- Page: /original 原创区首页
- Page: /original/[contentId] 原创内容详情
- Page: /user/[userId] 用户主页
- Page: /settings 账号设置
- Page: /settings/tag-groups 标签组管理
- Page: /dashboard/contents 我的内容
- Page: /dashboard/pr-requests PR 申请管理
- Page: /dashboard/contributors 贡献者管理
- Page: /dashboard/tag-suggestions 标签建议审核
- Page: /judge/exam 赛博判官资质考核
- Page: /judge/queue 待审内容队列
- Page: /history 浏览历史
- Page: /appeals 我的申诉
- Page: /messages 消息中心
- Page: /agent Agent 工作台
- Page: /rehab 素质建设课程
- Page: /admin/ips IP 库管理
- Page: /admin/contents 内容终审
- Page: /admin/users 用户管理
- Page: /admin/appeal 申诉处理
- Page: /admin/config 系统配置
- Page: /admin/notifications 管理员系统通知广播
- Page: /admin/categories 分类与标签管理
- Page: /admin/agent-config Agent 管理
- Page: /studio 创作者工作室
- Page: /studio/publish/original 发布原创
- Page: /studio/publish/fanwork 发布二创
- Page: /studio/publish/ip 创建 IP
- Page: /studio/overview 数据概览
- Page: /studio/series 内容系列管理
- Page: /studio/favorites 收藏集管理
- Page: /studio/followers 粉丝分析
- Page: /studio/revenue 收益数据
- Page: /forgot-password 忘记密码（Task 117）
- Page: /reset-password 重置密码（Task 117）
- Page: /series/[id] 内容系列详情
- Page: /collections/[id] 收藏集详情（Task 122-124）
- Page: /user/[userId]/collections 用户收藏集列表（Task 122-123）

### Components（73）
- Component: Button 与 Badge 共享动作原语
- Component: Card 共享容器原语
- Component: Form Controls 表单原语
- Component: DropdownMenu 浮层菜单原语
- Component: Tabs 与 Separator 导航原语
- Component: Loading 与反馈原语
- Component: Header
- Component: FacetedSearchSidebar
- Component: ContentCard
- Component: MasonryGrid
- Component: TagBadge
- Component: IPCard
- Component: IPCategoryTabs
- Component: FilterPills 筛选药丸（全站筛选形态基准；2026-09-07 O1a 矮化裁决取代 SP-12 旧基准）
- Component: ContentStatusBadge 内容状态徽标（T44/FIX-14 新增）
- Component: ContentDetail
- Component: ContentDetailOverlay
- Component: MediaGallery 媒体集画廊
- Component: MediaViewer 全屏媒体查看器
- Component: SeriesNav 内容系列导航
- Component: SourceAttribution 灵感来源归因
- Component: RelatedFanworks 相关二创/衍生作品行
- Component: RelatedContents 相关内容块
- Component: MarkdownRenderer
- Component: SheetMusicViewer
- Component: PRCard
- Component: DiffViewer
- Component: ReactionBar
- Component: CommentSection
- Component: VersionHistory
- Component: FileUploader
- Component: ExamQuestion
- Component: ReviewCard
- Component: EmptyState
- Component: ConfirmModal
- Component: UploadAssistPanel
- Component: ComplianceCheckBadge
- Component: UsageGuidePanel
- Component: GlobalSearchInput
- Component: FollowButton 关注按钮（#415 O1b 恒宽规范，取代「已关注=outline」旧契约）
- Component: NotificationDropdown
- Component: MessageCategoryNav / NotificationDetailItem（SP-18 #509）
- Component: ConversationList
- Component: ChatWindow
- Component: CollabInviteCard 联合创作邀请卡片
- Component: CourseCard
- Component: CourseContent
- Component: ReputationDetail
- Component: DiscussionCard
- Component: ReplyList
- Component: VerdictDetail
- Component: LLMConfigTable
- Component: LLMConfigModal
- Component: ActiveConfigCard
- Component: UserProfileCard
- Component: FollowerListModal
- Component: CreatorSupportPanel
- Component: StudioSidebar
- Component: ContentTypeGrid
- Component: SourceContentPicker 来源内容选择器
- Component: CollabUserPicker 联合创作者选择器
- Component: CollectionInfoCard 收藏集信息摘要
- Component: ContentTypeFilter 内容类型筛选
- Component: CollectionCard 收藏集卡片（Task 122-123）
- Component: CollectionPicker 收藏集选择器
- Component: DownloadButton 下载按钮（Task 121）
- Component: LoadingSpinner 加载旋转器
- Component: SkeletonCard 骨架屏卡片
- Component: Toast 消息提示
- Component: Footer 页脚
- Component: StatsCard 统计卡片
- Component: NotificationBell 通知铃铛
- Component: SortSelect 排序选择器

---

## Global Design Tokens

> **来源**: 以下所有 token 值以 `design/design-system.md` 为准，是本文件的唯一设计权威。

- **颜色 token**：使用 `design/design-system.md` 定义的 CSS 自定义属性，以 `--xxx` 格式引用（`--` 前缀的 CSS 自定义属性），使用时通过 `var()` 读取值：`--background`、`--foreground`、`--primary`、`--border` 等基础色，以及 `--canvas-default`、`--canvas-subtle`、`--border-default`、`--fg-muted`、`--accent-emphasis`、`--accent-subtle` 等自定义 token。标签颜色使用预设的 6 色体系 (blue/green/purple/orange/rose/sky)。所有颜色支持 light/dark 双模式，暗色模式通过根级 `.dark` 类自动切换。
- **字体**：font-family: `--font-sans: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif`，包含中文字体回退。等宽字体 `--font-mono: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace`。正文与标题只使用 12 / 14 / 16 / 20 / 24px 五档；紧凑指标数字例外须在组件章节登记。
- **间距阶梯**：使用 4px 基线；卡片 12px、区块 16px、详情卡 20/24px、页面 gutter 16/24px、网格 gap 16px、区块间距 24/32px。
- **圆角**：rounded-sm (3px) 小元素（checkbox）/ rounded-md (8px) 按钮/输入框（操作控件，与卡片同档，SP-12 U-01 起自 4px 提升）/ rounded-lg (8px) 卡片/容器默认 / rounded-xl (12px) 大卡片 / rounded-full (9999px) 筛选选择与信息标签（药丸）。核心原则：矩形=操作控件、药丸=选择/信息（形状语义见 design-system.md）。
- **控件高度**：三档体系——紧凑 28px (`h-7`) / 常规 36px (`h-9`) / 表单与主 CTA 44-48px (`min-h-11`~`h-12`)；硬规则**同排控件同高**（SP-12 U-01 起生效，权威见 design-system.md「高度体系」）。
- **动效**：transition duration-150 ease-out（默认）；duration-300 ease-in-out（Modal/Sheet）；`active:scale` 按压缩放仅限页面级主 CTA，hover 加深一档。
- **层级**：静态卡片/面板使用 elevation 1，hover 使用 elevation 2，Dropdown/Drawer/Modal 使用 elevation 3；阴影必须配合 1px border，不得造成布局位移；`prefers-reduced-motion: reduce` 下禁用缩放、位移和脉冲。

## Global Interaction Patterns

- **Hover**: `cursor-pointer` + 颜色加深一档（border / bg）。
- **Loading**: 骨架屏（Skeleton 灰色块）+ 按钮内联 Spinner，禁止全屏遮罩。
- **Error**: Toast（右上角，自动消失 4s）+ 内联红字提示（表单字段下方）。
- **Empty**: EmptyState 组件（图标 + 标题 + 说明 + 可选 CTA），不留空白区域。
- **Disabled**: `opacity-50` + `cursor-not-allowed` + 禁用 hover/click。

## Component: Button 与 Badge 共享动作原语

**视觉契约**
- Button 使用 `rounded-lg` (8px，SP-12 U-01 起与卡片同档)、14px medium 字体和 1px 透明边框以稳定状态切换；default/outline/secondary/ghost/destructive/link 只消费既有语义 token，不引入任意色。
- Primary hover 使用 `--accent-hover`（dark 为 #4338CA，白字 7.90:1 ≥AA）；outline hover 使用 `--border-strong` + `--canvas-subtle`；destructive 使用 `--destructive`、`--border-destructive` 与既有白色前景 `--primary-foreground`，不得用未登记的红色常量。
- 高度三档（SP-12 U-01 起）：紧凑 28px (`size="sm"`) / 常规 36px (`size` 缺省) / 表单与主 CTA 44px (`size="lg"`，`min-h-11`；48px 仅限页面 hero 主 CTA)；**同排控件同高**为硬规则，Button 的 size 档必须与所在行的输入框/下拉同档。icon-only 在精细指针下按同档尺寸，在 coarse pointer 下保持 44px 目标。focus-visible 统一为 1px `--ring` 细描边、无 offset（#720 层 2 契约，键盘专属——见设计系统「焦点反馈分级」三层框架）；disabled 保持 `opacity-50`、禁止交互且不触发 hover/active 位移。
- Badge 始终 `rounded-full`、12px medium、20px 高，无 elevation；可交互 Badge 仅做 150ms 颜色/边框过渡，focus-visible 与 Button 相同。

**响应式与动效**
- 移动端不缩小文字；独立动作或 icon-only 动作保持 44px 触控目标，密集工具栏可沿用 U-02A 已批准的 coarse-pointer 媒体规则。
- active 反馈不得通过会导致布局抖动的 margin/border-width 实现；reduced-motion 下禁用位移与缩放。

## Component: ContentStatusBadge 内容状态徽标（T44/FIX-14 新增）

**覆盖文件**: `components/studio/ContentStatusBadge.tsx`（消费 Badge 原语，variant=outline + 语义 token className）

**视觉契约**
- 信息药丸：复用 Badge 原语形态（`rounded-full`、12px medium、20px 高、1px 边框），`text-[10px]` 与 studio 列表行的 zone/type 徽标同档。
- 状态映射（仅非 published 显示——已发布是常态不标注）：draft=`canvas-subtle`/`fg-muted`（中性）；pending=`primary/10` 底 + `primary` 字（进行中）；under_review=`accent-subtle` 底 + `accent-emphasis` 字（复核）；banned=`destructive/10` 底 + `destructive` 字 + `border-destructive/30`（终态警示）。全部消费既有语义 token，不引入任意色。
- 不用颜色单独表达状态：文案 i18n（zh 草稿/审核中/复核中/已封禁，en Draft/In review/Under re-review/Banned）与颜色一一对应同现。

**行为契约**
- 未知/未来状态返回 null（不渲染），状态词表收敛在组件内 `STATUS_STYLES`/`STATUS_KEYS`。
- banned 行在 studio 列表额外携带 ban_reason 文本与「去申诉」outline 按钮（`/appeals?target_type=content&target_id=` 预填跳转）；编辑按钮 disabled（终态禁改，T43/FIX-13 的前端呼应）。

## Component: UsageGuideDialog studio 使用指导编辑弹层（SP-16 #447 新增）

**覆盖文件**: `components/studio/UsageGuideDialog.tsx`（studio 列表行 BookOpen 图标按钮触发）

**视觉契约**
- 弹层形态沿用 FIX-14 编辑弹层同款：`fixed inset-0 z-50` + `bg-foreground/40` 遮罩、`max-w-lg` 卡片（`rounded-lg` + 1px `border-border` + `bg-card`）、高内容用 `max-h-[85vh]` 内滚动。
- locale 切换 = 同排两个 28px 高 pill 按钮（`h-7 px-3 text-xs`），选中 default、未选 outline——与 IP 库 pill 选择态同档。
- 三字段全部走 Form Controls 原语（Label 14px medium + Textarea `rounded-lg` 边框态）；「AI 草稿」按钮 = notes 标签行右对齐 outline sm 档 + Sparkles 14px 图标，生成中 disabled。
- AI 草稿提示 = 12px `text-muted-foreground` 行内文本，不用颜色/图标单独表达。

**行为契约**
- requirements/steps 按行拆分为字符串数组（trim + 去空行）；notes 为自由 Markdown；保存 `PUT /contents/:id/guide`（source= llm_assisted 当内容含 AI 草稿）。
- AI 草稿走站内 agent 端点 `GET /agent/usage-guide/:id?draft=true`（强制生成路径），草稿只填入空 notes 不覆盖作者手写内容。
- 留空字段在读者侧回退系统模板（安全提示永远来自模板，作者不可移除）；i18n `studio.guide.*` zh/en 全量。

## Component: Card 共享容器原语

**视觉契约**
- 默认卡片为 `bg-card` + 1px `border-border` + `rounded-lg` (8px) + elevation 1；内部 padding 使用 12px (sm) 或 16px (default)。
- 只有显式声明为可交互的卡片才在 hover/focus-within 时切换 `border-strong` 与 elevation 2；变化只使用 border-color/shadow/transform，不改变布局尺寸。
- 标题使用 14px medium，说明使用 14px muted；Footer 使用 `canvas-subtle` 与 1px 顶部分隔。
- 原创内容卡的无边框特例由对应业务组件声明，不能通过改变共享 Card 默认值实现。

## Component: Form Controls 表单原语

**覆盖文件**: `checkbox.tsx`、`field.tsx`、`input.tsx`、`label.tsx`、`select.tsx`、`switch.tsx`、`textarea.tsx`

**视觉契约**
- Input/Select/Textarea 使用 `rounded-lg` (8px，SP-12 U-01 起与卡片同档)、1px `border-input`、`bg-background`、14px 正文；移动端输入文字保持 16px 以避免浏览器自动缩放，`md` 起恢复 14px。
- 高度对齐控件三档：常规 36px；表单内取 44-48px 并与同排提交按钮同高（同排同高硬规则）。
- hover（非 disabled）提升到 `border-strong`；焦点反馈按设计系统「焦点反馈分级」（FT-1，2026-09-28）：Input/Textarea 聚焦仅边框加深到 `border-strong`（无 ring、无背景变化，键盘可及性由输入光标 + 边框变化承载），Select 触发器键盘 `focus-visible` 保留 1px 细描边；invalid 使用 `border-destructive` + destructive ring，不以 placeholder 或颜色单独表达错误。
- Label 为 14px medium；Field 间距使用 8px，hint/error 为 12px，error 保留 `role=alert`。
- Checkbox 使用 16px 方形、`rounded-sm` (3px)、checked=`primary`；Switch 为 44×24px 药丸轨道，checked=`primary`、unchecked=`muted`，thumb 使用 elevation 1。两者沿用同一 focus/disabled 契约。

**响应式与状态**
- 表单控件宽度默认跟随容器，禁止产生横向滚动；disabled 使用柔和背景、`opacity-50` 与禁止光标。
- placeholder 仅使用 muted foreground；不得把 placeholder 当作 label。

## Component: DropdownMenu 浮层菜单原语

**视觉契约**
- Popup/Submenu 使用 `bg-popover` + 1px `border-border` + `rounded-lg` (8px) + elevation 3，不再用 ring 模拟边框或使用未登记的 shadow 档位。
- Item 使用 `rounded-md`（--radius-md=8px，SP-12 U-01 起随操作控件档位）、14px、最小 32px 高；hover/focus 使用中性 `accent`，checked/selected 可使用 `accent-subtle` + `accent-emphasis`，destructive 只使用 destructive token。
- Label/shortcut 使用 12px muted；separator 为 1px `border`。菜单宽度不得超过可用视口，长内容省略或纵向滚动。

**动效与响应式**
- 开合使用 150ms opacity/scale；reduced-motion 下只保留即时显隐。触控设备菜单项最小 44px 高，桌面保持密集 32px。

## Component: Tabs 与 Separator 导航原语

**视觉契约**
- Default TabsList 使用 `canvas-subtle`、`rounded-lg` (8px) 和 4px 内边距；active trigger 使用 `bg-background`、1px border 与 elevation 1。
- Line Tabs 不使用卡片阴影，active 仅以 2px `primary` 下划线 + 字重/文字色共同表达；focus-visible 使用统一 2px ring。
- Trigger 为 14px medium、最小 32px 高；disabled 使用 `opacity-50`。移动端允许 TabsList 水平滚动但页面本身不得横向溢出。
- Separator 仅为 1px `border` 色，无圆角、阴影或交互状态。

## Component: Loading 与反馈原语

**覆盖文件**: `skeleton.tsx`、`empty-state.tsx`、`Toast.tsx`

**视觉契约**
- Skeleton 形状镜像最终内容，使用 `canvas-subtle`、对应最终表面的圆角与 1.6s 低对比 pulse；reduced-motion 下静止。SkeletonCard/Detail 使用 `rounded-lg`、1px border 与 elevation 1，不得出现全屏 loading overlay。
- EmptyState 为无边框、无阴影的垂直居中结构：56px `accent-subtle` 圆形图标底、16px 标题、14px muted 说明（`max-w-sm`）、可选 Button CTA；移动 `py-20`，桌面 `py-24`。
- Toast 固定右上（移动端左右各 16px），使用 `bg-card` + 1px status border + `rounded-lg` + elevation 3。success/error/warning/info 分别复用已批准的 green/rose/orange/blue 标签前景与柔和背景 token；正文仍为 foreground，颜色不是唯一状态线索，必须保留对应 Lucide 图标与 live-region 语义。
- Toast 入退场为 200ms opacity/translate；reduced-motion 下禁用位移。关闭动作沿用 U-02A 的可访问名称与 coarse-pointer 44px 目标。

## Component: Header

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 固定高度 `h-[var(--header-h)]` (52px)，sticky 顶部。
- 底边框 `border-b border-border-default`，1px 分隔。
- 背景 `bg-canvas-default`，全宽布局。
- **admin 复用本组件（SP-26 A-4，#780，推翻 SP-19 G1-1「admin 不经 headered」旧决策）**：`app/(protected)/admin/layout.tsx` 直接渲染全站 `<Header />`（不自建第三套顶栏）；移动端 <701px 双顶栏并存（本组件 Menu 汉堡 + admin 自有 sticky PanelLeft 顶条，后者 `top-[var(--header-h)]` 让位偏移）为已裁决接受形态。
- **品牌入口（page-shell 契约）**：桌面与移动 Logo 一律跳转 `/recommend`（推荐流是唯一品牌落点，二创区 `/` 不承担品牌入口语义）。Header 内层宽度与页面主容器共享同一 page-shell 宽度/gutter 契约（见「Page Shell 宽度契约」），不得出现独立 max-width 造成品牌与内容区横向漂移。

**Page Shell 宽度契约（#64 决策 2 权威，Header/侧边栏/页面主容器共同遵守）**
- 页面主容器最大宽度 1280px（`/ips` 为 1440px 的已批准例外，P-01 方案 B），Header 内层与其对齐，桌面 gutter 24px、移动 gutter 16px。
- 公开侧边栏（桌面 228px）与页面主体使用同一背景契约：页面表面 `bg-canvas-default`，不引入与主体冲突的独立底色。
- 实现必须移除造成可见漂移的独立 max-width 值（先例：2026-08-07 审计问题 1/2 的 `max-w-[1440px]` 与 `max-w-7xl` 混用）。

**Props 接口**
```ts
interface HeaderProps {
  className?: string;
  currentUser?: {
    id: number;
    username: string;
    avatarUrl?: string;
    role: string;
  } | null;
  unreadNotificationCount?: number;
  agentEnabled?: boolean;
}
```

**视觉结构**
- 外层容器: `<header className="sticky top-0 z-40 h-[var(--header-h)] bg-canvas-default border-b border-border-default">`
- 内部布局: 与页面主容器共享 page-shell 宽度契约；`mx-auto h-full flex items-center justify-between` + 桌面 gutter 24px / 移动 gutter 16px
- 左侧: Logo（跳转 `/recommend`）+ 主导航链接（推荐 / 二创 / 原创 / AI Agent），水平排列 `gap-6`
- 中间: 全站关键词搜索栏（GlobalSearchInput），最大宽度 480px；不得提供 Agent 模式切换
- 右侧: 发布按钮（primary 色）+ 通知铃铛（NotificationBell）+ 用户菜单（Avatar 下拉）
  - 未登录: 登录/注册按钮
  - 已登录: Avatar + 用户名下拉（设置/我的内容/退出）

**尺寸规范**
- Header 高度: `var(--header-h)` = 52px
- Logo: `h-8` (32px)
- 导航链接: `text-sm` (14px)
- 搜索框: `max-w-[480px]`
- 内边距: `px-4` (16px)

**状态变体**
- default: 正常展示 Logo + 导航 + 搜索 + 用户区。
- sticky: 滚动时固定顶部，z-40 确保在其他内容上方。
- 登录态: 右侧显示用户菜单。
- 未登录态: 右侧显示登录/注册按钮。
- Header 本体保持 shadow-none；其下拉菜单按浮层规则使用 elevation 3。

**响应式行为**
- 移动 (≤700px): 导航链接折叠为汉堡菜单，搜索框缩小或隐藏。
- 平板 (≤1100px): 导航链接文字缩小，搜索框自适应。
- PC (>1100px): 默认布局。

**暗色模式适配**
- 全局切换暗色类后 token 自动映射。

**关键交互**
- Logo 点击: 桌面与移动均路由跳转 `/recommend`（不跳 `/`），导航选中态同步。
- 导航链接点击: 路由跳转，选中项高亮。
- 二创导航入口身份分流（#853，2026-10-09）：登录用户 → `/`（二创分区页），游客 → `/fanworks`（公开二创区）；`/` 与 `/fanworks` 两路由共享该入口的选中态。游客一律不再指向 `/`——未登录 `/` 是访客落地页（见「Page: 访客落地页」）。
- AI Agent 跳转 `/agent` 双主体工作台（#854）：入口可见性 = 登录用户沿用 webAgent 门（enabled+邮箱验证），游客看 `guest_agent_enabled` 总闸——总闸关闭或游客不可用时入口消失；入口一律不展示轮数（余量只出现在工作台输入框下沿）。
- 搜索框聚焦: 展开建议下拉。
- 发布按钮: 跳转 `/studio/publish/original`（已登录）或 `/login`（未登录）。
- 用户菜单: 点击 Avatar 展开下拉，点击外部关闭。

## Component: FacetedSearchSidebar

**Key Constraints**
- 仅提供普通关键词、标签和分类分面筛选；不得在侧边栏嵌入 Agent 模式或自然语言问答入口。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。
- **三组筛选药丸收敛（#414 O1a）**：分类（单选）/ 标签（多选）/ 内容类型（多选）全部为共享 `Component: FilterPills`（wrap 换行形态）；primary 色系药丸废除；标签「已选即禁用」废除，多选语义 = 点击添加、再次点击移除（与已选摘要 chips 的移除语义一致）。

**Props 接口**
```ts
interface FacetedSearchSidebarProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: AgentFollowUpChips 推荐追问药丸（SP-15 B #435 新增）

**Key Constraints**
- **动作药丸（action pill），非选择控件**：与共享 `Component: FilterPills` 的筛选语义明确区分——无 `aria-pressed`、无选中态、无就地切换/URL 同步；点击 = 将追问文本填入 composer 输入框并聚焦，**不自动发送**（用户回车确认，防误触）。
- 仅 `grounded_content` 答案轮渲染（no_evidence/conversational/degraded/流式中一律不渲染）；v1 不落库，历史回放不渲染（done 事件 `follow_ups` 是唯一数据源）。
- 每条 ≤20 runes、2-3 条、跟随用户语言，由服务端生成与裁剪；组件只做展示与点击回调，不做内容加工。
- 无障碍标签走 next-intl（容器 `agent.workspace.followUpsLabel`；每颗药丸 aria-label = 追问文本 + `agent.workspace.followUpFill` 动作说明）。

**Props 接口**
```ts
interface AgentFollowUpChipsProps {
  followUps: string[];
  /** 填入 composer（不发送）；由工作台把焦点移至输入框 */
  onFill: (query: string) => void;
}
```

**视觉结构**
- 容器: 答案消息（及其引用列表）下方 `<div role="group" className="flex flex-wrap gap-2">`
- 药丸: 原生 `<button type="button">`，`rounded-full border border-border-default bg-canvas-default px-3.5 py-1.5 text-sm`

**尺寸规范**
- 紧凑高度档：`px-3.5 py-1.5`（约 28px，与 FilterPills 同档但语义为动作触发）
- 字号: `text-sm` (14px)；容器间距 `gap-2`

**状态变体**
- default: 透明底 + 1px `border-border-default` + `text-fg-default`
- hover / focus-visible: `bg-accent-subtle` + `text-accent-emphasis` + `border-accent-emphasis`（悬停预告主动作；token 与 FilterPills 选中态相同但语义不同——本组件无持久选中态）
- focus-visible 追加标准 `focus-visible:ring-1 focus-visible:ring-ring`（#720 层 2：1px 细描边）；150ms `transition-colors`

**响应式行为**
- flex wrap 换行，小屏自然堆叠，无横向滚动。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 canvas/accent token 变量。

**关键交互**
- 点击 = `onFill(追问文本)`，由工作台 `setInput` 并把焦点移到 composer；Enter 发送仍由用户执行。
- 原生 button 语义：Tab 可达，Enter/Space 触发；无 loading/disabled 态（错过 done 的 follow_ups 静默不存在，渐进增强）。

## Page: /agent-access 外部 Agent 接入落地页（SP-16 #448 新增）

**Key Constraints**
- 公开页（(public) 组，Header/Footer 由 public layout 提供）；无侧边栏、无认证态内容。
- 遵循全局 Indigo 三档层级：卡片 `bg-card` + 1px `border-border` + `rounded-lg`（8px）+ shadow-none。
- 路径说明：票面原文「/agent 落地页」因 /agent 已被站内 Agent 工作台占用（同路径两 route group 会构建冲突），落位 /agent-access——票内已留痕待用户裁决。

**视觉层级**
- 顶部 hero：BookOpen 32px primary 图标 + 2xl 标题 + sm muted 副标题。
- 演示阶段声明卡（SP-26 A-6，#780，hero 之后）：Info 图标 + 标题 + 三点声明（①站点当前处于演示阶段 ②站内数据为测试用途的 AI 生成数据 ③部分功能仍在更新迭代中），走 i18n `agentAccess.demoNotice.*` zh/en。
- 三通道卡（`md:grid-cols-3`）：每卡 = 图标 + 右上角状态药丸（可用=primary/10 底+primary 字；P3 上线=muted 底+muted 字）、14px semibold 标题、12px muted 要点列表（1px 圆点引导）。
- 验证问题卡：等宽字体代码块（`bg-canvas-subtle` + `rounded-lg` + 12px）展示两行 curl 与期望输出注释（示例域名用真实演示域 `app.leeppp.online`，2026-10-04 用户裁决首次入库，限本产品页）。
- 频率/版本/边界三卡：`md:grid-cols-2` 两卡 + 全宽一卡；16px 图标 + 14px semibold 标题 + 12px muted 正文。

**状态变体**
- 三通道均为 live 态（primary 药丸）——#449（P3）落地后 MCP/Skill 卡已回填地址与安装命令并翻态。

**交互细节**
- 卡片纯展示无交互锚点（安装动作由用户复制 curl 完成）；外部链接仅 openapi.json 地址文本。
- i18n：`agentAccess.*` zh/en 全量；关键词（如验证问题关键词「乐谱/sheet music」）走 i18n 而非硬编码。

**响应式规则**
- 移动（≤700px）：三通道卡纵向堆叠；代码块横向滚动。
- 桌面：max-w-4xl 居中容器。

## Component: AgentTokensCard 令牌管理卡片（SP-16 #450 新增）

**覆盖文件**: `components/settings/AgentTokensCard.tsx`（挂载于 `/settings` 分组卡区）

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，表面保持 shadow-none、1px border，颜色引用预定义 token。
- **令牌明文只在创建成功弹层展示一次**（复制按钮 + 关闭即永不可再见）；列表只显示 token_prefix、名称、scopes、最近使用时间，任何状态不得出现完整明文。
- 吊销为破坏性操作，必须 `ConfirmModal` 二次确认；确认文案携带被吊销令牌的名称与前缀。

**视觉契约**
- 分组卡与设置页其他组一致：`rounded-md border border-border bg-card p-4 space-y-3`，标题 14px semibold + 说明 12px muted。
- 令牌行使用紧凑列表：名称 14px medium、`oc_pat_xxxxx` 前缀等宽字体 12px、scopes 用 TagBadge 药丸（download/upload 各一枚）、最近使用 12px muted（空值显示 never 文案）；行右侧吊销按钮 `size=sm variant=outline`（destructive 文案色）。
- 创建入口为卡片头部 `size=sm` 主按钮；创建表单为卡片内联展开区（`bg-canvas-subtle` 1px border 容器）：名称 Input（36px 档，maxLength 64）+ download/upload 两枚 Checkbox（显式 label，默认勾选 download）。
- 明文展示弹层：等宽字体全宽文本块 + `bg-canvas-subtle` 底 + 复制按钮；下方 12px destructive 警示文案（「关闭后无法再次查看」）。

**状态变体**
- loading: 行区 Skeleton，高度镜像单行令牌。
- empty: 组内 EmptyState（无 CTA），提示前往 `/agent` 了解接入方式。
- creating/saving: 按钮内嵌 Spinner + disabled。
- error: 行内红字（i18n `settings.agentTokens.error.*`）+ Toast。
- limit-reached（409 AGENT_TOKEN_LIMIT_REACHED）: 创建表单内行内错误，提示先吊销。

**交互与 i18n**
- 全部文案走 `settings.agentTokens.*`（zh/en 双语齐全，禁硬编码）。
- 键盘：创建/复制/吊销按钮原生可达；Checkbox 显式 label。
- 数据：`GET/POST /api/v1/users/me/agent-tokens`、`DELETE /api/v1/users/me/agent-tokens/:id`；创建成功后刷新列表并弹明文层。

**Playwright 截图检查点**
- `screenshots/sp16-settings-agent-tokens-zh.png`：设置页令牌管理卡（含至少一枚令牌行，zh）。
- `screenshots/sp16-settings-agent-tokens-create-en.png`：创建弹层 + 明文一次展示（en，截图前须对明文做遮挡或使用已吊销令牌）。

## Page: 访客落地页（T1 #853 新增；视觉基准 = R5 原型 + 本节）

**Key Constraints**
- **根页双态契约（#853）**：`/` 的表面由 AuthProvider 恢复完成后的真实身份决定——未登录 = 访客落地页（本节）；已登录 = 二创分区页（「Page: / 首页」现状零变化）；恢复中 = 中性壳（不闪落地页也不闪二创页、无任何可交互入口）；伪/过期 refresh cookie 归匿名落地页。SSR 只读 refresh cookie 存在性作初始提示，不把「有 cookie」当登录成功、不在 SSR 消耗轮换。
- **深链永不重定向**（Q1）：一切内容深链（/original、/ips、/ip/*、/content/*、/search 等）无论登录态直达内容；不做「已看过」cookie——每次未登录访问 `/` 都见落地页。
- 本页是全站唯一 Persuade 面：动效按 design-system「落地页（Persuade 面）动效豁免」执行，其两条硬约束（reduced-motion 全降级为即时完整可见、禁止滚动劫持）为验收红线。
- 独立路由组壳 `app/(landing)/`：落地页只出现自身一套顶栏，**不带产品 Header/Footer**；其余公开路由保留 `(public)` 原壳（根 layout 继续提供 next-intl / next-themes / AuthProvider）。
- 文案 i18n：落地页全部文案走 `landing.*`（zh/en 全量双语）；语言/主题控件复用 `nav.*` 键（langZh/langEn/themeLight/themeDark/themeSystem/themeSwitch/language），与产品 Header 同源；演示窗与机制卡内 CSS 新渲染文本走 `landing.demo.*` 双译（视同产品截图的静态像素不作翻译）。
- 整屏 scroll-snap 经 `html.landing-active` 动态类承载：仅落地页挂载期间生效、卸载移除，社区页面零残留。

**页面结构（五章定稿，Q10 + R3/R4/R5 修订）**
1. **hero 项目宣言**：背景图 + 遮罩；kicker + 主标题（含强调段）+ 副标题；两个按钮 = 「进入社区」→ `/recommend`（primary）与「体验 AI 助手」→ `/agent`（ghost）。文案基调 = 全民创意分享平台、只讲「你能做什么」（Q17）；落地页全程称「AI 助手」（Q18，URL 与产品内「Agent 工作台」命名不变）。
2. **三大页面**：见「三大页面舞台」。
3. **特色机制**：2×2 四机制卡（Q20）= 二创投稿（PR 协作）/ 赛博判官 / 收藏集与系列 / 全品类创作；每卡 = 机制 tag + 机制名 + ≤15 字一句话 + 底部循环 CSS 动画演示使用场景（如投稿卡演示「提交改动→作者审阅→合入」）；引用验真并入 AI 助手 pane 演示不单列（Q20）。
4. **精选陈列**：见「精选陈列」。
5. **尾章 CTA**：「进入社区」→ `/recommend` +「体验 AI 助手」→ `/agent` +「注册」→ `/register`，尾注一行；「不用注册就能逛全部内容」信号由本章承载（R4）。

桌面各章 100vh（100dvh）snap 对齐；章节内容 IntersectionObserver 入场揭示（`.reveal` → `.in`）；背景图资产置于可跟踪的 `frontend/public/landing/`，素材不得携带账号角色映射、地址栏、真实个人信息或密钥。

**三大页面舞台（Q23′-A 三态交互 + R5-② 动态命中区）**
- 三枚浏览器窗框演示 pane：原创区 → `/original`、二创区 → `/fanworks`、AI 助手 → `/agent`；默认态 = 三窗等分、演示定格在代表性帧（负 animation-delay）。
- **动态命中区（R5-②）**：桌面 hover 触发区 = 该页配图 + 配文当前实际视觉边界的包围盒（getBoundingClientRect 含 transform → 缩放后命中区自动跟随：默认=中、激活=大、让位=小），外扩 8px；空白处不触发也**不复位**（激活粘性防边界抖动）、进入他页视觉才切换、走出舞台复位；mousemove 命中测试按帧合并（rAF）。
- **点击语义按输入设备分流（Q23′-A）**：桌面（hover+fine pointer）整卡点击 = 进入对应路由；触屏（hover:none）轻点 = 放大演示、再点收起（600ms 预激活防抖，防合成 focus/mouseenter 吞掉首 tap），激活态出现「进入 →」按钮；blur 复位仅桌面生效。
- **键盘恒导航（§12.2 红线）**：键盘 focus = 预览；Enter/空格 = 无条件导航到对应路由，不得随 pointer 媒体查询变成预览切换（R5 原型缺陷已在实现修正）；pane 带 `role="link"` + `tabIndex=0` + `aria-label`。
- 导航统一走单出口函数（router.push）；pane 配文常驻完整显示、允许换行（Q23 删除路由 chip）；配文尾部「→」链接是触屏/键盘主通道（阻止冒泡直接导航）。
- 演示载体 = 纯 CSS 演示（Q19 允许的实现选型；否决 live iframe）；pane 内等比缩放随容器尺寸自适应（ResizeObserver）。

**精选陈列（Q7 三层降级链 + §12.2，零新后端）**
- 作品子区 = 二创 + 原创混排（带分区徽标）：主序沿用公开 `GET /contents?zone=…&sort=hot` 服务端返回顺序（前端不发明热度权重、不重排），缺封面项过滤、按 id 去重（先到先得 = 主序优先）、一侧不足由另一侧与 `sort=newest` 回补，固定 10 槽。
- IP 子区 = `GET /ips?sort=most_contents` 主序 → `newest` 回补，封面横排，固定 10 槽；IP 无真实热度序（现行 `hot` 实际回落 newest），主序只用 most_contents。
- **降级链**：回补后仍 <4 项 → 该子区整段隐藏（宁可少一段不留空壳）；取数失败/空数据按空候选处理同样整段隐藏，不白屏。
- 选槽为纯函数（`lib/landing-showcase.ts`），固定输入输出确定；作品卡 → `/content/[id]`、IP 卡 → `/ip/[id]`；子区尾部保留「浏览全部 IP 库」→ `/ips`。

**顶栏与圆点导航**
- 顶栏 = logo（`nav.siteName`，→ `/recommend`）+ 3 章节锚点（#surfaces/#mechanics/#showcase）+ 语言下拉 + 主题下拉 + 「登录」→ `/login` + 主 CTA「进入社区」→ `/recommend`。
- **语言/主题控件复用产品 Header 同款 DropdownMenu 组件形态与 `nav.*` 文案键**（R5-③，不自创交互）：Globe 图标钮（aria-haspopup）展开「中文 / English」、当前项高亮、点选才切换（写 locale 后整页生效，与产品同语义）；主题三态下拉（亮/暗/跟随系统，默认跟随系统，next-themes 记忆）；两菜单互斥、点外部关闭、不新建持久化键。
- **右缘磨砂胶囊圆点导航（Q22-A）**：5 点（每章一点）、半透明底 + backdrop blur + 细边，hover 出章节名标签；IntersectionObserver 跟踪当前章（视口中线判定，`aria-current` 同步）；窄屏 ≤820px 隐藏，内容自然滚动可达（Q4 允许无替代）。

**状态变体**
- 落地页本体无数据 loading 态；精选陈列取数中/失败时对应子区整段不渲染（不出骨架、不出空壳）。
- `features.guest_agent_enabled` 总闸（T2 立闸；#855 搭车接线落地页入口）：hero 与尾章「体验 AI 助手」按钮按 `agentEntryVisible` 渲染——总闸关闭或配置未知时**两处入口隐藏**（§五「入口消失」分支）；三大页面章 AI 演示窗不受开关影响，其目的地 `/agent` 关闸时即登录引导页（「转登录引导」分支）。落地页与顶栏一律不展示轮数（Q21，余量只出现在工作台输入框下沿）——游客能力口径见 `docs/adr/0006-guest-agent-limited-anonymous-surface.md` 与「Page: /agent」。

**响应式规则**
- 桌面：章节 100dvh + scroll-snap mandatory（`scroll-snap-stop: always`）。
- ≤820px：snap 降为 proximity、章节改 auto 高度（min-height 100dvh、overflow 可见）、舞台纵向堆叠、圆点与锚点隐藏。
- ≤1024px：陈列作品 4 列、IP 5 列；max-height ≤800px 收紧章节顶距与卡片内距。
- 1024×620 低视口与 200% 缩放：章节内容完整于视口内可读（含 2×2 机制卡第二行，R5 reset 保证）、窄屏/低视口自然增长可读完，不得锁死滚动。

**暗色模式适配**
- 接产品既有 next-themes 三态；落地页自持整套局部暗色 token（`html.dark .landing` 覆盖同名局部变量），章节遮罩/顶栏/演示窗/机制卡/圆点胶囊/语义色全随主题；双主题关键文本对比度 ≥4.5 入验收（Q24-a）。
- 落地页 token 为页面局部作用域变量（落于 `app/(landing)/landing.css`），**不登记进产品全局 token 表**、不影响社区页面 token 契约。

**样式作用域红线（R5-① + §12.2，实现级红线）**
- 落地页样式层第一组规则 = `box-sizing: border-box` + h1/h2/h3/p `margin: 0`，**作用域严格限制在 `.landing` 根之下**，不得改变社区默认盒模型/margin/token。
- 全部规则收在 `.landing`（或 `html.landing-active` / `html.dark .landing`）作用域之下；scroll-snap 仅挂载期生效。

**孪生路由：/fanworks 公开二创入口（#853，spec §12.2）**
- 公开路由、**双身份可达**：直接复用原 `/` 的二创渲染与数据逻辑（同一 `FanworksHomeView` + 同一取数），不复制业务实现；页面壳保留 `(public)` 原壳（产品 Header/Footer）。
- 落地页三大页面二创卡、简介链接、触屏「进入」按钮统一指向 `/fanworks`（消除游客点回落地页的自循环）；登录用户 `/` 内容与本页一致。
- Header 二创导航入口身份分流：登录用户 → `/`、游客 → `/fanworks`，两路由共享选中态（见「Component: Header」关键交互）。

## Page: / 首页

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 二创区主页；品牌入口语义归 `Header`（跳 `/recommend`），本页不被视为品牌落点。
- **双态根页契约（#853，2026-10-09 起）**：本节描述 = `/` 的**已登录表面**；未登录访问 `/` 渲染访客落地页（见「Page: 访客落地页」）、恢复中渲染中性壳、深链永不重定向。二创渲染与数据逻辑与公开 `/fanworks` 共用（同一 `FanworksHomeView` 与取数，不复制实现）；Header 二创导航入口对游客指向 `/fanworks`（见「Component: Header」）。
- **筛选选中态（#64 决策 4 / 审计问题 12 权威）**：分类 Tab/筛选选中态与 IP 库、原创区一致——彩色药丸 `rounded-full border border-accent-emphasis bg-accent-subtle text-accent-emphasis font-semibold` + `aria-pressed="true"`（不能只靠颜色表达）；未选中 `text-fg-muted hover:bg-canvas-subtle`。二创区固定 `sort=hot`，无同类 recommended 降级问题。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：带 1px 边框的卡片容器

**核心组件清单**
- `Header`
- `ContentCard`
- `MasonryGrid`
- `ContentDetailOverlay`（共享详情浮层，source=`zone-page`）
- `Footer`

**布局规范**
- 页面最大宽度：1280px / 满宽
- 主内容区与侧边栏比例：无侧边栏（全宽）或 3:1/4:1
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 默认数据展示或列表。
- loading: 全屏加载骨架屏（Skeleton），不使用全屏遮罩 loading。
- empty: 使用 EmptyState 组件（图标 + 标题 + 说明 + CTA）。
- error: Toast 右上角报错或内联提示。
- 特殊状态：信誉分不足或权限不足；本表面仅服务已登录身份——未登录访问 `/` 由访客落地页承接（见「Page: 访客落地页」），不做未登录拦截。

**响应式规则**
- 移动 (≤700px): 单列瀑布流 2 列，隐藏侧边栏，折叠菜单。
- 平板 (≤1100px): 瀑布流 3 列，卡片尺寸自适应。
- PC (>1100px): 默认布局 4 列瀑布流，左右分布边距对齐。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 卡片点击：打开共享 `ContentDetailOverlay`（source=`zone-page`），不跳转详情页。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /recommend 推荐流

**Key Constraints**
- 独立顶级发现面（区别于二创 `/`、原创 `/original` 与 Agent 工作台 `/agent`）；单一"为你推荐"内容流，跨原创与二创展示，不提供分区标签、分类 Tab 或排序筛选。
- 推荐流是算法驱动的发现界面：排序综合兴趣相关性、热度质量与新内容探索价值；所有推荐参数从 `config.yaml > recommendation` 读取（见 `docs/specs/recommendation-page.md`），前端不硬编码权重。
- 全站内容卡片统一入口：卡片点击打开共享 `ContentDetailOverlay`（source=`recommendation`），不跳转详情页；直接访问内容 URL 才使用完整详情页。
- 卡片主点击区与作者身份入口分离：点击卡片打开详情浮层；悬停 200ms / 聚焦立即显示用户资料浮层，点击进入用户主页。
- 数据源：复用 `GET /api/v1/contents`（ListContents）推荐排序（`sort=recommended`，跨区参数由后端扩展，见三缺口 Ticket 03）；未登录匿名可浏览（纯热门推荐）。

**视觉层级**
- Header 下方无 Tab 栏；页面背景 `bg-canvas-subtle`，主容器居中最大宽度 1280px。
- 内容区：最短列瀑布流（`MasonryGrid`），卡片直接排列，无外层 border 容器。
- 卡片双式（P-01 §3.7 决策，按内容 zone 切换）：二创卡 = 1px border + `radius-lg` + `--elevation-1`，hover → `--border-strong` + `--elevation-2` + 封面 scale(1.03)，信息层 标题 14 → 基于 IP 12 → 标签(≤2) → 作者+互动 12，类型角标为黑 55% 半透明 chip；原创卡 = 无边框，封面自适应比例 + `radius-lg`，hover → 封面 scale(1.05) + 浅遮罩 + `--elevation-2`，信息仅 标题 14 / @作者 12 / 点赞 12。

**核心组件清单**
- `Header`
- `ContentCard`（原创卡/二创卡两式）
- `MasonryGrid`（最短列瀑布流）
- `ContentDetailOverlay`（共享详情浮层，source=`recommendation`）
- `SkeletonCard` / `EmptyState` / `Footer`

**状态变体**
- default：推荐流瀑布流卡片。
- loading：骨架屏（封面比 + 标题行 + meta 行，镜像真实布局），首次加载 12 个占位；`prefers-reduced-motion` 下静止；禁止全屏遮罩。
- empty：56px 圆形柔底图标 + 16px 标题 + 14px 说明（max-w-sm）+ CTA"浏览原创区"；垂直 py-20/24 居中。
- error：同空状态结构，图标 AlertCircle，保留当前浏览位置，"重新加载" outline 按钮；不使用 Toast 承担页面级错误。
- 已到底：显示"已经到底了"提示，不再触发请求。

**无限滚动行为**
- 初始加载：SSR 首屏 24 条。
- 客户端滚动：IntersectionObserver 监听底部 sentinel；`page=2,3...` 追加到现有列表（SWR useSWRInfinite）。
- 从浮层返回时恢复列表滚动位置与已加载数据。

**响应式规则**
- 移动 (≤700px)：2 列瀑布流，页面 gutter 16px，卡片间距 `gap-4`。
- 平板 (≤1100px)：3 列瀑布流。
- PC (>1100px)：4 列瀑布流，左对齐，页面 gutter 24px。

**暗色模式适配**
- 背景 `canvas-default` / 边框 `border-default` / 文字 `foreground` 随 `.dark` 自动映射；图片 `opacity-90`，占位 SVG 反色。

**交互细节**
- 卡片 hover：transform/shadow 反馈，不产生布局位移；`prefers-reduced-motion` 禁用缩放与脉冲。
- 卡片点击：打开共享 `ContentDetailOverlay`；关闭后恢复推荐流滚动位置与触发卡片焦点。
- 作者身份入口：悬停 200ms / 聚焦立即显示用户资料浮层，点击进入 `/user/[userId]`。
- 数据加载策略：SSR 首屏 + 客户端 SWR 无限滚动。

**i18n key namespace**
- `recommend.*`（标题、空态、错误、加载更多、已到底）。

**Playwright 截图检查点**
- `screenshots/recommend-desktop.png`
- `screenshots/recommend-mobile.png`
- `screenshots/recommend-loading.png`
- `screenshots/recommend-empty.png`
- `screenshots/recommend-error.png`

## Page: /search 搜索页

**Key Constraints**
- 必须使用 `GlobalSearchInput` 提供关键词搜索、建议、历史和热搜；自然语言问答通过顶部导航进入 `/agent`。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：搜索栏 + 分面侧边栏 + 搜索结果瀑布流

**核心组件清单**
- `Header`
- `GlobalSearchInput`
- `FacetedSearchSidebar`
- `ContentCard`
- `MasonryGrid`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧分面侧边栏 + 右侧搜索结果
- 区域间距（block）：24px (`space-y-6`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 搜索结果卡片网格（默认排序）+ 分面筛选。
- loading: 搜索结果区骨架屏（Skeleton 灰色块网格）。
- empty: "未找到匹配结果" EmptyState + 搜索建议。
- error: 搜索失败 Toast + 重试按钮。
- 特殊状态：未登录与 feature flag 关闭均不改变关键词搜索能力；搜索页不显示不可用的 Agent 模式。

**响应式规则**
- 移动 (≤700px): 分面侧边栏折叠为 Sheet 抽屉（85vw 左侧滑入），搜索结果瀑布流 2 列。
- 平板 (≤1100px): 左侧侧边栏 228px + 右侧瀑布流 3 列。
- PC (>1100px): 左侧侧边栏 260px + 右侧瀑布流 4 列。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /ips IP 库

**批准来源**: P-01 方案 B（Indigo 精修），`docs/working/2026-07-25-ui-prototype-review.md`（本地证据，未入库）§3 / §6.3 / §7。

**页面与工具栏**
- 主容器最大宽度 1440px；移动 gutter 16px，桌面 gutter 24px。标题使用 24px semibold，说明 14px，结果总数使用 12px Indigo 柔和药丸。
- 搜索与排序保持现有 URL/API 语义；搜索框与排序选择器有显式可访问名称、44px 触控高度和 2px focus ring。
- 分类为单行横向滚动药丸；选中项同时使用 `aria-pressed=true`、Indigo 柔和背景、accent 边框和较高字重，不能只用颜色表达。

**网格与卡片**
- 320/375px 固定两列、gap 12px；701-1100px 使用 `repeat(auto-fit, minmax(168px, 1fr))`、gap 16px；1280/1440px 使用 `repeat(auto-fill, minmax(192px, 1fr))`、gap 16px。
- 卡片必须 `w-full min-w-0` 填满轨道；禁止固定 156px 卡宽与 `1fr` 轨道并存。实际相邻卡间距不得超过 24px，最后一行沿用既有轨道。
- 封面固定 16:10；标题 14px medium，类别/内容数/趋势使用 12px；卡片高度稳定，长标题与 meta 省略。暗色下信息区使用 `canvas-subtle`。
- 默认 1px border + radius-lg + elevation 1；hover 使用 `border-strong` + elevation 2，封面仅克制缩放；focus-visible 2px ring；reduced-motion 下取消缩放。

**状态与交互**
- loading 使用 12 张与最终网格同轨道、同 16:10 封面比例的骨架；empty/error 使用 EmptyState 结构并分别提供清空筛选/重试；当前查询与筛选保持。
- 加载更多必须追加而非替换既有卡片；请求中禁用重复触发；已到底显示总数。卡片整块可键盘聚焦，Enter 进入 `/ip/[ipId]`。
- 浏览器验证覆盖 320/375/768/1280/1440px、light/dark、hover/focus、loading/empty/error 和无横向溢出。

## Page: /login 登录页

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：登录表单卡片（带 1px border），居中展示

**核心组件清单**
- `Header`
- `EmptyState`（表单验证错误时行内提示）
- `LoadingSpinner`（提交登录请求时按钮内嵌）

**布局规范**
- 页面最大宽度：1280px
- 登录卡片：最大宽度 400px，垂直水平居中
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 邮箱 + 密码输入框 + 登录按钮 + 注册链接。
- loading: 登录按钮内嵌 Spinner，输入框 disabled。
- empty: 不适用（表单始终显示）。
- error: 行内红字错误提示（邮箱格式、密码长度、账号不存在等）。
- 特殊状态：已登录用户自动跳转首页。

**响应式规则**
- 移动 (≤700px): 登录卡片全宽（margin 16px），padding 20px。
- 平板 (≤1100px): 登录卡片最大宽度 400px，居中。
- PC (>1100px): 登录卡片最大宽度 400px，居中，两侧留白。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Component: LoginModal 登录浮窗（SP-17/T2）

未登录门统一入口：全站匿名触发点（关注/私信/点赞/收藏/评论/讨论发帖等）不再跳转 /login，改弹此浮窗；登录成功关浮窗并自动续做原动作（pendingAction）。api 层 401 刷新失败同样经事件桥打开本浮窗（无 provider 时兜底带 redirect 跳 /login）。

**Key Constraints**
- 背板+焦点陷阱与 confirm-modal 同模式：`fixed inset-0 z-50` 居中、`bg-black/50 backdrop-blur-sm` 遮罩、卡片 `max-w-sm` 1px border 圆角（Indigo 扁平、shadow-md 同 confirm-modal）。
- 表单唯一实现 = `LoginForm`（与 /login 页共享）；浮窗形态**仅登录**（无记住登录状态、无忘记密码），底部「去注册」链接跳 /register。

**状态变体**
- default: 标题（auth.welcomeBack）+ 副标题（auth.loginRequiredDescription）+ 邮箱 + 密码 + 显示密码 + 登录按钮 + 去注册链接 + 右上关闭钮。
- CAPTCHA_REQUIRED: 邮箱连续失败超阈值后动态插入 CaptchaWidget（container/button id 实例唯一）；CAPTCHA_FAILED 重置验证码提示重试。
- USER_BANNED: 错误行内提示 + 意见反馈申诉入口（与 /login 页同文案）。
- loading: 登录按钮内嵌 Spinner，输入 disabled。

**层级与挂载**
- 普通页面：portal 到 body（z-50）。
- 内容详情浮窗（原生 dialog top layer）内触发：由 AuthGateProvider 提供容器元素，浮窗渲染进该 dialog 内部（top layer 子树随绘，避免被压层）；详情浮窗 Esc 在登录浮窗打开时让位。

**a11y**
- role="dialog" aria-modal，Esc 关闭，Tab 焦点循环；关闭后焦点归还触发元素（requireAuth 触发瞬间捕获）；事件桥触发（无 UI 触发元）不归还。

**i18n**
- 全部文案走 next-intl（zh/en 同步）；新增键 `auth.loginRequiredDescription`、`auth.loginToInteract`。

## Component: UserHoverCard 用户悬浮卡（SP-17/T3/T4）

P-01 原型 UserIdentity 的生产版（`frontend/components/social/UserHoverCard.tsx`）；头像/昵称身份入口的统一资料浮层。**已接入面（T4 收口）**：完整详情页创作者区（ContentDetail 布局A 行）、浮窗移动单列侧栏创作者卡（OverlayLayer，桌面统一右栏不挂侧栏）与独立详情页侧栏（Host，2026-09-13 起接真 FollowButton + is_following 初始态）、统一右栏作者行（ContentDetail 创作者区自带，旧 authorAction 透传已移除防双按钮）、评论区评论与两级回复作者（昵称触发，紧凑行 showAvatar=false；头像维持 CommentAvatar 展示位防双重头像）。评论区折叠态不显示作者，无触发器。**讨论区三处（#494）**：枢纽讨论列表行作者（IPDiscussionsTab，20px 头像 + 昵称，dynamic 定位；行本体 div role=button 开帖浮层，作者链接 stopPropagation 防误开）、讨论帖详情浮层楼主（DiscussionDetailOverlay 头部，24px 头像）、回帖作者（ReplyList 顶层与嵌套，20px 头像；无 avatar_url 首字母兜底）。

**Key Constraints**
- 卡片 300px 宽、1px border 圆角 bg-card + shadow-md（弹层同 confirm-modal 视觉档）；头像 56px；统计三项 `内容 N · 获赞 N · 粉丝 N`（text-xs，数字 font-semibold）。统计行与操作行（发私信/关注、本人视角「查看主页」）在卡内**水平居中**（justify-center，SP-18 #507）；头部行（头像+昵称+bio）保持既有左对齐布局。
- 数据：`GET /users/:id`（响应形状 = user 内嵌 followers_count/is_following/stats{contents_count,likes_received}），SWR key=`/api/v1/users/:id`，revalidateOnFocus:false + dedupingInterval 60s，仅浮卡打开时取数。

**触发与定位**
- 桌面（`hover:hover and pointer:fine`）悬停 200ms 开、移开 200ms 延迟关（防抖，鼠标移入卡片保持打开）；键盘聚焦立即显示；触屏不弹卡，点击直达 `/user/:id`。
- 定位：detail-creator = 触发元下方居中；dynamic = 触发元左对齐；均钳制视口/最近浮层滚动可视区（`[data-slot="overlay-scroller"], [data-slot="layer-scroller"]`），下方不足上翻——上翻按**实测卡高**锚定卡底边贴触发元上缘（间距 = 8px viewport margin；首开估算高度占位、挂载后绘制前二次校正、profile 落卡改变卡高时重校，SP-18 #506）；scroll/resize 捕获阶段跟随重定位，触发元离屏即关。
- Esc 关闭并归还焦点触发元（preventDefault 防连带关外层 dialog）。

**内容与动作**
- 头像（img/首字母兜底）+ 昵称（链接 /user/:id）+ bio（空省略）+ 三项统计。
- 非本人：`FollowButton`（initialFollowing 来自浮卡数据）+ `MessageComposeButton`（复用既有私信弹窗，未登录走登录浮窗 T2）。
- 本人：不显示关注/私信，显示「查看主页」链接（user.viewProfile）。
- ContentSidebar 创作者卡（SP-17/T4）：居中头像布局改为此触发器行（与完整详情页创作者区一致，「仅头像、昵称、关注」）；authorStats 死 prop 按 #493 取简裁决移除（统计由本卡承载），bio 保留；Host 侧栏由静态兜底按钮升级为真 FollowButton（initialFollowing=详情 author.is_following）。

**i18n**
- `user.viewProfile` / `user.hoverCardLabel` / `user.statContents` / `user.statLikes` / `user.statFollowers`（zh/en 同步）。

## Page: /register 注册页

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：注册表单卡片（带 1px border），居中展示

**核心组件清单**
- `Header`
- `EmptyState`（表单验证错误时行内提示）
- `LoadingSpinner`（提交注册请求时按钮内嵌）

**布局规范**
- 页面最大宽度：1280px
- 注册卡片：最大宽度 400px，垂直水平居中
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 用户名 + 邮箱 + 密码 + 确认密码输入框 + 注册按钮 + 登录链接。
- loading: 注册按钮内嵌 Spinner，输入框 disabled。
- error: 行内红字错误提示（各字段前端校验 + 服务端返回）。
- 特殊状态：已登录用户自动跳转首页。

**响应式规则**
- 移动 (≤700px): 注册卡片全宽（margin 16px），padding 20px。
- 平板 (≤1100px): 注册卡片最大宽度 400px，居中。
- PC (>1100px): 注册卡片最大宽度 400px，居中，两侧留白。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /ip/[ipId] IP 详情页（贴吧式社区枢纽，#290 重构）

**Key Constraints**
- 单页 query 驱动：`/ip/[ipId]?tab=share|discussions|proposals&type=&sort=&status=&q=&d=`；tab/筛选就地切换（`router.replace`，不滚动不跳页），搜索 `?q=` 走 history push 可后退；刷新/分享链接/后退均还原状态；词表外的参数值回落默认。
- 三模块页内切换：内容分享（媒体类型 FilterPills + 四排序 newest/hot/most_views/best_rated + OverlayMasonryGrid 作品卡）/ 讨论区（四排序 latest_reply/newest_post/most_replies/hot + 置顶标识 + 「发起讨论」入口）/ 提案投票（四状态筛选 open/adopted/rejected/history + 提案卡 + 发起表单 + 未关注引导）。
- IP 内搜索：回车或失焦提交（输入过程不即时过滤）；搜索后停留在当前三模块结构，各 tab 内过滤同关键词；tab 计数与媒体类型 chips 计数随命中数收缩，清空搜索还原全量；当前 tab 无命中 → EmptyState「未找到与「q」相关的内容」。
- 内容分享 tab 只收该 IP 的二创（zone=fanwork）；作品卡复用内容详情浮层（`Component: ContentDetailOverlay`）。
- 讨论区「发起讨论」门（#494，SP-17/T2 门语义自 DiscussionBoard 移植到在役入口）：未登录点击开登录浮窗（登录成功自动续做跳发帖页，不再借受保护页 redirect 硬跳）；能力拒绝（封禁/信誉）禁用 + 服务端原因；合格用户直链发帖页。讨论列表行作者 = UserHoverCard 触发器（20px 头像 + 昵称）；行本体整行可点开帖浮层（div role=button 承载键盘可达性，button 内不允许嵌套交互元素，作者链接 stopPropagation 防误开）。
- 讨论帖详情为页内浮层（DiscussionDetailOverlay）：标题/正文/作者 + 回帖；Esc、浏览器后退、点遮罩或 X 关闭；加载失败呈现 role="alert" + 重试。楼主（24px 头像）与回帖作者（ReplyList 顶层与嵌套，20px 头像）= UserHoverCard 触发器（#494）。
- 共治提案卡片：字段级 diff（简介文本块 / 封面 URL / 标签 +绿 −红 chips）+ 赞成/反对双色进度条 + 门槛刻度（取自后端 config，禁止前端硬编码）+ 剩余天数 + 投票按钮；已投显示所投选择并锁按钮；未关注者投票被拒（PROPOSAL_NOT_ELIGIBLE）→ 页内「关注后可参与共治投票」面板一键关注原地解锁。
- 头部身份区：封面/名称/类目/简介/TagBadge 标签 + 关注数/讨论数/作品数三统计 + FollowButton（#415 O1b 恒宽规范：组件内置「取消关注」隐藏占位，无外部 min-w）；统计随搜索命中收缩展示。
- 旧子路由 301 收敛：`/ip/[ipId]/[category]` → `?tab=share&type=<category>`；`/ip/[ipId]/discussions*` → `?tab=discussions`。
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画；SSR 只提供身份区与统计首屏，模块列表客户端拉取。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 信誉分 < 3：发帖/投票等互动受既有信誉守卫约束（服务端为准，UI 以服务端错误码呈现引导）。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-background`（SP-12 分层画布：亮 #F5F5F5 画布 / 暗 #010409 画布，卡片浮于画布之上）
- 身份区卡片：封面（208px 宽 / h-36）+ 名称/类目/简介/标签/统计/关注按钮；`bg-card` + 1px border
- 粘性工具行（sticky top-[52px]）：搜索框（药丸形态输入）+ 三模块 tab（药丸 + 计数徽标）；背景 `bg-canvas-default` + 底边框

**控件规格（SP-12 精修方向延续）**
- 三模块 tab 与筛选药丸：FilterPills 形态（见 `Component: FilterPills`）；tab 触控高度三档制中取 36/44px 档；选中态 = accent-subtle 底 + accent-emphasis 字 + 描边。
- 搜索框：rounded-full 输入（信息输入类，非操作按钮），min-h-9；清空 X 按钮内嵌右侧。
- 讨论卡/提案卡：8px 圆角矩形卡片容器，hover 边框 accent 化（150ms）。
- Hero 操作行（关注按钮）：矩形操作控件，min-w-[104px] 固定宽度，同排同高。

**核心组件清单**
- `IPHubClient`（身份区 + 粘性搜索/tab 行 + 三模块编排）
- `IPShareTab` / `IPDiscussionsTab` / `IPProposalsTab`
- `DiscussionDetailOverlay`（#290 新增：讨论帖详情浮层）
- `OverlayMasonryGrid`（作品卡网格，source="ip-page"；页面禁止直接使用裸 MasonryGrid）
- `FilterPills`、`SortSelect`、`TagBadge`、`FollowButton`、`EmptyState`、`Skeleton`

**布局规范**
- 页面最大宽度：1280px（max-w-7xl）
- 无侧边栏全宽布局；区域间距（block）：24px（`gap-6`）；卡片内 16px（`p-4`）
- 分享网格：2 列（≤700px）/ 3 列（≤1100px）/ 4 列（>1100px）
- 讨论列表与提案列表：单列卡片纵排（`space-y-2` / `space-y-3`）

**状态变体**
- default: 身份区 + 三模块 tab + 当前模块列表。
- loading: 各模块自持骨架（分享=卡片网格骨架；讨论/提案=行卡骨架），身份区 SSR 直出。
- empty: 各模块 EmptyState；无 open 提案 → CTA「第一个提案由你发起」；搜索无命中 → 「未找到与「q」相关的内容」+ 清空引导。
- error: 列表加载失败静默为空态；浮层加载失败 role="alert" + 重试；投票/关注失败 Toast。
- 特殊状态：未登录关注/投票跳登录；未关注投票弹页内关注引导。

**响应式规则**
- 移动 (≤700px): 身份区封面与信息纵排；tab 行纵向堆叠（搜索框一行、tab 一行）；分享网格 2 列。
- 平板 (≤1100px): 分享网格 3 列。
- PC (>1100px): 分享网格 4 列，粘性工具行横排。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)；diff 色（emerald/red 系）沿用语义色 token。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns；动效 150ms。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 身份区 + stats；模块列表与搜索计数客户端拉取（`cache: "no-store"`）。

## Page: /ip/[ipId]/discussions 讨论区列表（已移除，#290）

- 路由已删除：301 → `/ip/[ipId]?tab=discussions`。讨论列表并入 IP 详情页 Hub 的 discussions tab（见 `Page: /ip/[ipId]`）；本节仅作历史索引，不再是实现依据。

## Page: /ip/[ipId]/discussions/[discussionId] 讨论详情（已移除，#290）

- 路由已删除：301 → `/ip/[ipId]?tab=discussions`。讨论帖详情改为 IP 详情页内的 `DiscussionDetailOverlay` 浮层（Esc/浏览器后退/遮罩/X 关闭，含回帖），规格见 `Page: /ip/[ipId]`；本节仅作历史索引，不再是实现依据。

## Page: /ip/[ipId]/discussions/new 发帖页

**Key Constraints**
- 二创区页面/组件：依托于 ips.category 进行展示或跳转。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：发帖表单卡片（标题 + 内容 + 提交按钮）

**核心组件清单**
- `Header`
- `MarkdownEditor`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：720px，居中
- 标题输入框 → Markdown 编辑器 → 提交按钮

**状态变体**
- default: 讨论标题 + Markdown 编辑器 + 发布按钮。
- loading: 提交按钮内嵌 Spinner。
- error: 行内红字提示 + Toast 报错。
- 特殊状态：未登录拦截；信誉分不足拦截。

**响应式规则**
- 移动 (≤700px): 表单全宽（margin 16px），编辑器高度 300px。
- 平板 (≤1100px): 表单最大宽度 640px，居中。
- PC (>1100px): 表单最大宽度 720px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /content/[contentId] 内容详情页

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：详情内容卡片 + 评论区 + 版本历史，各模块带 1px border

**核心组件清单**
- `Header`
- `ContentDetail`
- `UserHoverCard`（创作者区头像/昵称触发器，SP-17/T3）
- `FollowButton`（创作者区右侧，接详情 author.is_following 初始态，SP-17/T3）
- `SheetMusicViewer`（content_type=sheet_music 时渲染）
- `ReactionBar`
- `CommentSection`
- `VersionHistory`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：960px，居中
- 详情主体 → 操作栏 → 评论区 → 版本历史，纵向排列
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)
- 创作者区（SP-17/T3 布局A，2026-09-12 Q1 裁决）：标题下第一行为「[头像40px] 昵称 …… [关注]」（头像+昵称 = UserHoverCard 触发器；看自己不显示关注）；其下元信息行「类型 · 浏览 · 日期」（fanwork 含 IP 归属），左缩进对齐昵称（pl-12）；原「作者：xxx」纯文本行移除。original 与 fanwork 详情同构。

**状态变体**
- default: 内容详情 + 点赞/点踩/收藏 + 评论区 + 版本历史。
- loading: 骨架屏（Skeleton 灰色块填充）。
- empty: 内容不存在 404 EmptyState。
- error: 内容被 ban 或权限不足时显示对应 EmptyState。
- 特殊状态：信誉分不足用户评论/点赞按钮 disabled。

**响应式规则**
- 移动 (≤700px): 内容区全宽（margin 16px），操作栏图标按钮横向排列。
- 平板 (≤1100px): 内容区最大宽度 720px，居中。
- PC (>1100px): 内容区最大宽度 960px，居中，评论区侧栏吸附。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /original 原创区首页

**Key Constraints**
- 参考小红书网页端设计：顶部 Tab 导航 + 瀑布流内容，单层导航结构，无二级内容类型筛选。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- **排序语义（#81 权威）**：未选分类且未显式选择排序时请求 `sort=recommended`；选中任何分类时排序默认降级为 `hot`（推荐排序管线无视分类等筛选条件，不得把 `recommended` 误传给带筛选的请求）；深链 URL 携带 `sort=recommended` 与分类参数时同样按 hot 语义处理。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 分类 Tab 栏：Header 下方固定（sticky），高度 `h-12`，底部 1px border 分隔，Tab 项横向滚动
- 主容器：居中最大宽度 1280px，页面背景 `bg-canvas-subtle`
- 内容模块：瀑布流卡片（无外层 border 容器，卡片直接排列）

**核心组件清单**
- `Header`
- `CategoryTabs`（原创区顶部分类 Tab 栏，横向滚动）
- `ContentCard`（原创区简化样式：封面自然比例 + 标题 + @作者 + 点赞数）
- `MasonryGrid`（瀑布流，支持无限滚动）
- `ContentDetailOverlay`（共享详情浮层，source=`zone-page`）
- `SkeletonCard`（内容卡片骨架屏）
- `EmptyState`
- `Footer`

**分类 Tab 栏规范**
- 固定项目：`推荐`（默认选中，始终在第一位）
- 动态项目：从 `/api/v1/categories?zone=original&level=primary` 加载的 11 个一级分类
- 每个 Tab 项: `<button>` 样式，padding `px-4 py-2`，字号 `text-sm`
- **选中态（#64 决策 4 权威，与 IP 库彩色药丸一致）**：`rounded-full border border-accent-emphasis bg-accent-subtle text-accent-emphasis font-semibold`，同时设置 `aria-pressed="true"`（不能只靠颜色表达）；未选中态 `rounded-full text-fg-muted hover:bg-canvas-subtle`、`aria-pressed="false"`
- 横向滚动容器：`overflow-x-auto whitespace-nowrap scrollbar-hide`（隐藏滚动条）
- 无二级内容类型筛选（不区分图文/视频/音频等）

**布局规范**
- 页面最大宽度：1280px，居中
- 分类 Tab 栏：sticky top-16（Header 下方），z-10
- 内容瀑布流：`px-4 py-6`，列数响应式 2/3/4 列
- 卡片间距：`gap-4`

**状态变体**
- default: 推荐流（或选中分类的内容流），瀑布流卡片。
- loading: 骨架屏（SkeletonCard 灰色块，模拟卡片形状），首次加载 12 个占位。
- empty: EmptyState"还没有内容，快来发布第一条吧" + 发布 CTA。
- error: Toast 右上角报错 + 重试按钮。
- 特殊状态：未登录也不影响浏览（原创区公开浏览），信誉分不足不在此拦截。

**无限滚动行为**
- 初始加载：SSR 首屏 24 条
- 客户端滚动：IntersectionObserver 监听底部 sentinel 元素
- 加载更多：`page=2,3,4...` 追加到现有列表（SWR useSWRInfinite）
- 已加载全部时：显示"已经到底了"提示，不再触发请求

**响应式规则**
- 移动 (≤700px): 2 列瀑布流，Tab 栏 sticky 顶部，无 Header 时全宽。
- 平板 (≤1100px): 3 列瀑布流，分类 Tab 栏横向滚动。
- PC (>1100px): 4 列瀑布流，左对齐，分类 Tab 栏居中显示。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片使用 `opacity-90` 适配暗色，占位 SVG 使用反色。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 分类 Tab 点击：切换内容流（`router.push` 更新 URL query），保留滚动位置。
- 卡片点击：打开共享 `ContentDetailOverlay`（source=`zone-page`），不跳转详情页；直接访问 `/original/[contentId]` URL 才使用完整详情页。
- 卡片 hover：封面图 scale-105 + 浅色遮罩（小红书式）。
- 数据加载策略: SSR 首屏，客户端 SWR 无限滚动加载后续页。

## Page: /original/[contentId] 原创内容详情

**Key Constraints**
- 原创区无 IP 概念，严格按照 content_items.category (推荐|影视|游戏|文学等) 分类。
- 隐藏 PR 入口（原创区无协同机制）。
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：详情内容卡片 + 评论区，各模块带 1px border

**核心组件清单**
- `Header`
- `ContentDetail`
- `SheetMusicViewer`（content_type=sheet_music 时渲染）
- `ReactionBar`
- `CommentSection`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：960px，居中
- 详情主体 → 操作栏 → 评论区，纵向排列
- 区域间距（block）：32px (`space-y-8`)

**状态变体**
- default: 内容详情 + 点赞/点踩/收藏 + 评论区（无 PR 版本历史）。
- loading: 骨架屏（Skeleton 灰色块填充）。
- empty: 内容不存在 404 EmptyState。
- error: 内容被 ban 或权限不足时显示对应 EmptyState。

**响应式规则**
- 移动 (≤700px): 内容区全宽（margin 16px），操作栏图标按钮横向排列。
- 平板 (≤1100px): 内容区最大宽度 720px，居中。
- PC (>1100px): 内容区最大宽度 960px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /user/[userId] 用户主页

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：用户信息卡片 + 内容 Tab 切换区（发布/收藏/讨论）

**核心组件清单**
- `Header`
- `ProfileSummaryCard`（SP-18 #508：真实头像 `avatar_url`（img，缺省首字母兜底圆）+ 用户名 + 信誉/加入日期 + bio + **三项统计行** `内容 N · 获赞 N · 粉丝 N`（text-xs 数字 font-semibold，与 UserHoverCard 同源同形——数据 `GET /users/:id` 的 `stats{contents_count,likes_received}` + `followers_count`，SSR revalidate 30s））
- `UserProfileClient`（三 tab 页内切换；`?tab=contents|discussions|collections` 初始态，切换经 `window.history.replaceState` 静默同步 URL 可分享，不触发服务端往返；收藏集 tab 渲染 `UserCollectionsPanel`，见 `/user/[userId]/collections` 节）
- `FollowButton`
- `FollowerListModal`
- `ContentCard`
- `MasonryGrid`（内容 Tab 中使用）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：960px，居中
- 用户信息卡片 → Tab 切换栏 → 内容列表
- 区域间距（block）：24px (`space-y-6`)

**状态变体**
- default: 用户头像/用户名/信誉分 + 关注按钮 + 内容 Tab。
- loading: 骨架屏（Skeleton 灰色块填充用户卡片和内容区）。
- empty: 用户不存在 404 EmptyState；某 Tab 无内容时显示 EmptyState。
- error: Toast 右上角报错。
- 特殊状态：未登录时关注按钮跳转 /login；当前用户自己的主页时隐藏关注按钮显示编辑入口。

**响应式规则**
- 移动 (≤700px): 用户卡片全宽（margin 16px），内容 Tab 列表单列。
- 平板 (≤1100px): 内容区最大宽度 640px，Tab 内容瀑布流 3 列。
- PC (>1100px): 内容区最大宽度 960px，用户信息左侧吸附，Tab 内容瀑布流 4 列。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /settings 账号设置

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 密码修改/注销等破坏性操作需 ConfirmModal 二次确认。
- 联合创作邀请接收开关属于账号偏好设置，必须与 `users.accept_collab_invites` / `GET /api/v1/auth/me` 保持一致；默认值为开启。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：设置分组卡片（个人信息 / 安全设置 / 危险操作），每组带 1px border

**核心组件清单**
- `Header`
- `ConfirmModal`（密码修改确认、账号注销确认）
- `Switch`（接收联合创作邀请）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：720px，居中
- 设置分组卡片纵向排列，组间距 24px (`space-y-6`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 头像、用户名、邮箱（只读）、Bio 编辑表单。
- collaboration-default: 「联合创作邀请」设置组展示 `accept_collab_invites` 开关，说明关闭后其他用户无法向你发送联合创作邀请。
- collaboration-saving: 开关保存时当前行 disabled，显示局部保存状态；其他设置组不应被整页锁定。
- collaboration-error: 保存失败时恢复到上一次服务端值，并显示 localized Toast + 行内错误。
- loading: 保存按钮内嵌 Spinner。
- error: 行内红字错误提示（字段校验失败、旧密码错误等）。
- 特殊状态：未登录拦截跳转 /login。

**响应式规则**
- 移动 (≤700px): 设置卡片全宽（margin 16px），padding 16px。
- 平板 (≤1100px): 设置区最大宽度 640px，居中。
- PC (>1100px): 设置区最大宽度 720px，居中，两侧留白。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。
- 联合创作开关保存调用 `PATCH /api/v1/users/:id`，请求体只包含 `accept_collab_invites` 及当前表单实际变更字段；保存成功后必须刷新 `AuthContext` / `/api/v1/auth/me`。
- 开关必须可键盘操作，使用显式 label，不得只使用颜色表示开启/关闭。

**i18n key namespace**
- 建议 namespace：`settings.*`。
- 联合创作设置覆盖：`settings.collaboration.title`、`settings.collaboration.description`、`settings.collaboration.acceptInvites.label`、`settings.collaboration.acceptInvites.help`、`settings.collaboration.toast.*`、`settings.collaboration.error.*`、`settings.collaboration.a11y.*`。

**Playwright 截图检查点**
- `screenshots/community-collab-settings-desktop.png`：设置页联合创作邀请分组，开关开启。
- `screenshots/community-collab-settings-mobile.png`：移动端设置页，开关 44px 触控目标可见。

## Page: /settings/tag-groups 标签组管理

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：标签组列表卡片 + 新建/编辑表单区

**核心组件清单**
- `Header`
- `TagBadge`
- `ConfirmModal`（删除标签组确认）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：720px，居中
- 标签组列表纵向排列，每组卡片展示名称 + 标签 Badge 列表 + 编辑/删除操作
- 区域间距（block）：24px (`space-y-6`)

**状态变体**
- default: 标签组列表 + 新建按钮。
- loading: 骨架屏（Skeleton 灰色块）。
- empty: 暂无标签组 EmptyState + 新建 CTA。
- error: Toast 右上角报错。

**响应式规则**
- 移动 (≤700px): 列表全宽（margin 16px），操作按钮展开式。
- 平板 (≤1100px): 内容区最大宽度 640px，居中。
- PC (>1100px): 内容区最大宽度 720px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /dashboard/contents 我的内容

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：带 1px 边框的卡片容器

**核心组件清单**
- `AdminNav`
- `Table`
- `ConfirmModal`

**布局规范**
- 页面最大宽度：1280px / 满宽
- 主内容区与侧边栏比例：无侧边栏（全宽）或 3:1/4:1
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 默认数据展示或列表。
- loading: 全屏加载骨架屏（Skeleton），不使用全屏遮罩 loading。
- empty: 使用 EmptyState 组件（图标 + 标题 + 说明 + CTA）。
- error: Toast 右上角报错或内联提示。
- 特殊状态：信誉分不足、权限不足或未登录拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，操作按钮展开式。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 表格最大宽度 1280px。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /dashboard/pr-requests PR 申请管理

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：带 1px 边框的卡片容器

**核心组件清单**
- `AdminNav`
- `Table`
- `ConfirmModal`

**布局规范**
- 页面最大宽度：1280px / 满宽
- 主内容区与侧边栏比例：无侧边栏（全宽）或 3:1/4:1
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 默认数据展示或列表。
- loading: 全屏加载骨架屏（Skeleton），不使用全屏遮罩 loading。
- empty: 使用 EmptyState 组件（图标 + 标题 + 说明 + CTA）。
- error: Toast 右上角报错或内联提示。
- 特殊状态：信誉分不足、权限不足或未登录拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，操作按钮展开式。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 表格最大宽度 1280px。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /dashboard/contributors 贡献者管理

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：带 1px 边框的卡片容器

**核心组件清单**
- `AdminNav`
- `Table`
- `ConfirmModal`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧表格
- 区域间距（block）：32px (`space-y-8`)
- 元素间距（inline）：16px (`gap-4`)

**状态变体**
- default: 数据表格 + 操作列。
- loading: 表格骨架屏（Skeleton），不使用全屏遮罩 loading。
- empty: 使用 EmptyState 组件（图标 + 标题 + 说明 + CTA）。
- error: Toast 右上角报错或内联提示。
- 特殊状态：非 admin/创作者角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，操作按钮展开式。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 表格最大宽度 1280px。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /dashboard/tag-suggestions 标签建议审核

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：标签建议审核表格 + 操作列

**核心组件清单**
- `Header`
- `AdminNav`
- `Table`
- `TagBadge`
- `ConfirmModal`（通过/拒绝确认）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧标签建议审核表格
- 区域间距（block）：24px (`space-y-6`)

**状态变体**
- default: 待审标签建议表格（标签名/内容/建议人/操作）。
- loading: 表格骨架屏（Skeleton）。
- empty: "暂无待审核标签建议" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：非 admin/创作者角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，操作按钮展开式，管理导航折叠。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 左侧管理导航 228px + 右侧表格自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /judge/exam 赛博判官资质考核

**Key Constraints**
- 赛博判官业务规则：只有具有对应类型的判官权限（judge_qualifications）或通过考核才能操作。
- 信誉分必须 >= 3 才能行使众裁权利，否则禁用功能。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：考题卡片（题目 + 选项 + 提交按钮）

**核心组件清单**
- `Header`
- `ExamQuestion`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：640px，居中
- 考题卡片纵向排列，每次展示 1 题
- 支持进度条显示已完成/总题数

**状态变体**
- default: 考题展示 + 选项 + 提交按钮。
- loading: 骨架屏（Skeleton 灰色块）。
- empty: 该类型无可用考题时 EmptyState。
- error: Toast 右上角报错。
- 特殊状态：未登录拦截；已通过考核显示"已获得资格"；信誉分不足显示禁用提示。

**响应式规则**
- 移动 (≤700px): 考题卡片全宽（margin 16px），选项按钮纵向堆叠。
- 平板 (≤1100px): 考题区最大宽度 540px，居中。
- PC (>1100px): 考题区最大宽度 640px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /judge/queue 待审内容队列

**Key Constraints**
- 赛博判官业务规则：只有具有对应类型的判官权限（judge_qualifications）或通过考核才能操作。
- 信誉分必须 >= 3 才能行使众裁权利，否则禁用功能。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：待审案例卡片队列

**核心组件清单**
- `Header`
- `ReviewCard`
- `VerdictDetail`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：720px，居中
- 每次展示 1 个待审案例，投票后展示下一条
- 投票分布实时显示

**状态变体**
- default: 受控内容预览（内容预警横幅 + 点击后加载内容本体 + 案件类型标签）+ 违规/不违规投票按钮 + 理由输入 + 投票分布 + 跳过本案/举报此内容。
- loading: 骨架屏（Skeleton 灰色块）。
- empty: 队列空时 EmptyState"暂无待审内容"。
- error: Toast 右上角报错。
- 特殊状态：未登录拦截；无对应类型判官资格显示"需先通过考核"；信誉分不足禁用投票。

**响应式规则**
- 移动 (≤700px): 案例卡片全宽（margin 16px），投票按钮全宽纵向排列。
- 平板 (≤1100px): 案例区最大宽度 640px，居中。
- PC (>1100px): 案例区最大宽度 720px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /judge/history 我的投票

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 页面位于 `(protected)` route group；未登录访问由受保护布局重定向到 `/login?redirect=/judge/history`。
- 任何登录用户可看自己的投票历史（含被撤权判官）；本页一律不嵌内容预览——审核中内容仅持资格判官可加载、banned 内容不透出。
- 已结束案件的终态与判决口径与 `VerdictDetail` 同源：`closed_approve`/`closed_reject` 前缀 + 不违规比例 ≥ 60% 阈值。
- 入口仅存在于 `/judge/queue` 页头部（与「资质考核」并排按钮），不进用户菜单。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：页面标题区（图标 + 标题 + 计数）+ 投票历史行卡片列表

**核心组件清单**
- `Header`
- `DataList`
- `EmptyState`
- `Skeleton`
- `VerdictDetail`（行展开复用，props 仅 caseId）

**布局规范**
- PC (>1100px)：页面最大宽度 `672px`（max-w-2xl），居中；纵向单列行卡片，间距 `gap-3`。
- 行卡片内部三段：首行（类型标签 + 我的投票标签 + 投票时间右对齐）、理由段（如有：理由文本 + 赞/踩计数）、状态行（案件状态 + 展开判决详情按钮）。
- 分页：`page` + `page_size`（标准钳制），加载更多按钮列表末尾居中。

**状态变体**
- default：`GET /judge/votes/mine` 行渲染——类型标签、我的投票（approve=emerald / reject=destructive 小标签）、投票时间（locale 感知）、我的理由（如有，附理由获赞/踩数）、案件状态。
- 案件状态（进行中）：蓝色小标签「进行中 {total} / {min} 票」。
- 案件状态（已结束）：灰色小标签「已结束」+ 判决结果文本 +「与判决一致」（emerald）/「与判决相反」（destructive）标记。
- 行展开：点击「展开判决详情」按钮后行内嵌 `VerdictDetail`；再点收起。
- loading：3 条 `Skeleton` 行卡片（h-24）。
- empty：`EmptyState`（Scale 图标 +「还没有投票记录」+ 引导文案 + 「前往审核队列」CTA 链接）。
- error：内联红字提示 + 重试按钮（DataList 错误态）。

**响应式规则**
- 移动 (≤700px)：主体 `px-4 py-8`；行卡片全宽；首行元信息可换行（flex-wrap），时间戳随换行右对齐失效为跟随流式。
- 平板 (≤1100px)：同移动布局，最大宽度 672px 生效。
- PC (>1100px)：672px 居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图标使用 `text-muted-foreground`，无图片资源。

**交互细节**
- 展开按钮：`aria-expanded` 暴露展开态；ChevronDown/ChevronUp 图标随态切换。
- 理由赞/踩计数为只读展示（ThumbsUp/ThumbsDown 图标 + 数字，带 aria-label）；点赞交互在展开的 `VerdictDetail` 内进行。
- 键盘：展开按钮 Tab 可达，Enter/Space 触发。
- 数据加载策略：SSR 输出页面框架，客户端按 page 增量加载；重试保留已加载数据。

**i18n key namespace**
- namespace：`judge.history.*`。
- 需要覆盖：`judge.history.title/count/empty/emptyHint/goQueue/loadFailed/myVote/reasonLabel/reasonUpvotes/reasonDownvotes/closed/inProgress/verdictResult/matchVerdict/oppositeVerdict/expandDetail/collapseDetail`。
- 类型/投票标签复用 `judge.*` 与 `judge.reviewCard.*` 既有键；组件内不得硬编码中文/英文文案。

**与现有组件关系**
- 行展开复用 `VerdictDetail`（`GET /judge/cases/:id/verdict`），不复制其投票分布/理由列表实现。
- 列表壳复用 `DataList`/`EmptyState`/`Skeleton`（feedback/mine 同模式）。
- 不依赖 `ContentCard`/内容预览链路。

**Playwright 截图检查点**
- `screenshots/judge-history-desktop.png`：PC 宽度，含标题区、已结束行（判决结果 + 一致/相反标记）、进行中行、展开的判决详情。
- `screenshots/judge-history-empty.png`：空态（EmptyState + 前往审核队列 CTA）。
- 交互检查：queue 入口跳转、行展开/收起、加载更多、空态 CTA 链接。

## Page: /history 浏览历史

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 页面位于 `(protected)` route group；未登录访问由受保护布局重定向到 `/login?redirect=/history`。
- 保留期、分页大小、筛选条件均来自 API 响应或 URL query，组件内不得硬编码保留天数。

**目标与放置**
- 目标：让用户在配置驱动的保留窗口内快速找回看过的内容，并支持 content_type、日期范围、批量删除和失效内容识别。
- 放置：`frontend/app/(protected)/history/page.tsx`，使用全局 `Header`；页面主体不嵌入 Studio/Admin 布局。
- 失效历史项保留浏览时间，但内容区显示不可点击灰色占位，避免用户以为数据丢失。

**核心组件清单**
- `Header`
- `ContentCard`（published 内容）
- `SkeletonCard`
- `ConfirmModal`（清除全部确认）
- `EmptyState`
- `LoadingSpinner`
- `Toast`

**布局规范**
- PC (>1100px)：页面最大宽度 `960px`，居中；顶部为一行工具栏（content_type chips、日期范围、批量模式按钮），下方按日期分组纵向列表；列表项使用紧凑横向卡片，不使用瀑布流。
- 平板 (701-1100px)：最大宽度 `720px`；筛选 chips 可横向滚动，日期范围换到第二行；批量操作固定在工具栏末尾。
- 移动 (<=700px)：主体 `px-4 py-4`；工具栏拆成纵向两组，content_type chips 横向滚动；历史项单列全宽；批量操作条吸附在列表上方而非底部浮层。
- 日期分组标题使用 `text-xs text-fg-muted`，列表项间距 `gap-3`，分组间距 `space-y-6`。

**状态变体**
- default：按日期分组展示 `items`；优先读取新字段 `items`，兼容旧 `history` / `content_item`。
- loading：首屏展示工具栏骨架 + 5 条 `SkeletonCard`，保留稳定高度，避免筛选栏加载时位移。
- empty：保留工具栏，内容区显示 `EmptyState` + 回到首页 CTA；文案来自 `history.empty.*`。
- error：Toast 报错；若已有成功数据，保留旧数据并在工具栏下显示轻量内联错误提示。
- success：删除选中或清空成功后显示 Toast，并局部刷新列表；批量模式自动退出。
- disabled：批量模式无选中项时删除按钮 disabled；失效内容卡片 disabled 且不可聚焦为链接。
- expired/unavailable item：`content: null` 时渲染灰色占位卡片，标题/说明使用 `history.unavailable.*`，整卡不可点击。

**响应式规则**
- PC：工具栏一行，历史项为 `grid grid-cols-[auto_1fr_auto]`（批量复选框 / 内容摘要 / 时间与操作）。
- 平板：工具栏两行，列表项仍横向但封面缩小。
- 移动：列表项改为封面在上、信息在下；复选框保持左上角固定 44px 命中区。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- content_type chip：点击后更新 URL query `content_type` 并重新请求；再次点击当前 chip 回到全部。
- 日期范围：两个日期输入按 `start_date`、`end_date` 写入 query；无效日期使用内联错误，不发请求。
- 批量模式：点击批量按钮后列表项显示复选框；`Delete` 操作必须弹 `ConfirmModal`；清空全部也必须二次确认。
- 焦点顺序：页面标题 -> content_type chips -> start_date -> end_date -> 批量模式 -> 列表项/复选框 -> 分页或加载更多 -> 清空全部。
- 键盘：chips 和列表操作支持 `Tab`、`Enter`/`Space`；日期输入有可见 label；Esc 关闭 ConfirmModal。
- 数据加载策略：SSR 输出页面框架，客户端使用 SWR 按 query 加载；分页使用 `page` + `page_size`，兼容 `limit` 仅在 API 层处理。

**可访问性**
- 所有正文与背景对比度不低于 4.5:1；失效占位使用 `text-fg-muted` 时必须配合足够深的边框/背景 token。
- 所有可点击控件触控目标不小于 44px；横向 chips 之间至少 `gap-2`。
- 批量复选框必须有 `aria-label`，包含内容标题或失效项日期。
- 工具栏使用 `aria-label={t('history.toolbar.ariaLabel')}`；日期范围使用关联 `<label>`。

**i18n key namespace**
- 建议 namespace：`history.*`。
- 需要覆盖：`history.filters.*`、`history.dateRange.*`、`history.bulk.*`、`history.empty.*`、`history.error.*`、`history.unavailable.*`、`history.toast.*`、`history.a11y.*`。
- 组件内不得硬编码中文/英文文案；保留天数由 API `retention_days` 插值。

**与现有组件关系**
- `ContentCard` 只用于有效 published 内容；失效项不得伪装为 ContentCard 链接。
- 删除确认复用 `ConfirmModal`，Toast 复用全局提示模式。
- 不依赖 `ContentDetail`，但跳转目标必须匹配内容详情现有路由 normalize 规则。

**Playwright 截图检查点**
- `screenshots/community-browse-history-desktop.png`：PC 宽度，含筛选工具栏、日期分组、有效内容和失效占位。
- `screenshots/community-browse-history-mobile.png`：移动宽度，chips 横向滚动、批量复选框 44px 命中区可见。
- 交互检查：content_type query、日期 query、删除选中 ConfirmModal、清空后 EmptyState、网络错误保留旧数据。

## Page: /appeals 我的申诉

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：申诉列表卡片 + 新建申诉表单

**核心组件清单**
- `Header`
- `EmptyState`
- `LoadingSpinner`
- `ConfirmModal`（提交申诉确认）

**布局规范**
- 页面最大宽度：720px，居中
- 申诉列表 + 申诉表单，纵向排列
- 区域间距（block）：24px (`space-y-6`)

**状态变体**
- default: 我的申诉列表（含状态 Badge）+ 新建申诉入口。
- loading: 骨架屏（Skeleton）。
- empty: "暂无申诉记录" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：未登录拦截；被 ban 内容才可申诉。

**响应式规则**
- 移动 (≤700px): 列表全宽（margin 16px）。
- 平板 (≤1100px): 内容区最大宽度 640px，居中。
- PC (>1100px): 内容区最大宽度 720px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /messages 消息中心

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation 的表面保持 shadow-none，颜色引用预定义 token；**例外**：顶栏通知下拉面板 `shadow-md`（SP-18 #509 §4.3 明确）。
- 主体使用 1px border；Modal/Popover 遵守全局例外。
- **SP-18 #509（2026-09-14，B 站式改造）**：左栏分类导航 + 内容区双栏；路由 `?channel=all|reply|like|follow|pr|system|broadcast|dm`（默认 all；`?channel=dm&c=<会话>` 深链）；旧 `?tab=notifications|messages` 客户端重定向兼容（→all/dm）。
- 本轮 scope：分类详情列表、私信会话+聊天、顶栏下拉分类直达、未读徽标三处联动；后端唯一改动 = `GET /notifications` 装饰 sender + target_summary（只增不改）。
- Future/out-of-scope：`/api/v1/notifications/stream` 和 `/api/v1/messages/stream` SSE 实时推送；对话聚合页（「查看对话」跳评论锚点）；完整移动端 B 站复刻。

**目标与放置**
- 目标：B 站式「左栏分类导航 + 右侧类型详情/对话」；分类选中态明确可辨（bg-canvas-subtle 圆角块 + accent 着色，消除「融入背景」痛点）；条目 = 触发者 + 动作 + 原内容引用块结构。
- 放置：`frontend/app/(protected)/messages/page.tsx`；未登录访问由 protected layout 重定向。
- Header 通知铃铛 = 分类直达下拉（见 `Component: NotificationDropdown`），点击分类项跳 `/messages?channel=<c>`。

**核心组件清单**
- `Header`
- `MessageCategoryNav`（左栏分类导航：通知七分类 + 分隔线 + 私信；图标+文案+未读 pill；移动 = 水平滚动 chips）
- `NotificationDetailList`（分类详情列表：头行 = 分类标题 + 全部已读；滚动触底加载；骨架/空/错误态）
- `NotificationDetailItem`（条目：UserHoverCard 触发者 + 动作词 + 相对时间 / 载荷安全 Markdown / 原内容引用块 / 分类操作行）
- `ConversationList` + `ChatWindow`（私信分类内双栏；头像/昵称接 UserHoverCard；`?c=` 深链自动选中）
- `CollabInviteCard`（typed message）
- `MarkdownRenderer`（正文/广播）
- `EmptyState`、`Toast`

**布局规范**
- PC (≥768px)：页面最大宽度 `1180px`，`grid-cols-[216px_minmax(0,1fr)]`；左栏 = 页标题「消息中心」+ CategoryNav；内容区依分类二选一（通知详情列表 / 私信 `grid-cols-[280px_minmax(0,1fr)]` 会话+聊天）。
- 移动 (<768px)：左栏折叠为顶部水平滚动 chips（同款选中态语义）；私信降级为会话列表 → 聊天两屏推拉（返回按钮保留）。
- 通知条目：未读 = 左 3px accent 竖条 + `bg-accent-subtle/40` 底 + 用户名/标题 semibold；引用块 = 灰底圆角（kind 徽标 + 标题，hover accent 边）。
- 会话项高度稳定：最小 `64px`；头像、badge 固定尺寸；unread badge 不改变行高。
- 禁止页面 section 再包卡片；列表容器 1px border 圆角，条目 border-b 分隔。

**状态变体**
- default：分类详情列表（sender 装饰缺失时头像占位圆）/ 私信双栏。
- loading：列表骨架 x2（头像圆 + 双行）；会话骨架沿 ConversationList 现状。
- empty：分类空态 EmptyState（`messages.noMessages` + hint）；私信空态引导「选择一个会话开始聊天」。
- error：EmptyState + 重试按钮；保留上一份成功数据。
- unread：手动已读语义——条目 hover「标记已读」小按钮 + 头行「全部已读」（作用于当前分类）；私信打开会话即已读（现状）。
- 徽标联动：读/全部已读/进会话后本地乐观更新 + 静默重拉 unread-count 校准（左栏 / 下拉 / 顶栏总徽标三处一致）。

**响应式规则**
- 移动 (<768px)：chips 触控目标不小于 44px；列表和聊天互斥显示。
- PC (≥768px)：右栏自适应 min-width 0，长标题 line-clamp；消息气泡最大宽度 `min(70%, 620px)`。

**可访问性**
- 分类导航语义按钮组，当前项 `aria-current="page"`；菜单项键盘可达。
- 会话列表项 `role="button"` + tabIndex（div 承载，内含 UserHoverCard 链接）；Enter/Space 打开。
- `ChatWindow` 消息列表 `aria-live="polite"`；发送失败 Toast 不抢焦点。
- 删除/清空类动作必须 `ConfirmModal`；Markdown 链接可聚焦。

**i18n key namespace**
- namespace：`messages.*`（新增 `messages.detail.*` 动作词/操作/种类徽标、`messages.dropdown.viewAll`；频道文案复用 `notification.*`）。
- 不在 TSX 中硬编码「回复了你/查看对话/标记已读/已经到底了」等文案。

**Playwright 截图检查点**
- 桌面：分类左栏 + 回复类详情（含引用块与未读竖条）；私信三栏；顶栏下拉开合。
- 交互检查：分类切换 URL 同步、标记已读徽标联动、?tab= 旧链重定向、DM 收发不回归。

## Page: /rehab 素质建设课程

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 每门课程仅能完成一次，最低阅读 3 分钟（180 秒）。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：课程列表卡片 + 课程内容详情区

**核心组件清单**
- `Header`
- `CourseCard`
- `CourseContent`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：720px，居中
- 课程列表 → 课程内容（Markdown 渲染），阅读计时器

**状态变体**
- default: 课程列表 + 已匹配违规类型高亮。
- loading: 骨架屏（Skeleton）。
- empty: "暂无可选课程" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：未登录拦截；信誉分 ≥ 3 时显示"信誉分正常，无需学习"。

**响应式规则**
- 移动 (≤700px): 课程区全宽（margin 16px），课程内容 Markdown 自适应。
- 平板 (≤1100px): 内容区最大宽度 640px，居中。
- PC (>1100px): 内容区最大宽度 720px，居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /admin/ips IP 库管理

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：待审核 IP 表格 + 操作列

**核心组件清单**
- `Header`
- `AdminNav`
- `Table`
- `ConfirmModal`（通过/拒绝 IP 二次确认）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧 IP 审核表格
- 表格支持状态筛选、搜索

**状态变体**
- default: 待审 IP 表格（名称/分类/提交人/状态/操作）。
- loading: 表格骨架屏。
- empty: "无待审核 IP" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：非 admin 角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，管理导航折叠为顶部 Tab。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 左侧管理导航 228px + 右侧表格自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。
- 驳回原因（T16/FIX-24）：reject 的 ConfirmModal `requireReason` 必填，原因随 `{reason}` 提交落库 `ip_review_logs` 并以 ip_status 系统通知告知创建者；approve 同步发送通过通知。IP 状态机无回退——创建者重提路径 = 重新新建（产品已接受，不提供「修改后重审」）。

## Page: /admin/contents 内容终审

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：待审内容表格 + 操作列

**核心组件清单**
- `Header`
- `AdminNav`
- `Table`
- `ConfirmModal`（ban 内容二次确认）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧内容表格
- 表格支持分页、状态筛选

**状态变体**
- default: 待审内容表格（标题/作者/类型/举报数/状态/操作）。
- loading: 表格骨架屏。
- empty: "无待审内容" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：非 admin 角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，管理导航折叠为顶部 Tab。
- 平板 (≤1100px): 表格自适应宽度，管理导航左侧 180px。
- PC (>1100px): 左侧管理导航 228px + 右侧表格自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /admin/users 用户管理

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：用户表格 + 搜索筛选 + 操作列

**核心组件清单**
- `Header`
- `AdminNav`
- `Table`
- `ConfirmModal`（ban 用户二次确认，输入原因）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧用户表格
- 表格支持搜索、分页、信誉分筛选

**状态变体**
- default: 用户表格（头像/用户名/邮箱/信誉分/角色/状态/操作）。
- loading: 表格骨架屏。
- empty: "无匹配用户" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：非 admin 角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，管理导航折叠为顶部 Tab。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 左侧管理导航 228px + 右侧表格自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /admin/appeal 申诉处理

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：申诉列表 + 申诉详情侧栏 + 处理操作

**核心组件清单**
- `Header`
- `AdminNav`
- `Table`
- `ConfirmModal`（通过/驳回申诉二次确认，输入处理原因）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 申诉列表

**状态变体**
- default: 申诉列表（申请人/类型/原内容/原因/状态/操作）。
- loading: 表格骨架屏。
- empty: "无待处理申诉" EmptyState。
- error: Toast 右上角报错。
- 特殊状态：非 admin 角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，管理导航折叠为顶部 Tab。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 左侧管理导航 228px + 右侧表格自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /admin/config 系统配置

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 热更新配置，重启后恢复 config.yaml 默认值。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：配置分组表单（limits/features/reputation/agent/social/labels）

**核心组件清单**
- `Header`
- `AdminNav`
- `ConfirmModal`（保存配置二次确认）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：720px，居中
- 左侧管理导航 + 配置表单（JSON/YAML 编辑或结构化表单）

**状态变体**
- default: 当前配置键值对表单。
- loading: 骨架屏（Skeleton）。
- error: 行内红字提示 + Toast 报错。
- 特殊状态：非 admin 角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 表单全宽（margin 16px），管理导航折叠。
- 平板 (≤1100px): 配置区最大宽度 640px，居中。
- PC (>1100px): 左侧管理导航 228px + 右侧配置表单 500px。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /admin/notifications 管理员系统通知广播

**Key Constraints**
- 后台页面：Role 必须为 admin；页面只负责系统广播编辑与发送，不提供撤回入口。
- 广播正文允许 Markdown 图片和链接，但预览和发送后的通知详情必须复用安全 Markdown 渲染链路，禁止原始 HTML 绕过消毒。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none；除 ConfirmModal/Dropdown 外不得使用 shadow。

**目标与放置**
- 目标：让管理员创建面向全站活跃用户的系统通知广播，并在发送前明确预览、确认不可撤回和展示收件人数结果。
- 放置：`frontend/app/(protected)/admin/notifications/page.tsx`，使用现有 AdminLayout/AdminNav；不进入普通 `Header` 通知下拉的编辑入口。
- 视觉角色：后台表单工具页，信息密度适中，可扫描，不使用营销式 hero、装饰卡片或横幅。

**核心组件清单**
- `AdminNav`
- `MarkdownEditor`
- `MarkdownRenderer`
- `ConfirmModal`
- `Toast`
- `LoadingSpinner`

**布局规范**
- PC (>1100px)：AdminLayout 左侧 228px 导航；主区最大宽度 `1180px`，使用两列 `grid-cols-[minmax(420px,1fr)_minmax(360px,0.9fr)]`，左侧编辑表单，右侧实时预览。
- 平板 (701-1100px)：两列改为上下堆叠；预览区在编辑区下方，保持 `border border-border-default rounded-lg`。
- 移动 (<=700px)：AdminNav 折叠为顶部或抽屉；表单单列；MarkdownEditor 高度降到 `280px`；发送按钮全宽但仍在正常文档流中。
- 页面区块间距 `space-y-6`；表单字段使用显式 label，字段说明为 `text-xs text-fg-muted`。

**状态变体**
- default：标题输入、Markdown 正文编辑器、预览、发送按钮均可用。
- loading：初始化或发送中显示局部 Spinner；发送中标题/正文/按钮 disabled，预览保持最后输入内容。
- empty：预览为空时显示轻量 EmptyState，占位文案走 `adminNotifications.preview.empty.*`。
- error：字段校验错误显示在字段下方；API 错误 Toast；失败后保留用户输入。
- success：发送成功后 Toast 显示 `recipient_count` 和 `broadcast_at`；表单可选择保留内容但发送按钮恢复可用。
- disabled：非 admin 或权限刷新失败显示 403 EmptyState；发送按钮在标题/正文为空、超长、发送中时 disabled。

**核心交互与焦点顺序**
- 焦点顺序：页面标题 -> 标题输入 -> 正文编辑器 -> 预览区域跳转链接 -> 发送按钮 -> 清空/返回等次要动作。
- 标题输入实时显示字数，约束 1-120 字符；正文实时显示字数，约束 1-5000 字符。
- 点击发送：先前端校验 -> 打开 ConfirmModal -> 确认后调用 `POST /api/v1/admin/notifications/broadcast`，请求体固定 `channel: "broadcast"`。
- ConfirmModal 必须提示不可撤回、将面向活跃用户发送；键盘 Esc 关闭，Enter 不应误触发送，需聚焦确认按钮后 Space/Enter。
- 预览区使用 `MarkdownRenderer`，链接在预览中可聚焦但不自动打开新窗口；图片需有安全 fallback。

**可访问性**
- 正文、字段错误、按钮文字与背景对比度不低于 4.5:1。
- 所有按钮、Tab、预览链接触控目标不小于 44px。
- 图标按钮必须有 `aria-label`；预览区域使用 `aria-live="polite"` 但避免每次键入都朗读完整 Markdown。
- ConfirmModal 使用 `role="dialog"`、`aria-modal="true"`，打开时焦点锁定在弹窗内。

**i18n key namespace**
- 建议 namespace：`adminNotifications.*`。
- 覆盖：`adminNotifications.form.*`、`adminNotifications.preview.*`、`adminNotifications.confirm.*`、`adminNotifications.toast.*`、`adminNotifications.validation.*`、`adminNotifications.a11y.*`。
- 不在 TSX 中硬编码中文/英文按钮、字段、错误、成功文案。

**与现有组件关系**
- 复用 `MarkdownRenderer` 的安全渲染规则；若存在 `MarkdownEditor`，沿用发布页编辑器交互，不新增第二套 Markdown 工具。
- 成功发送后的用户侧展示由消息中心分类详情列表（`NotificationDetailList`，SP-18 #509 起替代旧 NotificationList）负责，本页只显示发送结果，不渲染用户通知列表。
- 使用 AdminLayout/AdminNav 的现有导航密度和 1px 边框语言，不创建独立后台设计系统。

**Playwright 截图检查点**
- `screenshots/community-messages-notifications-admin-desktop.png`：PC 双列编辑 + 预览，发送确认弹窗打开。
- `screenshots/community-messages-notifications-admin-mobile.png`：移动单列表单，预览在下方且按钮 44px。
- 交互检查：空表单校验、Markdown 预览、安全链接、确认后成功 Toast 包含收件人数、API 失败保留输入。

## Page: /admin/categories 分类与标签管理

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：分类树形列表 + 标签管理

**核心组件清单**
- `Header`
- `AdminNav`
- `Table`
- `ConfirmModal`（增删改分类二次确认）
- `TagBadge`
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧分类树/标签列表
- 支持拖拽排序、增删改

**状态变体**
- default: 分类树（父/子级）+ 标签列表 + 操作按钮。
- loading: 骨架屏（Skeleton）。
- empty: 分类/标签为空时 EmptyState。
- error: Toast 右上角报错。
- 特殊状态：非 admin 角色 403 拦截。

**响应式规则**
- 移动 (≤700px): 分类树折叠，管理导航折叠为顶部 Tab。
- 平板 (≤1100px): 树形列表自适应。
- PC (>1100px): 左侧管理导航 228px + 右侧分类管理区自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Page: /admin/agent-config Agent 管理

**Key Constraints**
- 后台页面：Role 必须为 admin 且二次校验拦截，包含 ConfirmModal 二次确认。
- 仅 admin 可见，但不依赖 `agent.web_agent_enabled=true`；管理员必须能在功能关闭时配置 Provider、执行连接/评测检查并查看“尚未开放”状态。该页面本身不得提供绕过发布门直接开启生产功能的快捷操作。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：当前生效配置卡片 + LLM 配置表格

**核心组件清单**
- `Header`
- `AdminNav`
- `ActiveConfigCard`
- `LLMConfigTable`
- `LLMConfigModal`（新建/编辑 LLM 配置弹窗）
- `ConfirmModal`（删除/切换生效确认）
- `EmptyState`
- `LoadingSpinner`

**布局规范**
- 页面最大宽度：1280px
- 左侧管理导航 + 右侧当前配置区 + 历史配置表

**状态变体**
- default: 生效配置卡片 + 配置列表表格 + 新建按钮。
- loading: 骨架屏（Skeleton）。
- empty: 无配置时 EmptyState + 新建 CTA。
- error: Toast 右上角报错。
- 特殊状态：非 admin 角色 403 拦截；`agent.web_agent_enabled=false` 时显示功能禁用提示。

**响应式规则**
- 移动 (≤700px): 表格水平滚动，管理导航折叠为顶部 Tab。
- 平板 (≤1100px): 表格自适应宽度。
- PC (>1100px): 左侧管理导航 228px + 右侧配置区自适应。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 数据加载策略: SSR 基础页面框架，SWR/客户端流式加载动态或个性化数据列表。

## Component: ContentCard

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 二创卡使用 1px border + radius-lg + elevation 1，hover 使用 `border-strong` + elevation 2；原创卡无默认边框，hover 使用浅遮罩、scale 1.05 与 elevation 2。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。
- 原创区卡片使用简化样式（无 IP 名、无标签 Badge、仅显示点赞数）。
- **信息流两档封面（#753 权威，2026-10-01，取代 #87 自然比例条款）**：
  - 两档显示比例（不改原图/服务端数据）：`h/w ≤ 4/3 → 3:4`；`h/w > 4/3 → 9:16`；`object-cover object-center` 中心裁切。
  - 几何优先 `cover_width`/`cover_height`（image = 媒体集首项尺寸；video = poster 尺寸），其次当前图实测（加载自愈链保留）；未知/失败回退 3:4 稳定占位。
  - 视频右上播放角标（半透明圆形）；不加多图数量角标。两行标题/作者/点赞保留。
  - 二创卡与原创卡共用；卡片与详情 contain 不再天然同取景，浮层转场按几何差异走既有居中缩淡降级。

**Props 接口**
```ts
interface ContentCardProps {
  className?: string;
  item: ContentItem;           // 内容数据（必需，含 coverWidth/coverHeight）
  zone: 'original' | 'fanwork'; // 区域标识，决定渲染样式
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构 — 二创区卡片（zone='fanwork'）**
- 外层容器: `<div className="border border-border rounded-lg bg-card shadow-[var(--elevation-1)] overflow-hidden">`（无 padding，内容填满）
- 封面区: 两档比例容器（3:4 / 9:16，#753），`object-cover object-center` 中心裁切
- 信息区: `p-3`，标题（`text-sm font-medium line-clamp-2`）→ 作者 + IP 名行（`text-xs text-fg-muted`）→ 互动数据行（`text-xs` ❤️ + 💬）→ 标签行（最多 2 个低饱和 TagBadge）
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**视觉结构 — 原创区卡片（zone='original'）**
- 外层容器: `<div className="rounded-md bg-canvas-default overflow-hidden cursor-pointer group">`（无 border，更干净的小红书风格）
- 封面区: 两档比例高度（3:4 / 9:16，#753），`object-cover object-center w-full`，`overflow-hidden`（无极端限高）
- 悬停遮罩: `<div className="absolute inset-0 bg-black/10 opacity-0 group-hover:opacity-100 transition-opacity" />`
- 封面缩放: `group-hover:scale-105 transition-transform duration-300`，并在 hover 时提升至 elevation 2。
- 信息区: `p-2`，标题（`text-sm font-medium line-clamp-2`）→ @作者（`text-xs text-fg-muted`）→ ❤️ 点赞数（`text-xs text-fg-muted`）
- 无标签 Badge、无 IP 名

**尺寸规范**
- 二创区卡片: padding 16px (p-4)，封面两档 3:4/9:16（缺省 3:4）
- 原创区卡片: padding 8px (p-2)，封面两档 3:4/9:16（缺省 3:4），最小高度 150px
- 字号: `text-sm` (14px) 标题，`text-xs` (12px) 辅助信息
- 间距: 元素间隙 4px (`gap-1`) 或 8px (`gap-2`)

**状态变体**
- default: 正常展示，原创区无外边框
- hover: 原创区封面微放大 scale-105 + 浅色遮罩；二创区 border 颜色加深
- active: `scale-[0.98]`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 显示 `SkeletonCard` 占位（灰色块模拟卡片形状）
- empty: 不渲染（由父级 MasonryGrid 处理 EmptyState）

**响应式行为**
- 瀑布流列内自适应宽度，不单独控制断点。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 整卡可点击，打开共享 `ContentDetailOverlay`（source 由所在页面传入：`recommendation` / `zone-page` / `ip-page`）；不跳转详情页。直接访问内容 URL 时才使用完整详情页。
- Hover 触发视觉反馈（微缩放 + 遮罩）。
- 键盘行为：支持 Tab 索引切换，Enter 选中。

## Component: MasonryGrid

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。
- 支持无限滚动加载（IntersectionObserver + useSWRInfinite）。

**Props 接口**
```ts
interface MasonryGridProps {
  className?: string;
  items: ContentItem[];
  zone: 'original' | 'fanwork';
  emptyText?: string;
  isLoading?: boolean;
  isLoadingMore?: boolean;
  hasMore?: boolean;
  onLoadMore?: () => void;
}
```

**视觉结构**
- 外层容器: 最短列瀑布流容器 — 按 items 顺序逐条放入当前最短列，DOM/键盘/读屏顺序不变；窗口与图片高度变化时无显著动画地重新平衡。不得使用 CSS `columns-*`（按列优先填充会破坏返回顺序与最短列契约）。
- 卡片高度由 `ContentCard` 封面自然比例决定（`cover_width/cover_height` 数据驱动，见 ContentCard 章节）；极端比例卡片在列内限高 contain，防止单卡主导。
- 哨兵元素: `<div ref={sentinelRef} className="h-4" />` — IntersectionObserver 触发 onLoadMore
- 底部提示: 加载中显示 Spinner，已到底显示 "已经到底了" 文本

**无限滚动行为**
- 使用 IntersectionObserver 监听底部 sentinel 元素
- sentinel 进入视口 → 调用 `onLoadMore` 回调
- 父组件负责分页逻辑（useSWRInfinite），MasonryGrid 仅发出加载信号
- `hasMore=false` 时不触发加载

**尺寸规范**
- 列间距: `gap-4` (16px)
- 列数: 2 列（移动）/ 3 列（平板）/ 4 列（PC），通过列容器/Grid 实现，不依赖 CSS `columns-*` 类名
- 内容卡片由子组件 ContentCard 自行控制高度（自然比例）

**状态变体**
- default: 正常渲染内容卡片列表。
- loading: 初始加载时显示 12 个 SkeletonCard 占位。
- loadingMore: 底部显示 Spinner。
- empty: 使用 EmptyState 组件（图标 + 标题 + 说明 + CTA）。
- error: 底部显示 "加载失败，点击重试" 按钮。

**响应式行为**
- 移动 (≤700px): 2 列瀑布流（最短列布局）
- 平板 (≤1100px): 3 列瀑布流
- PC (>1100px): 4 列瀑布流
- 极端比例封面在列内限高 contain（不撑破列布局）

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 滚动触发加载更多（无需手动点击）。
- 卡片点击由 ContentCard 内部 Link 处理。

## Component: TagBadge

**Key Constraints**
- 使用预设 6 色体系 (blue/green/purple/orange/rose/sky)，颜色值参考 design-system.md 标签颜色表。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- 标签默认无边框，使用纯色背景 + 对应文字色。
- 使用 `rounded-full`、12px medium、20px 高；hover/focus 不改变 border-width 或布局尺寸。

**Props 接口**
```ts
interface TagBadgeProps {
  className?: string;
  color?: 'blue' | 'green' | 'purple' | 'orange' | 'rose' | 'sky';
  children: React.ReactNode;
  onClick?: () => void;
  onRemove?: () => void;
}
```

**视觉结构**
- 容器: `<span className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium tag-{color}">`
- 文字: 标签文本 `{label}`
- 可选的移除按钮: Lucide `X` 图标按钮，必须有本地化可访问名称；精细指针使用扩展 hit area，coarse pointer 目标至少 44px。

**尺寸规范**
- 默认: `h-5 px-2 text-xs`，圆角始终 `rounded-full`。
- 不新增 10px 字号档；需要更紧凑的业务标签时仍使用 12px 并减少水平 padding。

**颜色映射**
- blue: `bg-[#EEF2FF] text-[#4F46E5]` / dark `bg-[#6366F11A] text-[#A5B4FC]`
- green: `bg-[#ECFDF5] text-[#059669]` / dark `bg-[#0596691A] text-[#6EE7B7]`
- purple: `bg-[#F5F3FF] text-[#7C3AED]` / dark `bg-[#7C3AED1A] text-[#C4B5FD]`
- orange: `bg-[#FFFBEB] text-[#D97706]` / dark `bg-[#D977061A] text-[#FCD34D]`
- rose: `bg-[#FFF1F2] text-[#E11D48]` / dark `bg-[#E11D481A] text-[#FDA4AF]`
- sky: `bg-[#F0F9FF] text-[#0284C7]` / dark `bg-[#0284C71A] text-[#7DD3FC]`

**状态变体**
- default: 按 color 显示对应颜色组合。
- clickable: `cursor-pointer`，hover 仅轻微降低亮度，focus-visible 使用统一 2px `ring` + offset；Enter/Space 可激活。
- removable: 文字右侧显示 Lucide `X`，hover/focus 提升图标对比度，不使用 raw SVG 或文本 `✕`。
- reduced-motion 下禁用 active scale；无 loading 状态。

## Component: IPCard

**Key Constraints**
- Browse 变体采用 P-01 方案 B：规则 Grid 中 `w-full min-w-0` 填满轨道，16:10 封面，不得恢复固定 156px 宽度。
- List 变体保留现有详情/最近浏览语义；两种变体都只跳转 `/ip/[ipId]` 并记录最近访问，不改变 API 或路由。
- 使用语义 token、1px border、radius-lg、elevation 1；hover 可提升为 elevation 2，暗色信息区使用 `canvas-subtle`。

**Props 接口**
```ts
interface IPCardProps {
  data: IPCardData;
  variant?: 'browse' | 'list';
  className?: string;
}
```

**视觉结构**
- Browse：整卡 Link；封面 16:10；信息区 12px padding，名称 14px medium，类别 + 内容数与正向趋势 12px；趋势使用 Lucide `TrendingUp`，不使用文本箭头。
- List：保留 40px 缩略图、名称/类别/描述与详情入口；字号只使用 12/14px。

**尺寸规范**
- Browse 宽度完全由父级轨道决定，`w-full min-w-0`；封面 `aspect-[16/10]`。
- 标题 `text-sm`，meta `text-xs`，间距只使用 4/8/12px。

**状态变体**
- default: border + elevation 1；hover: border-strong + elevation 2 + 封面 scale 1.015；active 不产生布局位移。
- focus-visible: 2px ring + offset；reduced-motion 下取消封面缩放。
- loading/empty/error 由 IPBrowseClient 用同轨骨架和 EmptyState 组合负责。

**响应式行为**
- Browse 卡不声明列断点或固定宽度，由 `/ips` 的两列/auto-fit/auto-fill Grid 控制。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 整卡是有完整可访问名称的 Link；Tab 聚焦、Enter 跳转。点击/键盘激活都记录最近 IP。
- **最近访问（#64 决策 16-18 / #73 权威）**：匿名用户记录在本机 localStorage（`recent_ips`，去重保留 6 条，按最近访问排序）；登录后与独立 IP 访问历史模型幂等合并（重复按最新访问时间归并，服务器确认成功后清除本地记录；合并失败时保留本地，不丢失）。可见列表保持当前 6 条上限、按最近访问时间倒序。签入态历史来自账号绑定源（跨会话/跨设备一致），不依赖内容浏览历史。

## Component: IPCategoryTabs（已移除，#290）

- 组件已删除：IP 详情页重构为单页三模块 Hub 后，类目间跳转 tab 不再存在。类目/媒体类型筛选由 `Component: FilterPills` 承担（`IPShareTab` 内），模块切换由 Hub 三 tab（`IPHubClient`）承担。本节仅作历史索引，不再是实现依据；新代码禁止复活本组件。

## Component: FilterPills 筛选药丸（全站筛选形态基准；2026-09-07 SP-14 O1a 矮化裁决定稿）

> 覆盖文件：`frontend/components/ui/filter-pills.tsx`（U-03 从 /ips 现有实现提炼；#414 O1a 按矮药丸新基准改造并收敛全部本地拷贝）。
> 权威：形态/选中态/动效 token 以 `design/design-system.md`「筛选选择控件」为唯一 token 权威，本节为组件规格。
> **裁决更替记载（2026-09-07 SP-14 O1a，用户确认）**：本节取代 SP-12 批次「44px 触控高度 + Check 勾号」旧规格；旧形态不再是任何页面的合法形态。

**Key Constraints**
- 全站筛选/类目选择控件的唯一形态：药丸 `rounded-full`、紧凑高度档（`px-3.5 py-1.5`，约 28px）、**无勾号图标**、`aria-pressed` 表达选中。
- 选中态全站唯一基准：`bg-accent-subtle` + `text-accent-emphasis` + 1px `border-accent-emphasis` + `font-semibold`；未选中：透明底/透明描边 + `text-muted-foreground`，hover `bg-muted` + `text-foreground`。零新 token。
- 可及性「不只靠颜色」四线索：底色 + 描边 + 字重 + `aria-pressed`（#414 起不依赖勾号图标）。
- 切换交互一律**就地切换 + URL query 同步**（`router.replace`，不滚动不跳页）；禁止整页跳转式筛选。
- 选择模式由 `selectionMode` 显式声明：`"single"`（默认，可选 `clearable` = 点击已选中项清空，用于类目可选场景）/ `"multiple"`（点击添加、再次点击移除、可清空，用于搜索侧栏标签/内容类型）。
- 操作按钮（提交/发布等）不得使用本组件形态（形状语义：矩形=操作、药丸=选择）。

**Props 接口**
```ts
interface FilterPillOption { value: string; label: string; count?: number }

// 判别联合：single（默认）与 multiple 各自约束 value/onChange 形态
{ selectionMode?: "single"; value: string; onChange: (value: string) => void; clearable?: boolean }
{ selectionMode: "multiple"; value: string[]; onChange: (value: string[]) => void }
// 公共：options / ariaLabel（必传，i18n）/ className? / loading? / disabled? / wrap?
```

**布局规范**
- 容器：`nav`，默认横向 `overflow-x-auto`（`scrollbar-width: none`，底部 `pb-1` 防裁切，项间 `gap-1`）；侧栏等窄容器传 `wrap` 改为 `flex flex-wrap gap-1.5` 换行堆叠。
- 每项：`inline-flex flex-shrink-0 items-center gap-1 rounded-full border px-3.5 py-1.5 text-xs font-medium whitespace-nowrap select-none`。
- 移动端 (375px) 保持紧凑高度与横向滚动（或 wrap 换行），不整页跳转。

**状态变体**
- selected：见 Key Constraints 选中态基准（aria-pressed=true）。
- default：透明底 + muted 文字。
- hover：`bg-muted` + `text-foreground`，150ms 颜色过渡。
- focus-visible：`ring-2 ring-ring`，与 Button 统一。
- disabled/loading：整组 `opacity-50` 并保持当前选中态可见。

**暗色模式适配**
- 全部经 token 自动映射（accent-subtle/accent-emphasis dark 值）；dark `--accent-emphasis` #818CF8 对暗卡片 6.34:1 ≥AA（FIX-05 裁决）。

**可访问性**
- 容器 `nav` + `aria-label`；各项 `aria-pressed`；选中不得只靠颜色（底色 + 描边 + 字重三视觉线索 + aria-pressed 程序线索）。
- 键盘：Tab 逐项、Enter/Space 选中；横向滚动区域可用方向键滚动。

**i18n key namespace**
- 由接入方传入 options label（复用各页面既有类目/类型键，如 `home.*`）；本组件自身无常驻字符串，`ariaLabel` 必传。

**收敛注记（#414 O1a 收敛完成态）**
- 已收敛消费方：ContentTypeFilter（收藏集）、IP 库（IPBrowseClient）、原创区（OriginalFeedClient）、IP 详情内容/提案（IPShareTab/IPProposalsTab）、二创首页（HomePageClient，本地拷贝已删除——本页即矮药丸原始基准）、搜索侧栏（FacetedSearchSidebar 三组：分类单选/标签多选/内容类型多选，primary 色系已废）、Studio 发布表单两处（PublishForm 原创类目 + IPPublishForm IP 类目（clearable））。
- 禁止新增偏离形态的筛选控件或本地拷贝；特例（管理后台下拉、时间/排序下拉、TagBadge）见 design-system.md「筛选选择控件」。

## Component: ContentDetail

**Key Constraints**
- 根据 `contentType` 渲染不同的内容展示器（MarkdownRenderer / SheetMusicViewer / MediaGallery 等）。
- 标题、作者信息、分类标签在一体化卡片中展示。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- **媒体集 vs 附件（#80 语义权威）**：image/video 内容的多文件渲染为 `MediaGallery`（画廊/播放器，可顺序浏览）；mod/乐谱/音频/模板/prompt 等类型的文件保持附件下载列表语义。二者渲染与上传链路完全分离。浮层统一版式例外（D5 #862）：`mediaSlot="variant"`（桌面浮层右栏）下，已迁入左列轮播位的查看器族附件（document/model3d/audio/sheet_music/text-pdf）在右栏只保留文件名/大小/下载/扫描状态（下载行 + 扫描卡），不再内联挂重复查看器；独立详情页与移动布局（mediaSlot=inline）保持本条原语义。
- **收藏状态（#74 权威）**：收藏动作显示“已收藏”（收藏成员关系）或“添加到收藏集”，由同一事实源（用户活动收藏集的成员关系）派生，与 `CollectionPicker` 保持一致。
- **作者行内联关注按钮按宿主条件渲染（SP-26 A-8，#780；D1 #858 更新）**：`ContentDetail` 可选 prop `inlineFollowClassName`（缺省渲染内联按钮保持既有调用方行为）；原创页 / 二创独立页 / 浮层移动单列分支传 `"lg:hidden"`（与右栏作者卡 `hidden lg:block` 同断点联动，桌面标准分支不同屏双关注入口），浮层桌面统一右栏分支不传（创作者侧栏不进右栏，内联按钮是唯一直接入口）。改动本节时须保持各分支有且仅有一个可达关注入口。

**Props 接口**
```ts
interface ContentDetailProps {
  className?: string;
  content: {
    id: number;
    title: string;
    description: string;
    contentType: string;
    category: string;
    zone: 'original' | 'fanwork';
    status: string;
    author: { id: number; username: string; avatarUrl?: string };
    tags?: { id: number; name: string }[];
    body?: string;
    media?: Array<{ id: number; url: string; type: 'image' | 'video'; width?: number; height?: number; posterUrl?: string }>; // 媒体集（有序，按 sort_order ASC, id ASC）
    attachments?: Array<{ id: number; name: string; url: string; size?: number }>; // 附件（下载列表）
    isFavorited: boolean;      // 收藏成员关系派生
    createdAt: string;
    updatedAt?: string;
    sourceOriginalId?: number;
    sourceOriginal?: { id: number; title: string; zone: 'original' };
    sourceFanworkId?: number;
    sourceFanwork?: { id: number; title: string; zone: 'fanwork' };
    seriesMemberships?: Array<{
      seriesId: number;
      seriesTitle: string;
      currentIndex: number;
      total: number;
      previous?: { id: number; title: string };
      next?: { id: number; title: string };
    }>;
  };
  isLoading?: boolean;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-lg bg-canvas-default overflow-hidden">`
- 头部区: `p-6 pb-4 border-b border-border-default`
  - 分类标签: `<TagBadge color="blue" label={category} />`
  - 标题: `<h1 className="text-2xl font-semibold text-foreground mt-2">{title}</h1>`
  - 作者行: Avatar + 用户名 + 发布时间，`text-sm text-fg-muted`
  - 可选 `SourceAttribution`: fanwork 且存在内容级来源时显示，置于作者行之后
- 内容区: `p-6`
  - Markdown 正文渲染（MarkdownRenderer）
  - 乐谱渲染（SheetMusicViewer）— 仅 `contentType='sheet_music'`
  - **媒体集（MediaGallery）** — `contentType` 为 image/video 时渲染，见 MediaGallery 章节；附件（下载列表）仅在其他内容类型出现
- 底部操作栏: `<ReactionBar />` 组件
- 正文后扩展区: `<SeriesNav />`（如有） -> `<RelatedFanworks />`（如有） -> `<RelatedContents />`（桌面/web 详情与浮层，见 RelatedContents 章节） -> `<CommentSection />`

**尺寸规范**
- 内间距: `p-6` (24px)
- 标题: `text-2xl` (24px)
- 正文: `text-base` (16px) leading-relaxed
- 分类标签: `text-xs`

**状态变体**
- default: 完整展示内容详情。
- loading: 骨架屏（标题块 + 内容块 Skeleton）。
- empty/404: 内容不存在 EmptyState。
- error: 内容被 ban 时显示对应限制 EmptyState。
- 无 hover/active/focus/disabled 状态（内容静态展示）。

**与现有组件关系**
- 媒体区 = `MediaGallery`（image/video）；附件下载列表只保留给非媒体类型。
- 收藏入口：`ReactionBar` 打开 `CollectionPicker`；“已收藏”状态由收藏成员关系派生，与 picker 行内状态同源。
- 桌面/浮层双栏与连续浏览行为在 `ContentDetailOverlay` 章节定义；本组件是浮层内部复用表面。

## Component: ContentDetailOverlay

**Key Constraints**
- 全站唯一共享内容详情浮层：推荐流、分区页、IP 详情页、Agent 引用卡片与浮层内关联内容统一复用同一组件和内容可见性/错误状态；不得各自实现一套详情弹窗（含 Agent 专属弹窗）。
- 桌面端为覆盖式详情层，移动端占满安全区域内可用视口；直接访问内容 URL 时渲染完整详情页而非强制浮层。
- 浮层承载与完整详情页一致的完整内容（正文、评论区、相关推荐、关联原创/二创、所属 IP）。
- 打开时保存背景滚动位置与触发元素；完全退出后恢复最初触发入口的滚动位置和焦点；Agent 引用入口必须恢复原会话滚动位置并聚焦引用卡片。
- 支持显式关闭、遮罩点击、Esc 和浏览器返回关闭；浮层内部点击不关闭。

**开合转场（整容器封面 morph，唯一现行路径）**
- 转场核心 = 手动计算的整容器 shared-element morph：**整个弹窗容器**从被点卡片的封面矩形生长出来（不是只动封面、壳淡入）——起点帧壳瞬移到卡片位（transform = translate 对齐舞台左上角与封面左上角 + 等比 `scale`），400ms 缓动 `ease` 收敛到 identity；右列随行。起点帧整壳置不透明，frame 0 的实心壳恰好落在来源卡片正上方（舞台与封面像素重合），出场闪变被卡片本体掩盖。
- **等比锚定**：`scale = 卡片封面宽 ÷ 媒体舞台宽`（杜绝非等比压扁文字）；`transform-origin` 锚定媒体舞台左上角（媒体列贴壳左缘，origin ≈ 0 0，仅边框亚像素偏移）。morph 锚点元素 = `data-slot="variant-media-pane"`（移动单列/兜底回退 `detail-cover`）。
- **路径选择（每次操作独立判定，不缓存）**：`prefers-reduced-motion` → 100ms 纯 opacity 淡化；source 矩形不可测（缺失/在视口外/detached/无面积）或舞台不可测或长图当前项（`data-ultra-tall`）→ 居中 `scale(0.96)` 缩淡降级（开/关同口径 400ms ease，直接程序化打开无卡片 source 时同样使用）；否则 morph。
- **关窗 = 独立 morphBack 镜像编排**（identity → 卡片位一次到位，不复用开窗 FLIP 反演——先瞬移再放大回来会造成二次闪现）：①舞台内容若已翻离来源封面（翻页/翻档），关窗开始时先**瞬时回源**（slide 0、档位与宽度无 240ms 过渡——过渡中的盒尺寸会让 morphBack 测量漂移、落点对不齐卡片）；②右列与舞台 chrome（箭头/圆点/角标/播放条让位件/放大/刷新/悬浮返回关闭钮）随收缩 **300ms 同步淡出**（`data-closing` 选择器，`!important` 压过三件套 hover 显现）；③**整壳同程溶解**——transform 与 opacity 同一 transition 400ms ease，落地时壳已全透明，隐藏帧零可见变化（根治关窗末闪）；④**关窗开始即解锁**（第 0ms 解除滚动锁与让位补偿，复位运动被收缩掩盖，等动画结束才解锁会被感知为页面闪跳）；⑤隐藏时机贴动画结束（≈415ms），消灭静止死帧；遮罩与壳层同程 400ms 淡出。
- **入场起跑时机（无媒体就绪门）**：层数据落定（含错误态）+ 媒体列首次实测（ResizeObserver 回报）即起跑，不等封面 decode——首帧由 hold 保持层（卡片快变体，必命中缓存）自然呈现，规范变体就绪后经 `HoldCrossfadeImage` 180ms 交叉淡入；网络悬挂由浮层 2s 保险定时器兜底降级。
- **动效期间零换图**：入场未落定期首项图片渲染卡片封面当前 src（`coverHoldSrc`）；媒体链选出与卡片封面不同文件时，入场落定后才切换。动效元素临时提升合成层（will-change），落定释放。
- **图源两变体渐进**：卡片封面 = 快变体 `w=420`（带宽/解码轻）；浮窗首帧保持层沿用卡片当前渲染串（必命中缓存、秒出）；入场落定且规范变体 `w=1080` 解码就绪后 180ms 交叉淡入换入（`coverRenderSrc` 优化器管线）；SVG 与 data: 占位直通原地址（优化器对 SVG 400）。浮窗模式的卡片封面用受控 `<img>`（响应式 sizes 无法跨端钉死同一变体）。MediaViewer 看大图维持原图。
- **几何统一**：卡片 cover 盒与浮窗舞台盒同一比例数据源——cover 元数据缺失时卡片在封面加载后用实测 intrinsic 回填（与浮窗媒体链同源），防御值同为 3:4；舞台锚点盒不含翻页控件。浮层打开期间触发卡带 `data-overlay-motion-lock` 锁定 hover 缩放，完全关闭后解除。
- **翻页 slide 交换 = 双层真交叉淡出 + 发号牌制**：新 slide 未就绪（图片未解码/视频缺元数据）时旧层满不透明保持（hold）、新层 opacity 0 被压在下；就绪（或失败放行）才同帧起跑 **180ms** 双层交叉淡出（新层淡入 + 旧层淡出），**240ms** 后移除旧层。快速连按时已在保持/淡出的层被最新切换立即接管（**发号牌制**：仅最新切换持有旧层清理权，防连按定时器误杀新层），任意时刻舞台至多 2 层（1 新 + 1 保持/淡出中）。就绪门只作用于翻页交换，不进开场。
- **遮罩与面板同钟**：遮罩视觉由 dialog 外兄弟层 `.content-detail-backdrop` 承载（`pointer-events-none fixed inset-0 z-[70]`，top-layer 语义保证其在面板之下、页面之上）——开 = 按压反馈层 0.35（160ms ease-out，数据未就绪期的唯一视觉反馈）→ 入场动效起跑同帧 400ms ease 升至 1；关 = 与壳层同程 400ms 降至 0；reduced-motion 随 100ms 淡化档。**禁止**使用 `::backdrop` CSS 动画（Safari 不执行 `::backdrop` 动画，两方向瞬现瞬消）；原生 `::backdrop` 仅保留透明命中层（背板点击 target === dialog）。桌面面板视觉（底色/边框/圆角/阴影）随壳层元素走、dialog 永久只承担定位与尺寸——入场前壳层 opacity 0 时不得残留白板面板。
- 封面加载与主体同步：浮层在最终封面几何内展示媒体加载态（骨架/稳定占位）；封面加载成功才显示主体内容；加载失败显示稳定占位符后仍展示可用详情，不无限阻塞。

**动画参数表（唯一权威数值）**

| 动效 | 时长/缓动 | 形态 |
|---|---|---|
| 开窗 morph | 400ms `ease` | 整容器 transform：起点 = 卡片封面位姿（scale=封面宽÷舞台宽，origin=舞台左上角）→ identity |
| 关窗 morphBack | 400ms `ease` | identity → 卡片位姿一次到位；transform 与 opacity **同一 transition**（溶解式落地，落地即透明） |
| 关窗 chrome 淡出 | 300ms `ease` | 右列 + 舞台 chrome（箭头/圆点/角标/播放条让位件/放大/刷新/悬浮返回关闭钮）同步淡出（`data-closing`） |
| 关窗隐藏时机 | ≈415ms | 贴动画结束（400ms + 余量），消灭静止死帧 |
| 关窗解锁 | 0ms | 关窗开始即解除滚动锁与让位补偿 |
| 翻页 slide 交叉淡出 | 180ms `ease` 双层 | 新层淡入 + 旧层淡出同帧起跑；240ms 移除旧层（发号牌制，任意时刻 ≤2 层） |
| 档位/跨内容宽度过渡 | 240ms `cubic-bezier(0.22,0.61,0.36,1)` | 媒体列与 dialog 宽同程（SP-12 缓动口径）；关窗回源帧与首帧测量帧关闭过渡 |
| 遮罩 | 同壳层钟 | 开 = 0.35（160ms ease-out 按压反馈）→ 起跑同帧 400ms 升 1；关 = 400ms 降 0 |
| 栈内层切换 | 240ms 同缓动 | 水平滑动 + 淡入（push 右入 / pop 左入） |
| 封面 settle 交叉淡入 | 180ms | hold（卡片 420 快变体）→ 规范变体 w=1080 |
| 降级 fallback | 400ms `ease` | 居中 `scale(0.96)` 缩淡（source/舞台不可测、长图当前项） |
| reduced-motion | 100ms | 纯 opacity 淡化（SP-12「动效 150ms」豁免项） |

**导航栈（逐层返回）**
- 浮层内访问关联内容压入内部导航栈，栈深度 ≤ 5（2026-08-04 三缺口执行规划；P-01 原型为"无硬上限"，生产以此为准）。
- 返回类手势（返回按钮、Esc、浏览器后退）逐层弹出；退出类手势（右上关闭、背板点击）退出整个栈。
- 返回文案只显示来源或上一条内容标题，不显示层数或解释文本；Agent 来源显示"返回对话"。
- 每层记忆唯一内部内容滚动容器的滚动位置：弹层恢复该层记忆位置，新层回到顶部。
- 私信聊天浮层、媒体查看器与图片预览可叠加在内容详情最上层；Esc/背板/移动返回只关闭最上层，关闭后恢复下层滚动与触发点焦点。

**Props 接口**
```ts
interface ContentDetailOverlayProps {
  contentId: number;
  zone: 'original' | 'fanwork';
  source: 'recommendation' | 'zone-page' | 'ip-page' | 'agent-citation';
  open: boolean;
  onOpenChange: (open: boolean) => void;
  returnFocusRef?: React.RefObject<HTMLElement | null>;
  // #89 连续浏览：触发上下文列表与当前索引（移动端从卡片网格进入时传入）
  contextList?: Array<{ id: number; zone: 'original' | 'fanwork' }>;
  contextIndex?: number;
}
```
（浮层内关联内容的导航栈内部状态由组件持有；对外仅暴露当前层打开/关闭契约。）

**视觉结构**
- 遮罩层：固定覆盖视口，`--elevation-3` 浮层阴影 + 1px border + 设计系统浮层背景。
- 详情容器：复用 `ContentDetail`，包含独立可访问标题与唯一内部内容滚动区；桌面统一右栏不重复渲染创作者侧栏（创作者行 = 右栏首位，仅头像、昵称、关注）。
- 外壳与封面共享同一开合动画进度：开/关 400ms `ease` 整容器封面 morph（数值详见「动画参数表」）；栈内层切换水平滑动 240ms；reduced-motion 降级为 100ms 纯透明度淡化。
- 触发卡无缩略图或不在视口时，入场降级为居中轻缩放 + 淡化。
- Agent 来源不增加专属详情外观。
- **桌面统一版式（D1 #858 权威，≥960px 唯一版式）**：桌面收敛为单一小红书式左媒体/右信息版式——旧「桌面双栏（#88，全横集 split-media）／竖屏集新版布局（#397 variant）／单列」三分支判定（媒体朝向 × 视口）退役，split 的 64px 常驻控件条（`SPLIT_MEDIA_CONTROLS_HEIGHT`）随之退役（MediaGallery 组件保留给移动/独立详情页）。
  - **断点决定壳层，从 loading 首帧生效**：统一双栏壳（无 header 工具栏行、sr-only 标题、悬浮返回/关闭钮、滚动归属层内 `layer-scroller`）由视口断点 `matchMedia(min-width: 960px)` 决定——不等待媒体朝向/chainReady 才从单列切换；loading/404/403/429/error 各状态保持稳定双栏外壳，图片/探针失败不回退全宽单列。
  - **面板断点对齐**：dialog 面板 `min-[960px]` 收居中面板（高 `min(92dvh,900px)`、**宽 = 内容推导**——顶层层上报的 `--overlay-shell-width`（媒体列 + 固定右列 440），未上报前 `fit-content`，上限 `min(1320px, 100%-2rem)`；圆角/边框/阴影随壳层），960–1023px 不再出现「全屏面板但内部已双栏」的几何缺口。
  - **媒体列几何（内容推导壳宽 + 按内容冻结 + 阅读宽舞台档）**：左媒体列黑底直贴面板（宿主容器桌面零内边距）；右列固定宽 **440**（互动列）；壳宽上限 = **min(1320, 视口宽 − 2rem)**。规则：
    - **按内容冻结**：冻结比例 = 媒体链**首 slide** 的 intrinsic 比例（封面恒首屏后即封面比例；缺尺寸回退 3:4，查看器族名义 3:4）——开窗即锁定，**内容内翻页零几何变化**（3:4/1:1/9:16 跨比例图在同一媒体列内 letterbox，contain 不裁切）；比例互不相同的媒体装不下处黑底 letterbox；长图按真实比例缩窄居中完整显示、无内部竖向滚动。
    - **visual 档**（image/video/audio/fallback_download）：媒体列宽 = clamp(壳高 × 冻结比例, 280, 可用宽)（壳高 = min(92dvh,900px)；横图自然收窄、clamp 满可用宽）。
    - **reading 档（阅读宽舞台）**（document/text_pdf/乐谱族/model3d）：开窗即宽——媒体列取满可用宽（受壳宽上限约束），文档/乐谱/3D 有可读排版宽度。
    - **档位切换**：影像+文档混合内容翻页跨档时**一次 240ms** 宽度过渡（媒体列与 dialog 宽同程、缓动 `cubic-bezier(0.22,0.61,0.36,1)`）；同档内翻页宽度恒定、零上报。首帧宽度即终值（px，无百分比兜底→实测的跳变）；测量落地帧与关窗回源帧关闭过渡。
    - 媒体链为空（loading/错误态）媒体列保持稳定黑底占位（双栏外壳不塌缩）。
  - **媒体几何时序**：媒体链尺寸实测走共享有界就绪预算（`MEDIA_READY_BUDGET_MS`，须短于浮层 2s 入场保险）——已知尺寸直接就绪；未知尺寸在预算内探测（图片 = Image 规范变体探针，视频 = 附件正数尺寸或 `loadedmetadata` 实测）；超时按稳定 fallback 完成当前入场（视频保留真实 URL + 防御比例，不换占位图）。冻结窗口 = 入场转场起跑→落定，窗口内锁存起跑比例——迟到元数据不得在同次入场动画中改列宽；落定后的首项比例修正随一次 240ms 过渡平滑应用（宽度只依赖首 slide，后续位元数据不参与几何）。contain 完整呈现允许黑边，不以裁切消除黑边。
  - **翻页控件（三件套）**：默认仅底部中央半透明圆点（触屏可发现入口）；hover 媒体区与 focus-within 显现左右半透明圆形箭头（垂直中位）+ 右上「N / M」胶囊徽标；触屏（`hover: none`）箭头与徽标恒显保证可发现；控件触控目标 44px；仅多项媒体显示（单项零控件）；**翻页 clamp 在内容边界、不循环——「下一页」绝不变成「下一篇内容」**：首页前翻/末页后翻均无操作，边界态 forbidden（箭头暗化不可点 `disabled`，键盘同样无操作）；键盘 ←/→ 切位且只作用于最顶层活动媒体区——不劫持输入框/评论编辑器（contenteditable）/select/播放器原生控件/上层媒体查看器/登录浮窗；切位按钮点击不触发放大（事件不穿透到主体）。
  - **视频行为（D2 #859，小红书式）**：弹窗内真实比例 contain（允许黑边）；当前活跃且可见的 video `autoPlay + muted + playsInline` 自动静音播放（`play()` 被浏览器策略拒绝时静默降级，controls 手动播放入口保留）；主体点击 = 单次切换播放/暂停（防双触发；用户主动暂停的意图在恢复激活时不被自动续播覆盖，切位换片视为轮播语义复位该意图）；原生 controls 条（44px 近似条内）点击不切播、不翻页、不进查看器；**视频不进 MediaViewer**（全屏用控制条原生全屏按钮），图片点击进查看器行为不变；挂起矩阵 = 切位/压入下一内容层/进入上层弹窗（媒体查看器、登录浮窗）/关闭详情时停止隐藏媒体，恢复激活仅当前项可续播，任何时刻至多一段声音；探针失败/超时保留真实视频 URL（可播放可重试，绝不换成图片占位或送进图片优化器预热）。
  - **媒体源装配（封面恒为首屏 + 全类型托底）与逐类型矩阵**：媒体链 = **有封面 → 封面 slide 0 + 附件序列**（上传者传了封面则第 1 屏恒为封面、翻页进具体内容；封面与图片附件为同一文件时去重保留封面位）；**无封面 → 附件序列 → 自动文字封面**（3:4 渐变字牌）兜底——article/prompt/other 等无媒体类 = 文字封面卡左列 + 右栏（全站形态统一）。附件序列 = 逐附件 slide（可预览族优先、不可预览族托底位，按附件稳定顺序混排）——任何 default 态内容打开舞台非空，绝不空舞台或 undefined。附件资格：image/video 沿用既有契约（`oss_key` 兜底、无前端扫描门）且不限定内容类型（附件族内容的图/视附件参与混排）；audio/model3d/document 需签名 `oss_url` 且扫描门 clean/not_required（沿用 `isPreviewBlockedByScan` 语义）；model3d 的 .mtl 不进；text 仅持久化 MIME=application/pdf；sheet_music 逐附件（musicxml/midi/pdf 按 file_type 优先、持久化 MIME 兜底）；不可预览附件（mscz/mscx/txt/mod 等）逐附件出 `fallback_download` 托底位。顺序 = 后端稳定排序（sort_order ASC NULLS LAST、id ASC，0 有效），前端不重排。封面 intrinsic 尺寸（cover 元数据缺失时）由预加载实测链路回填参与冻结比例推导。逐类型位形态：
    | 类型 | 左列轮播位形态 | 交互要点 |
    |---|---|---|
    | audio | audio 专属音符占位图（300×400）为底 + 底部悬浮 AudioPlayer 条 | 起播权在用户；挂起暂停、切位卸载停播释放 |
    | model3d | ModelViewer 画布（懒分块 + 预算降级） | 拖转/滚轮缩放原生输入不被轮播抢；画布点击不绑定 |
    | document | DocumentViewer 全高容器（消毒 HTML/网格/降级卡） | 文档网格原生滚动不抢；懒分块 |
    | text_pdf | 原生 `<embed type="application/pdf">` 全高 | embed 原生能力；内容点击不绑定，右上放大钮进入放大态（D6 #863） |
    | sheet_music_pdf | 原生 `<embed type="application/pdf">` 全高 | embed 原生能力；内容点击不绑定，无放大入口（仍属乐谱位） |
    | sheet_music_xml | OSMD 横滚容器 | 谱内横向滚动不被箭头拦截（箭头为悬浮小钮） |
    | sheet_music_midi | 乐谱占位图为底 + 底部 MIDI 回放条 | 起播权在用户；挂起暂停（midi 调度停走 + AudioContext 挂起，恢复不自动续播）、切位卸载即停（AudioContext 随组件清理） |
    | fallback_download | 托底属性卡：底图 = 内容封面压暗衬底（无封面按附件族占位图）+ 族图标 + 文件名/大小 + 预览不可用提示 + 下载钮 | 下载许可 = allowCopy 与右栏下载行同源，动作走按需现签路径；名义几何 3:4（visual 档） |
  - **预取与就绪交换（真实媒体延迟）**：**相邻内容 idle 预取** = default 态落定后对 contextList 前后项（next 优先、前后各 1）在空闲期预取详情 JSON + 封面 1080 规范变体（与浮窗首 slide 同址）——`requestIdleCallback`（timeout 3s 兜底）、并发 ≤2、TTL 与 OSS 展示签名对齐（240s 软过期）、失败静默不重试（预取是加速器不是就绪门）、已浏览内容不再回捞、页面隐藏硬取消在途、正式打开命中即认领（claim）消费内存缓存（网络层零新详情请求）；**就绪交换（hold-crossfade）** = 翻页时旧画面保持到新画面就绪再交换——未就绪期旧层满不透明、新层 opacity 0 被压在下（弱网零空白零闪烁），就绪或失败放行后才起跑 180ms 双层交叉淡出（见「开合转场」翻页条目）；**封面预热** = 卡片可见预热与相邻预取的 warmDetail 预热互补供给同一 1080 URL（去重后其一命中即入缓存），开窗不撞冷缓存。
    查看器族 slide 名义几何 300×400（3:4，无 intrinsic 宽高）；首项挂载即 settle（不等 2s 入场保险）；当前位才挂载重型查看器（切位/隐藏层停播并释放资源，首屏不抓全部附件正文）。**播放条让位**：当前位为 audio/midi 播放条形态时，底部圆点与混排类型角标上移到播放条上方（`bottom-32`），非播放条位保持默认贴底（`bottom-3`）。**指示器溢出**：slide 数 >9 隐藏底部圆点、只留 N/M 徽标 + 箭头（各类型无数量上限）；**混排角标**：slide 链含 ≥2 个 family 时逐 slide 左下角显示类型小角标（`content.attachmentPreview.familyLabel.*`，i18n 双语），同质链不显示；**右栏去重**：浮层语境（`ContentDetail mediaSlot="variant"`）下已迁入左列的族（document/model3d/audio 查看器、sheet_music 乐谱查看器）不再在右栏内联挂重复查看器，只保留文件名/大小/下载/扫描状态语义；独立详情页与移动布局渲染不变；**签名过期重试**：查看器位右下角「刷新预览」按钮 = 有限用户重试（重取详情刷新 300s 签名 URL，按附件 id 锚定保持当前位；禁止定时轮询/重复下载计数）。
  - **放大态（D6 #863，多类型化）**：可放大序列仅三类 = 真实图片（image）/ model3d / text 族 pdf（`overlay-media isEnlargeableSlide` 谓词；乐谱族 pdf 仍属乐谱位不放大，自动文字封面/音频背景封面/video poster 不算独立图片附件）。**自动文字封面不可放大**：article/prompt/other 无可预览项时合成文字封面会作为唯一 fallback image slide 进左列（`autoCover` 标记），无放大钮且主体点击无副作用不开查看器；真内容封面（`cover_image_url`）属真实图片，保持可放大。**入口**：image = 主体点击或右上放大钮（`data-slot="media-enlarge-button"`，与三件套同显隐语义：hover/focus-within 显现、触屏恒显、44px 触控目标；多项链中位于 N/M 徽标正下方）；model3d/text_pdf = 仅右上放大钮（画布/embed 点击交原生交互，不绑定）；audio/document/乐谱族/video 位无放大入口（视频全屏用控制条原生按钮）。**放大态内**：统一左右箭头 + 序号（序号独立于左列轮播，仅在可放大项间切换、边界 clamp）；左列 slide 序列与可放大序列以稳定附件 id 映射——在 3D/pdf 位打开即定位该项（不是首图）；关闭（×/Esc）返回最后所看项（左列轮播定位到该项）并恢复触发焦点；Esc 只关最上层；背景滚动锁与焦点可恢复语义照旧；查看器打开期间左列挂起（既有挂起矩阵）且浮层键盘 ←/→ 不劫持。MediaViewer 其他调用方（MediaGallery 等）传参不改，video 兼容渲染保留（详见 Component: MediaViewer）。
  - **× 与返回悬浮、滚动条贯通**：× 悬浮面板右上（半透明圆钮覆盖内容，无 pt-14 整行避让空带；右栏首块右上局部避让 = header 块 `pr-14` 预留关闭钮命中区）；返回钮悬浮媒体列左上，hover 与 aria-label 显示「返回到：XXX」（多层栈 = 上一层标题；栈底 = 来源入口名词）；右滚动列（`layer-scroller`）滚动条贴面板右缘全高贯通。
  - **右栏块序（钉死，全类型一致，各块单实例）**：创作者行（头像+昵称+关注，`ContentDetail` 的 `creatorFirst` 在 ≥960 视口将创作者行置于标题之前；移动 <960 保持「标题在上」既有契约）→ 标题 → 元信息行（fanwork 含「IP：名」）→ 来源归因（fanwork）→ 正文/附件语义区 → 关联块（⓪关联 IP 行 → ①关联的原创 → ②同系列跳转；无关联整块不渲染）→ 评论区 → 推荐区（衍生列表 + 相似推荐 = `RelatedContents`，复用层内 related-fanworks 合同；推荐区在 960–1099 同样可见——`minViewportPx=960` 下浮旧 1100 门，仅浮层路径，其余调用方缺省 1100 不变）。旧 variantTail 把衍生列表放在评论前的结构退役（`OverlayRelatedBlock` 不再含衍生列表）。
  - **ContentSidebar 退出桌面统一右栏**：创作者行来自 `ContentDetail` 头部，相关列表并入评论后推荐区；移动 <960 侧栏照旧渲染（CSS 自隐藏于 <lg，DOM 契约保持）。
  - 动效锚点不变量（R3 契约挂点）：`data-slot="detail-cover"` 锚点盒不含翻页控件、仅在媒体链非空时渲染（空链不产出转场锚点，错误态维持居中缩淡降级）；morph 锚点 = `data-slot="variant-media-pane"` 媒体舞台；媒体几何单一比例源 = 媒体链**首 slide** intrinsic（内容冻结，与当前项无关）。
- **移动单列（#89 权威，<960px 不回归）**：移动端全屏单列 + header 工具栏（返回/关闭/标题，与桌面 float 壳按断点切换）——媒体全宽 contain（行内画廊/CoverImage），信息在其下滚动；媒体集内翻页，最后一项继续上滑 = 沿触发上下文列表前进到下一篇；列表到底显示「已经到底」提示；不提供「上一篇」；查看器不参与内容级切换；长图折叠/就地展开与下载入口保持原契约。

**唯一滚动模型**
- 浮层打开时锁定背景 `html/body`（含滚动条宽度 padding 补偿）；`dialog` 与浮层外壳 `overflow: hidden`，只有内部内容主体滚动；每层只记忆这一滚动容器；不得以隐藏滚动条掩盖双滚动上下文。
- 滚动容器归属由视口断点决定（D1 #858）：桌面 ≥960 = 顶层可见层的 `layer-scroller`（唯一滚动列）；移动 <960 = `overlay-scroller` 单列；焦点与滚动位置按层记忆。

**状态变体**
- loading：结构与真实详情一致的骨架屏；桌面保持稳定双栏外壳（媒体列黑底占位 + 右栏骨架），不以单列态闪现（D1 #858）。
- default：完整公开内容详情。
- forbidden/deleted/not-found/rate-limited：稳定本地化 EmptyState（桌面渲染于右栏、媒体列保持占位），不暴露原始后端错误。
- closing：morphBack 反向收缩 + 整壳溶解（transform 与 opacity 同一 transition 400ms ease），关窗开始即解锁滚动锁、舞台瞬时回源首屏，右列与舞台 chrome 300ms 同步淡出；reduced-motion 下立即或短淡出关闭。

**响应式与可访问性**
- PC：详情层不超过可用视口，内部滚动，关闭按钮（悬浮右上）始终可达；双栏下媒体与信息区均不出界。
- 平板/移动：全屏层，顶部关闭区和底部关键操作满足安全区域与 44px 触控目标；媒体/操作控件保持在边框内（#64 决策 15 权威，桌面/平板/移动皆然）。
- 使用对话框语义、焦点陷阱和背景 inert；打开聚焦标题（桌面 = sr-only 标题锚点），逐层弹出把焦点返回上层的触发链接，完全关闭后聚焦原触发卡片/引用卡片。
- URL、浏览器历史和拦截路由（D3 #860 权威收口，终态）：
  - **打开/压层 = `history.pushState` 到规范路径**（fanwork=`/content/<id>`、original=`/original/<id>`，不加任何签名参数；浮窗会话各层记录在规范路径后原样透传来源页 search——query 驱动宿主页（如 IP hub 的 tab/sort/q）的派生筛选不因压栈被剥参回落，F4 #989）；浮层内逐层跳转逐层改写地址。
  - **连续换篇（#89 移动端上滑切下一篇）= `history.replaceState`** 原地改写顶层记录与 URL，不新增历史。
  - **「深度+URL」单套语义**：≤5 层导航栈与浏览器历史一一对应（每层一条记录，写自有命名空间 state：会话 id/深度/contentId/zone/来源完整 URL；达五层不得写第六条记录）；Next App Router 对 `pushState/replaceState` 的包装层负责补齐其内部字段与 router canonicalUrl，浮层不手工伪造其私有字段。
  - **返回（按钮/Esc）与浏览器返回归并**：统一经 `history.back()` 触发同一个 popstate，按目标记录深度绝对对齐（支持 `history.go(-n)` 多步回退、快速连按、动画重入）；栈底后退 = 关浮窗回来源原位。
  - **×/背板 = 全退**：一次 `history.go(-depth)` 退回会话来源记录；来源页 query/hash、滚动位置与焦点原样恢复；背景列表不卸载。
  - **错误历史语义**：loading/403/404/429/error 各态保持当前内容规范 URL，重试不制造额外历史；关闭一律回来源记录。
  - **刷新/新标签/分享/forward 到旧详情记录** = 规范路径宿主页直开（`/content/<id>`、`/original/<id>` 两条路由承载；forward 落在已关闭浮层的历史记录上时由全局接管者 replace 导航到该记录规范宿主页，地址与可见内容一致，不恢复已销毁组件的媒体状态）。
  - **不引入拦截路由（Intercepting Routes）重构**：浮层继续作为宿主页之上的共享组件，宿主直开与浮层深链共用同一规范 URL 空间。

**Playwright 截图检查点（断言 rig = `frontend/overlay-xhs-verify.mjs`，本地栈 3000/8080 + psql 幂等造数 + 合成附件服务）**
- `screenshots/e1-rig-*.png`：几何——混排跨比例翻页零变化、跨内容宽度不同、阅读宽舞台档、混合档位切换。
- `screenshots/e2-rig-*.png`：动画——开窗 morph 起点/中点/复位、连按双层交叉淡出、关窗中点 scale/落地前透明度/即解锁、翻离首屏关窗瞬时回源。
- `screenshots/e3-rig-*.png`：媒体源——封面恒首屏/去重、封面比例几何实测、无封面附件优先、托底属性卡、乐谱三分支、全类型九位混排逐位非空、边界 forbidden。
- `screenshots/e4-rig-*.png`：预取——相邻 idle 预取、缓存命中零请求、弱网 hold-crossfade、弱网开窗 holdSrc、预取失败静默。
- `screenshots/e5-*.png`：真 Chromium 验收清单（morph 手感/冻结 HUD/档位切换/封面首屏/托底/弱网 hold），存档见 `docs/working/` 验收清单文档。

## Component: MediaGallery 媒体集画廊（#80/#85 权威）

**Key Constraints**
- 只渲染 image/video 内容的有序媒体集（顺序由 `sort_order ASC, id ASC` 的存储契约决定，见 #83）；其他内容类型的文件走附件下载列表，两者语义分离（术语权威：「媒体集」≠「附件」）。
- contain 不裁切：媒体按原始纵横比完整显示，禁止强制 `object-cover` 裁切（先例缺陷：详情页 `aspect-[16/9] max-h-96` 把竖图剪成横向矩形）。
- 容器几何（#753；D2 #859 视频收口）：按当前项媒体决定（首项锁高退役）；移动端通栏自然比例 + 0.75×可用宽最低占位（横图留空居中不裁切）；视频项有正数附件尺寸时容器同按真实比例定型（元数据到达前后几何不变，根除两段式），缺尺寸维持自然流（防御不回归）。
- **长图（#753，`h/w ≥ 16/9` 含 9:16 边界，单一共享常量）**：移动端初始顶部 3:4 折叠（高 4W/3）+ 底部渐隐 +「查看长图」就地展开（不冒泡打开查看器），展开后由页面/浮层主体滚动，不保留 70vh 内部滚动；PC 端随容器等比缩窄居中完整显示。展开状态按内容/图片身份隔离，换内容复位。

**Props 接口**
```ts
interface MediaGalleryProps {
  className?: string;
  items: Array<{ id: number; url: string; type: 'image' | 'video'; width?: number; height?: number; posterUrl?: string }>;
  initialIndex?: number;
  onOpenViewer?: (index: number) => void;   // 点击媒体进入 MediaViewer
  onReachEnd?: () => void;                   // 移动端连续浏览：#89 媒体集内最后一项继续上滑时触发
}
```

**视觉结构**
- 外层容器: `<div className="relative border border-border-default rounded-lg bg-canvas-default overflow-hidden">`，几何按当前项比例（#753；桌面双栏场景由 Overlay 传入高度约束 contain）。
- 媒体项: `object-contain w-full h-full`；当前项 `aria-current="true"`，隐藏项从焦点序移除（`inert` 或 `hidden`）。
- 指示点: 底部居中低调位置指示点——透明圆 = 未浏览，实心圆 = 当前项；`aria-label` 说明「第 X 张 / 共 N 张」；不得闪烁或随切换跳动。
- 翻页: 左右按钮（`outline`/`ghost` 变体，44px 触控目标，键盘可聚焦）+ 滑动手势（触摸滑动翻页）；按钮在首项/末项时 disabled。
- 视频项（D2 #859 小红书式，移动/独立详情页与浮层移动路径共用契约）：活跃项 `autoPlay + muted + playsInline` 自动静音播放（play() 被拒静默降级、controls 保留），非活跃项停播（任何时刻至多一段声音）；展示 `<video controls poster={posterUrl}>`，第一帧 poster 为兜底；主体点击 = 单次切换播放/暂停（controls 条 44px 内点击属原生控件语义），**不打开查看器**（全屏用控制条原生按钮）；图片项点击进查看器契约不变。

**尺寸规范**
- 容器宽度 = 媒体实际可用宽（#753 移动端通栏，不受正文 padding 二次挤压）；高度由当前项纵横比 + 0.75W 最低占位共同决定（长图见折叠条款）。
- 桌面双栏（Overlay 内）：高度上限 = 视口可用高度，宽度按媒体比例自适应。
- 指示点间距 `gap-2`，直径 8px（`w-2 h-2`）。

**状态变体**
- default: 画廊展示当前媒体 + 指示点 + 翻页控件。
- loading: 当前项骨架占位，几何稳定不跳动。
- error: 单媒体失败显示稳定占位符（i18n `media.gallery.error.*`），不阻断画廊切换。
- empty: 媒体集为空时组件不渲染（历史单图/单视频内容仍可渲染单个媒体）。

**关键交互**
- 点击媒体区打开 `MediaViewer`（index = 当前项）；视频项不进查看器（主体点击 = 原地切播，D2 #859）。
- 滑动/按钮翻页只切换当前项，容器几何不变。
- 移动端 `onReachEnd`：媒体集最后一项继续上滑 → 触发连续浏览切换上下文列表下一篇（#89）；桌面端不触发。

**i18n key namespace**
- 建议 namespace：`media.gallery.*`（位置、上一张/下一张、错误、a11y）。

## Component: MediaViewer 全屏媒体查看器（#80/#86 权威；D6 #863 多类型化）

**Key Constraints**
- 规范化既有「图片预览」语义：全站媒体细节浏览统一入口，可叠加在内容详情浮层最上层（层级高于 ContentDetailOverlay）。
- 支持缩放（pinch / 滚轮 / 按钮）、媒体集内翻页、外部点击 / 关闭按钮 / Esc 三种退出。
- Esc/背板只关闭最上层，关闭后恢复下层滚动与焦点（与私信浮层叠加语义一致）。
- 只做媒体浏览，不参与内容级切换（连续浏览由 Overlay 承担）。
- **多类型 slide（D6 #863）**：image = 1–5x 缩放平移（现状）；model3d = 全屏复用 ModelViewer（预算/降级/下载语义同左列）；text_pdf = 全屏原生 embed；video = 既有调用方（MediaGallery 等）兼容渲染保留，不崩溃、不悄然丢项。序号 = 传入序列内的位置——**独立计数由调用方实现**：详情浮层统一版式传过滤后的可放大序列（image/model3d/text_pdf，`overlay-media isEnlargeableSlide` 谓词；乐谱族 pdf 仍属乐谱位不放大，自动文字封面经 `autoCover` 标记排除、音频背景封面/video poster 不算独立图片附件），查看器内左右箭头 + 序号仅在该序列内切换、边界 clamp；左列与放大序列以稳定附件 id 映射（在 3D/pdf 位打开 → 当前项 = 该 3D/pdf），关闭返回最后所看项并恢复触发焦点（见 Component: ContentDetailOverlay 放大态条款）。
- **输入优先（D6）**：model3d/text_pdf 位不绑定任何翻页手势与背板拖拽（stage 解绑 pointer 手势、`touch-action: auto`）——OrbitControls 拖转/滚轮与 embed 原生滚动优先，翻页只走显式箭头；关闭走 ×/Esc。

**Props 接口**
```ts
interface MediaViewerProps {
  className?: string;
  items: Array<{ id: number; url: string; type: 'image' | 'video' | 'model3d' | 'text_pdf'; width?: number; height?: number; posterUrl?: string; fileName?: string; fileSize?: number }>;
  index: number;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onIndexChange?: (index: number) => void;
  contentId?: number;   // D6：model3d 全屏位的下载入口上下文
  allowCopy?: boolean;  // D6：model3d 全屏位的下载许可
}
```

**视觉结构**
- 全屏固定层（`fixed inset-0 z-[60]`，高于 Overlay）：深色背景（设计系统 token，遮罩层级按 Overlay 语义）。
- 当前媒体: 居中 contain，缩放时允许平移（`touch-action: none` + 滚轮/捏合缩放；3D/PDF 位 `touch-action: auto` 交原生交互）。
- 顶部: 位置指示（`第 X 张 / 共 N 张`，序号独立于左列轮播）+ 关闭按钮（右上，44px 触控目标）。
- 底部/两侧: 上一张/下一张按钮（序列 >1 时显示，首末 disabled，边界 clamp 不循环）。
- 缩放控制: 放大/缩小/重置按钮（或手势 + 滚轮等价操作；仅 image 位显示）。

**状态变体**
- default: 显示当前媒体，可缩放可翻页（按类型：image 缩放平移 / model3d 拖转 / pdf 原生滚动）。
- zoomed: 缩放态下平移可用；Esc/背板关闭后恢复原缩放（仅 image）。
- error: 图片加载失败显示稳定占位符 + 重试；model3d 预算/加载失败走 ModelViewer 内置降级卡（超预算提示 + 下载入口）。
- 视频项（D2 #859 收口；D6 兼容语义）：内容详情浮层统一版式的视频不进查看器（弹窗内直接自动静音播放、全屏用控制条原生按钮）；详情浮层已改为传过滤后的可放大序列，既有调用方（MediaGallery 图片/视频混排集）继续传全集——查看器对视频的兼容渲染保留，不丢项，缩放不适用于视频播放器区域。

**关键交互**
- 进入：点击 MediaGallery 媒体区；详情浮层 = 图片主体点击或右上放大钮、model3d/text_pdf 仅右上放大钮（见 Component: ContentDetailOverlay）。
- 退出三通道：背板点击（image/video 位）、关闭按钮、Esc；`reduced-motion` 下短淡出；3D/PDF 位无背板点击（内容铺满，交互归原生）。
- 翻页：左右按钮（全部类型）+ 触摸滑动（image/video 位；3D/PDF 位解绑）；缩放态下滑动优先平移（`gesture` 优先级缩放 > 平移 > 翻页）。
- 焦点：进入聚焦关闭按钮；关闭后焦点返回触发媒体区/放大钮（或 Overlay 当前层）。
- 与 Overlay 叠加：Esc/背板只关查看器；再按 Esc 才关 Overlay 层；查看器打开期间浮层键盘 ←/→ 不劫持。

**i18n key namespace**
- 建议 namespace：`media.viewer.*`（位置、关闭、上一张/下一张、缩放、错误、a11y）；放大钮入口文案在 `media.gallery.enlarge`（左列/画廊表面）。

## Component: SeriesNav 内容系列导航

**Key Constraints**
- 视觉必须克制，定位在 `ContentDetail` 正文/附件与评论区之间，不得喧宾夺主。
- 默认展示前 3 个 series membership；后端返回全部紧凑 membership，超出的项目进入 `更多(N)` overflow menu，不得在 normalizer 中提前截断。
- 上一篇/下一篇不可用时必须显示 disabled 状态，不渲染无效链接。
- **响应式收口（#64 决策 13 / 审计问题 6 权威）**：系列操作行在断点间允许 reflow，但任何控制（上一项/目录/下一项）都不得溢出其容器边框；所有动作满足触控目标并保持逻辑焦点顺序。

**目标与放置**
- 目标：帮助用户在同一内容系列内跳到上一项、下一项或系列目录。
- 放置：`frontend/components/content/SeriesNav.tsx`，由 `ContentDetail` 在正文和 `CommentSection` 之间渲染。
- 多个系列时使用紧凑 tabs 或 segmented control 切换，不使用大卡片组；第 4 个及以后通过可键盘访问的 overflow menu 列出。

**目录选择器（#64 决策 14 / 审计问题 5 权威）**
- 在浮层内点击「目录」打开**有界高度、可滚动、键盘可访问的章节选择器**（listbox/menu 语义），不得离开浮层上下文跳转整页。
- 选择某个章节 = 把该内容推入浮层现有导航栈（与上一项/下一项同模型），不导航到新页面。
- 独立系列路由（`/series/[id]`）与全量系列页仍保持可用，供直接 URL 与站外入口使用；浮层内目录行为不删除或重定义这些公开页面。
- 键盘：打开后焦点进入选择器；上/下方向键移动，Enter 选择入栈，Esc 关闭并返回「目录」trigger。
- 选择器高度有界（如 `max-h-72`）内部滚动；触发项标记当前章节（`aria-selected`）。

**Props 接口**
```ts
interface SeriesNavProps {
  memberships: Array<{
    seriesId: number;
    seriesTitle: string;
    currentIndex: number;
    total: number;
    previous?: { id: number; title: string };
    next?: { id: number; title: string };
  }>;
  onNavigateInOverlay?: (contentId: number) => void; // 浮层内目录选择时压栈
}
```
（`onNavigateInOverlay` 由浮层上下文注入；独立详情页不传则目录退化为指向 `/series/[id]` 的链接。）

**布局规范**
- PC (>1100px)：外层 `border border-border-default rounded-lg bg-canvas-default p-4`，单行布局：系列信息在左，上一项/目录/下一项在右；操作区最小宽度保证三按钮整组不溢出（先例缺陷：`max-w-[72%]` + 固定按钮宽造成「下一章」溢出 23px）。
- 平板 (701-1100px)：系列信息单行，导航按钮换到下一行 `grid grid-cols-3 gap-2`。
- 移动 (<=700px)：全宽单列；tabs 横向滚动；上一项/下一项按钮分两行或两列，保证标题不溢出。
- 按钮使用 `outline`/`ghost` 变体和 lucide `ChevronLeft`、`List`、`ChevronRight` 图标；文字 `text-sm`，辅助位置 `text-xs text-fg-muted`。

**状态变体**
- default：显示当前系列标题、当前位置、上一项、目录、下一项。
- loading：通常随 `ContentDetail` 骨架一起加载；独立加载时显示一条高度稳定的 skeleton。
- empty：无 memberships 时不渲染组件，不占位。
- error：membership 数据无效时不渲染对应 tab，并可在开发日志中记录；用户界面不显示破碎导航。
- success：本组件无写操作。
- disabled：当前为第一项时上一项 disabled；当前为最后一项时下一项 disabled；disabled 按钮保留说明文本和 `aria-disabled`。

**核心交互与焦点顺序**
- 焦点顺序：series tabs（如有）-> `更多(N)` trigger（如有）-> 上一项 -> 目录 -> 下一项。
- tabs 支持键盘左右切换；Enter/Space 激活 tab。
- `更多(N)` 使用 Popover/Menu 语义，N 为 `memberships.length - 3`；菜单中每个系列分别链接 `/series/:id`。打开后用上/下方向键移动，Esc 关闭并把焦点返回 trigger。
- 上一项/下一项是 `Link`，仅在目标对象有有效 `id` 和 `title` 时渲染。
- **目录**：浮层内打开章节选择器（见「目录选择器」）；无 `onNavigateInOverlay` 的独立详情页场景目录指向 `/series/[id]`。
- 所有 trigger、tab 和链接必须使用设计系统的可见 focus ring；hover/active 不能导致布局位移。

**可访问性**
- 对比度不低于 4.5:1；disabled 文案不得低于可读阈值。
- 所有导航按钮触控目标不小于 44px。
- 图标按钮必须有 `aria-label`，包含方向和目标标题或 disabled 原因。
- tabs 使用 `role="tablist"` / `role="tab"`，当前 tab 标记 `aria-selected="true"`。

**i18n key namespace**
- 建议 namespace：`series.nav.*`。
- 覆盖：`series.nav.position`、`series.nav.previous.*`、`series.nav.next.*`、`series.nav.catalog`、`series.nav.disabled.*`、`series.nav.a11y.*`、`series.nav.directory.*`（浮层内目录选择器的标题/空态/当前位置）。
- 不硬编码“上一章/下一章/目录”等可见文案；位置数字可由 translation 插值。

**与现有组件关系**
- `ContentDetail` 渲染顺序建议：`SourceAttribution`（如有）-> 正文/附件 -> `ReactionBar` -> `SeriesNav` -> `RelatedFanworks` -> `CommentSection`。
- 数据来自 `frontend/lib/content.ts` normalize 后的 `series_memberships`。
- 不依赖 `StudioLayout`；管理入口在 `/studio/series`。

**Playwright 截图检查点**
- `screenshots/community-content-series-nav-desktop.png`：中间项显示上一项/目录/下一项。
- `screenshots/community-content-series-nav-mobile.png`：移动 tabs 和 disabled 状态不溢出。
- 交互检查：第一项 disabled previous、最后项 disabled next、多系列 tabs、目录链接到 `/series/:id`。

## Component: SourceAttribution 灵感来源归因

**Key Constraints**
- 仅展示一层来源链；不得递归展示来源的来源。
- 只在 fanwork 且存在内容级来源时渲染；仅 IP 来源时不渲染此行。
- 视觉为标题元信息下方的小字链接，不能抢占内容标题或作者信息层级。

**目标与放置**
- 目标：在二创详情页轻量说明灵感来自某个原创或二创内容，并处理来源下架情况。
- 放置：`ContentDetail` 头部区标题/作者元信息之后、正文之前；由 `frontend/components/content/SourceAttribution.tsx` 渲染。
- 与 `RelatedFanworks` 配合：归因说明“来自哪里”，RelatedFanworks 展示“基于当前内容产生了什么”。

**Props 接口**
```ts
interface SourceAttributionProps {
  zone: 'original' | 'fanwork';
  sourceOriginalId?: number;
  sourceOriginal?: { id: number; title: string; zone: 'original' };
  sourceFanworkId?: number;
  sourceFanwork?: { id: number; title: string; zone: 'fanwork' };
}
```

**布局规范**
- PC/平板：单行 `inline-flex items-center gap-1 text-xs text-fg-muted`，最大宽度跟随内容头部；来源标题超长时 `line-clamp-1`。
- 移动：允许换行到两行，但不能覆盖标题或作者行；触控链接高度至少 44px，可通过 `py-2` 扩大命中区。
- 可使用 lucide `Link` 或 `GitBranch` 小图标 `w-3.5 h-3.5`，颜色随 `text-fg-muted`。

**状态变体**
- default：来源 summary 有效时渲染低权重链接。
- loading：随 `ContentDetail` 头部骨架一起加载；不单独闪烁。
- empty：original 内容、IP-only fanwork 或无来源字段时不渲染。
- error/unavailable：存在 source ID 但 summary 缺失时渲染灰色不可点击文本，使用 `sourceAttribution.unavailable` key。
- success：无写操作。
- disabled：不可用来源不聚焦为链接，使用 `aria-disabled` 或纯文本。

**核心交互与焦点顺序**
- 来源有效时，链接位于作者信息之后、正文之前的焦点顺序。
- `source_original` 链接到原创详情路由；`source_fanwork` 链接到二创内容详情路由。
- 无效来源不响应点击，不显示 hover pointer。

**可访问性**
- 链接文本与背景对比度不低于 4.5:1；使用 underline 或 hover/focus 下划线辅助识别，不只靠颜色。
- 链接触控目标不小于 44px。
- 图标 `aria-hidden="true"`；链接 `aria-label` 包含来源类型和标题。
- 不可用来源使用普通文本，不放入 Tab 顺序。

**i18n key namespace**
- 建议 namespace：`sourceAttribution.*`。
- 覆盖：`sourceAttribution.original`、`sourceAttribution.fanwork`、`sourceAttribution.unavailable`、`sourceAttribution.a11y.*`。
- 不硬编码“灵感来源/内容已下架”等文案。

**与现有组件关系**
- 数据来自 `frontend/lib/content.ts` normalize 的 `source_original` / `source_fanwork`。
- `PublishForm`/`SourceContentPicker` 负责创建来源字段；本组件只读展示。
- 必须嵌入 `ContentDetail`，不单独创建页面区块。

**Playwright 截图检查点**
- `screenshots/community-source-attribution-desktop.png`：fanwork with original source 显示轻量链接。
- `screenshots/community-source-attribution-unavailable.png`：summary 缺失时灰色不可点击文本。
- 交互检查：IP-only fanwork 不渲染、source_fanwork 链接到内容详情、键盘可聚焦有效链接。

## Component: RelatedFanworks 相关二创/衍生作品行

**Key Constraints**
- 只展示当前内容的一层相关作品：original -> related fanworks；fanwork -> derivative works。
- total 为 0 时隐藏组件，不留空白标题。
- 横向作品行最多展示 8 张卡片；更多内容通过查看全部入口进入列表页。

**目标与放置**
- 目标：在内容详情页正文后、评论前，以低视觉权重展示相关二创或衍生作品，鼓励继续浏览或开始创作。
- 放置：`frontend/components/content/RelatedFanworks.tsx`，由原创详情页和二创详情页调用。
- 对外文案中 fanwork 的下一层统一称为 `derivatives` 对应 i18n key，不使用“三创”固定文案。

**Props 接口**
```ts
interface RelatedFanworksProps {
  sourceContentId: number;
  sourceZone: 'original' | 'fanwork';
  titleKey: string;
  createHref?: string;
  viewAllHref?: string;
}
```

**布局规范**
- PC (>1100px)：区块标题行左侧为标题和数量，右侧为查看全部/开始创作；下方横向滚动行，卡片宽 `180px`，间距 `gap-3`。
- 平板 (701-1100px)：卡片宽 `160px`，标题行保持一行，动作按钮可换行到右侧下一行。
- 移动 (<=700px)：卡片宽 `148px`，横向滚动使用 3px 极简滚动条；动作入口在标题下方以低权重按钮显示。
- 外层只使用一个 `border border-border-default rounded-lg bg-canvas-default p-4` 容器，内部不得再包卡片容器。

**状态变体**
- default：加载 page=1&page_size=8 后展示横向卡片行。
- loading：标题骨架 + 横向卡片 skeleton x4，保留高度。
- empty：total=0 时不渲染。
- error：局部内联错误 + 重试按钮；不使用全页 EmptyState。
- success：无写操作；点击开始创作只是路由跳转。
- disabled：createHref 不存在或用户不可发布时隐藏或 disabled 创作入口；查看全部仅在 `total > 8` 时显示。

**核心交互与焦点顺序**
- 焦点顺序：区块标题后的查看全部 -> 开始创作 -> 横向卡片链接。
- 横向区域支持键盘 Tab 访问每张卡片；不要求自定义左右键滚动，但不能造成焦点不可见。
- original 的开始创作链接指向 `/studio/publish/fanwork?source_original_id=<id>`；fanwork 的衍生创作可指向 `source_fanwork_id` 预填。
- 卡片使用 `ContentCard` 小号变体：封面、标题、作者、点赞数；缺少有效 `id/title/zone` 的数据不得渲染为可点击卡片。

**可访问性**
- 标题、链接、按钮对比度不低于 4.5:1；横向滚动不隐藏焦点环。
- 卡片和操作按钮触控目标不小于 44px。
- 横向列表使用 `aria-label` 区分 related fanworks 与 derivative works。
- 查看全部/开始创作图标按钮必须有可读文本或 `aria-label`。

**i18n key namespace**
- 建议 namespace：`relatedFanworks.*`。
- 覆盖：`relatedFanworks.original.*`、`relatedFanworks.derivatives.*`、`relatedFanworks.actions.*`、`relatedFanworks.error.*`、`relatedFanworks.a11y.*`。
- 不硬编码“相关二创/衍生作品/查看全部/开始创作”等文案。

**与现有组件关系**
- 嵌入 `ContentDetail` 评论区上方；与 `SeriesNav` 同级，不互相嵌套。
- 卡片复用 `ContentCard` 小号变体和 content normalize 规则。
- `PublishForm` 通过 `SourceContentPicker` 预填 source 字段；本组件只提供入口 href。

**Playwright 截图检查点**
- `screenshots/community-related-fanworks-desktop.png`：原创详情页有 8 张以内相关二创、查看全部和开始创作入口。
- `screenshots/community-derivatives-mobile.png`：二创详情页衍生作品横向滚动，不出现“三创”硬编码文案。
- 交互检查：total=0 隐藏、total>8 显示查看全部、创建链接 query 正确、无效卡片不渲染。

## Component: RelatedContents 相关内容块（#80/#90 权威）

**Key Constraints**
- 桌面/web 端内容浏览完成后的发现延续：正文与评论区之后展示，不做自动加载下一篇（「下一篇」语义明确排除）。
- 数据来源 = 关联原创/二创（source-linkage #96 交付的最终 `RelatedFanworks`/related-fanworks 合同）+ 相似内容（固定复用列表 API：同 zone、同 `content_type`、同 category，fanwork 有 IP 时再带 `ip_id`、`sort=hot&page_size=12`）。
- 不新增临时 similar endpoint；不把带筛选的 `sort=recommended` 误称为推荐管线。
- 客户端去除当前内容与关联行重复项后最多显示 8 条。
- 移动端不渲染本块（移动连续浏览由 Overlay 承担）；列表到底时显示「已经到底了」提示（到底提示是全站瀑布流统一语义）。

**Props 接口**
```ts
interface RelatedContentsProps {
  className?: string;
  contentId: number;
  zone: 'original' | 'fanwork';
  contentType: string;
  category: string;
  ipId?: number;
  relatedFanworks?: Array<{ id: number; title: string; zone: 'original' | 'fanwork' }>; // #96 合同
}
```

**视觉结构**
- 外层容器: 复用 `RelatedFanworks` 的横向卡片行契约（卡片宽 148~180px、`gap-3`、外层单容器 `border border-border-default rounded-lg bg-canvas-default p-4`）；关联区块标题行（「相关创作」）与相似区块标题行（「你可能也喜欢」）分离。
- 底部到底提示: 与 `MasonryGrid` 一致，显示「已经到底了」i18n 文案，无更多数据时不再请求。

**状态变体**
- default: 关联行（如有）+ 相似内容行（最多 8 条）。
- loading: 区块标题骨架 + 横向卡片 skeleton x4，保留高度。
- empty: 两行都无数据时渲染到底提示（不渲染空块标题）。
- error: 局部内联错误 + 重试；不使用全页 EmptyState。
- disabled: 卡片缺有效 `id/title/zone` 不渲染为可点击卡片。

**核心交互与焦点顺序**
- 焦点顺序：相关创作标题 -> 卡片链接 -> 相似内容标题 -> 卡片链接 -> 到底提示。
- 卡片点击打开共享 `ContentDetailOverlay`（source=`zone-page`，压入当前浮层导航栈）。

**可访问性**
- 对比度与触控目标遵循 RelatedFanworks 同级规则；标题与卡片链接可读文本齐全。

**i18n key namespace**
- 建议 namespace：`media.related.*`（相关创作标题、相似内容标题、到底提示、错误、a11y）。

**与现有组件关系**
- 嵌入 `ContentDetail` 评论区之后（`ContentDetail` 扩展区顺序：`SeriesNav` -> `RelatedFanworks` -> `RelatedContents` -> `CommentSection` 前的到底提示由本块承载）。
- #96 先交付最终 related-fanworks 合同后，#90 组装本块；不得在实现时临时发明数据源。

**Playwright 截图检查点**
- `screenshots/media-related-contents-desktop.png`：正文与评论区之后的相关创作 + 相似内容行。
- `screenshots/media-related-contents-end.png`：「已经到底了」提示。
- 交互检查：去重后 ≤8 条、无临时 endpoint、卡片打开共享浮层。

## Component: MarkdownRenderer

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface MarkdownRendererProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: SheetMusicViewer

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface SheetMusicViewerProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: PRCard

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface PRCardProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。
- 破坏性或协同操作必须包含 ConfirmModal 二次确认弹窗。

## Component: DiffViewer

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface DiffViewerProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: ReactionBar

**Key Constraints**
- 信誉分 < 3 用户：点赞/点踩/收藏按钮 disabled，hover tooltip 提示「信誉分不足」。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，使用 1px border 容器。
- 内容类型为 mod/prompt 时显示「一键部署」按钮（需 `agent_enabled=true`）。
- **查看者反应契约（#64 决策 21-24 / 审计问题 11 权威）**：
  - 读取响应分离公开聚合（`likes`/`dislikes` 计数）与当前登录用户的 `viewer_reaction`（`'like' | 'dislike' | null`）；匿名请求恒为 `null`，绝不把其他用户的反应暴露为当前查看者状态。
  - 持久化继续使用既有 reactions 模型，唯一身份 `(user_id, target_type, target_id)`；重复当前反应 = 取消（回到中性），选择相反反应 = 原子更新（切换时计数与状态不会出现不可能的组合）。
  - 点赞/点踩互斥；刷新后状态由 `viewer_reaction` 稳定回显。
- **收藏语义（#64 决策 25-26 权威）**：`isFavorited` 定义为收藏成员关系——内容属于当前用户至少一个活动收藏集即为“已收藏”；从最后一个收藏集移除后回到未收藏；成员关系由 `CollectionPicker` 与详情动作共享同一事实源。

**Props 接口**
```ts
interface ReactionBarProps {
  className?: string;
  contentId: number;
  contentType: string;
  likes: number;           // 公开聚合计数
  dislikes: number;        // 公开聚合计数
  favorites: number;
  downloads: number;
  viewerReaction?: 'like' | 'dislike' | null;  // 查看者反应（匿名/无记录为 null）
  isFavorited: boolean;    // 收藏成员关系派生
  agentEnabled?: boolean;
  isDownloadable?: boolean;
  isDisabled?: boolean;
  disableReason?: string;
  onLike: () => void;
  onDislike: () => void;
  onFavorite: () => void;
  onShare?: () => void;
}
```

**视觉结构**
- 外层容器: `<div className="flex items-center gap-1 border border-border-default rounded-md bg-canvas-default px-3 py-2">`
- 操作按钮组: 水平排列 `gap-1`，每个操作包含图标 + 计数文字
  - 点赞按钮: `<button className="flex items-center gap-1.5 px-3 py-1.5 rounded-md text-sm hover:bg-canvas-subtle transition-colors">` — `Icon.thumbsUp` + 计数
  - 点踩按钮: 类似点赞，可与点赞互斥
  - 收藏按钮: `<button>` — `Icon.heart` + `isFavorited ? 'text-destructive fill-current' : 'text-fg-muted'` + 计数
  - 分享按钮: `<button>` — `Icon.share` 无计数
  - 下载按钮: `<DownloadButton />` — 只有 `isDownloadable` 为 true 时渲染
  - 一键部署按钮: 只有 `agentEnabled && contentType IN ('mod','prompt')` 时渲染

**颜色规范**
- 未激活: `text-fg-muted hover:text-foreground`
- 已点赞: `text-accent-emphasis`
- 已收藏: `text-destructive`
- 已点踩: `text-fg-muted`（计数仍显示，无强调色）
- 收藏按钮文案：`isFavorited` 时显示「已收藏」，否则「添加到收藏集」（i18n `reactions.favorite.*`）；不得硬编码。

**状态变体**
- default: 显示所有操作按钮及其计数。
- liked: 点赞按钮 accent 色高亮，再次点击取消（回到中性）。
- disliked: 点踩按钮 muted 色，与点赞互斥；再次点击取消。
- favorited: 收藏按钮 destructive 色高亮 + 「已收藏」；再次点击打开 `CollectionPicker`（移除需在 picker 内确认）。
- disabled: `opacity-50 cursor-not-allowed` + tooltip 提示原因。
- loading: 对应按钮内嵌 Spinner 替换图标。
- anonymous: 显示公开聚合计数，`viewerReaction` 为 `null`，收藏入口点击跳转 `/login`。

**响应式行为**
- 移动 (≤700px): 按钮无文字仅图标，紧凑排列 `gap-0.5`。
- 平板+ (≥701px): 图标 + 文字显示，`gap-1`。

## Component: Composer

**Key Constraints**
- 全站唯一聊天式输入组件（#413 F6a 确立）：私信窗、IP 讨论回复、顶层评论、Agent 工作台四处复用；不得再新建平行实现。
- 容器：1px border 输入盒（`rounded-md border-border-default bg-canvas-default`，focus-within 转 `accent-emphasis` 边 + 1px ring），背景融合非独立悬浮卡片；多行自动增高、上限 208px 转内部滚动。
- 按键语义显式模式三档（`enter` / `ctrl-enter` / `button-only`），统一 isComposing 防护：输入法选词 Enter 不得提交。

**发送按钮（2026-09-09 用户验收拍板，参照两态附件图）**
- 位置与形状：内嵌输入盒右下角（与内边缘 8px），**36px 实底圆钮**（`h-9 w-9 rounded-full`），白色上箭头图形（ArrowUp, 2.5 描边）；文本区右/底各预留 44px（`pr-11 pb-11`）任何输入量下不重叠。
- 双态显性：**可发送 = 主题色实底**（`bg-primary text-primary-foreground`，hover `primary/90`）；**不可发送（空文本/禁用）= 浅灰实底 + 弱化图形**（`bg-canvas-subtle text-fg-subtle`）。空灰/满彩的两态切换由调用方 `submitDisabled`（通常 `!text.trim() || busy`）驱动。
- 提交中：保持主题色实底，图形换 spinner（行动进行中的视觉连续性）。
- 流式停止钮（#417）：同一内嵌位、同规格圆钮（主题色实底 + 白色方块图形），渲染期间替代发送钮。
- a11y：按钮 aria-label 必填（sr-only 文本同源）；focus-visible 2px ring。

## Component: CommentSection

**Key Constraints**
- 信誉分 < 3 用户：发布/评论/点赞按钮 disabled，hover tooltip 提示「信誉分不足」。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，使用 1px border 容器。
- 支持楼中楼回复（ReplyList 子组件）。

**Props 接口**
```ts
interface CommentSectionProps {
  className?: string;
  contentId: number;
  comments: Comment[];
  totalComments: number;
  currentUserId?: number;
  isLoading?: boolean;
  isDisabled?: boolean;
  disableReason?: string;
  onAddComment: (text: string) => Promise<void>;
  onDeleteComment: (commentId: number) => void;
  onLikeComment: (commentId: number) => void;
}

interface Comment {
  id: number;
  author: { id: number; username: string; avatarUrl?: string };
  text: string;
  createdAt: string;
  likeCount: number;
  isLiked?: boolean;
  replyCount?: number;
  replies?: Comment[];
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default">`
- 标题行: `<h3 className="text-base font-medium text-foreground px-4 pt-4 pb-2">` 评论 (N)
- 评论输入区（顶部）: `<div className="px-4 pb-4 border-b border-border-default">`
  - Avatar + `<textarea className="w-full border border-border-default rounded-md p-3 text-sm resize-none focus:outline-none focus:ring-2 focus:ring-accent-emphasis" rows={3} placeholder="写下你的评论...">`
  - 底部行: 字数计数 + 「发布」按钮（primary 色）
- 评论列表: `<div className="divide-y divide-border-default">`
  - 每条评论: `px-4 py-3`
    - 头像 + 用户名 + 相对时间
    - 评论内容 `text-sm text-foreground`
    - 操作栏: 点赞/点踩按钮（附聚合计数，来自 reactions 聚合而非冗余列）+ 回复按钮 + 举报按钮（登录可见；ConfirmModal 填原因，重复举报 409 有提示并进入「已举报」态）+ 编辑按钮 + 删除按钮（编辑/删除仅作者可见；编辑走 PATCH 重过审核，422 显示审核拦截文案）
- 高踩比折叠（FIX-29c）：点踩/点赞比 ≥ 阈值（/config/public `social.comment_fold_threshold` 下发，勿硬编码）默认折叠为「已折叠 · 点击显示」，展开后可再收起；点赞为 0 且有点踩视为无穷大同样折叠
    - 回复区: 「展开回复/收起回复」懒加载开关（GET `?parent_id=` 拉取子回复），两级扁平展示——对回复的回复提交时 parent_id 挂到顶层根，不产生第三层缩进
  - 加载更多: 底部「加载更多评论」按钮（服务端 total 驱动；每页 20 条，替代旧版固定 50 条截断）

**尺寸规范**
- 内间距: `px-4 py-3`
- 头像: `w-8 h-8` (32px)
- 评论输入框: 最小高度 80px (3 行)
- 字号: `text-sm` (14px) 评论内容，`text-xs` (12px) 辅助信息

**状态变体**
- default: 评论列表 + 输入框。
- loading: 骨架屏评论块占位。
- empty: "暂无评论，快来抢沙发吧" EmptyState + 输入框。
- disabled: 输入框 + 点赞按钮 disabled + tooltip「信誉分不足」。
- error: 发布失败 Toast + 保留输入内容。
- deleted: 评论显示「该评论已被删除」占位文本。

## Component: VersionHistory

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface VersionHistoryProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState
- empty（FIX-42，T51）: 空态文案必须说明版本来源（发布/编辑/PR 合并产生版本）与存量内容无 v1 的原因（版本功能上线前发布，不回填）；走 `content.noVersionHistory` i18n key，`text-muted-foreground` 一行展示，不使用红色 destructive 边框（空态非错误）。

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: FileUploader

**Key Constraints**
- 必须读取 config.yaml 的文件大小限制（视频≤300MB, 图片≤20MB, 文本≤10MB等）。
- 破坏性操作（如放弃上传或退出）需弹 ConfirmModal。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。
- **媒体集上传编排（#80 决策 / #84 权威）**：image 内容 = 纯图片集 2~9 张；video 内容 = 纯视频集 1~3 个；数量上下限是运行时配置，由 public config 暴露安全值并前端消费（后端为权威校验方，前端只消费合同）。不允许图文混排媒体集；纵横比可混。其他内容类型（article/sheet_music/mod/audio/template/prompt）保持附件语义。
- **按族分组提示（#726）**：附件模式下传入 `familyHints`（注册表投影）时，单一「限制：NMB」行替换为逐族行——`族名：扩展名白名单（或 MIME 说明） · 最大 NMB · 必传/可选`；`required_any_of` 语义 = 命中族标必传（"至少上传一个"），不表示集合内每族都必传；无扩展名白名单的族（text 等）显示族名与 MIME 说明，`client_accept` 的 `*` 通配符不得当文案上屏；不传 `familyHints` 的调用点（IP 封面、编辑器图片）维持旧行为。数据全部来自注册表与 config 投影（含 FALLBACK 兜底表——model3d 族与 3d_print 行不缺失），前端不自建映射。

**Props 接口**
```ts
interface FileUploaderProps {
  className?: string;
  mode: 'media-gallery' | 'attachment';   // 媒体集 vs 附件语义
  contentType: 'image' | 'video' | string;
  maxCount?: number;                        // 媒体集数量上限（public config）
  minCount?: number;                        // 媒体集数量下限（public config）
  familyHints?: UploadFamilyHint[];         // #726 按族分组提示（lib/public-config 投影）
  value?: UploadItem[];
  onChange?: (items: UploadItem[]) => void;
  isBusy?: boolean;
  disabled?: boolean;
  error?: string;
}

interface UploadItem {
  id: string;              // 临时 key（发布前）
  file: File;
  type: 'image' | 'video';
  width?: number;          // image: naturalWidth；video: 首帧尺寸
  height?: number;
  sortOrder: number;       // 从 0 开始，随附件提交；拖动排序后重排
  posterUrl?: string;      // video: 首帧截帧或自定义封面（不属于媒体集）
  previewUrl?: string;
  status: 'pending' | 'uploading' | 'done' | 'error';
}
```

**视觉结构（媒体集模式）**
- 外层容器: `<div className="border border-border-default rounded-lg bg-canvas-default p-4">`
- 上传入口: 点击或拖拽多选（`multiple`）；视频上传后自动从首帧（约 0.1s）经 `<video>` + canvas 截帧导出 JPEG，走既有 oss-token 流程上传为独立 poster 文件；提供「上传自定义封面」覆盖入口；发布表单注明「未上传封面将取视频第一帧作为封面」。
- 九宫格预览: 3 列网格（移动 2 列），每格缩略图 `aspect-square` + `object-contain`；第一格带「封面」标记（首图即封面，image 内容无独立「设为封面」入口）；格子右上移除按钮（可访问名称 + 44px 触控目标）。
- 拖拽排序: HTML5 DnD 在格子间交换；拖动中源格透明、目标格显示占位；排序即时重写 `sortOrder` 并刷新首格封面标记。
- 移除: 移除任意项；低于数量下限或超出上限时表单级提示（i18n `publish.media.*`）。
- 提交前宽高采集: 图片 `naturalWidth/Height`、视频首帧尺寸随附件提交写入既有 `width/height` 字段；服务端拒绝负数、重复顺序、非正宽高与媒体类型不匹配。

**状态变体**
- default: 九宫格缩略图 + 排序 + 移除可用。
- uploading: 对应格内嵌进度/Spinner，禁止移除正在上传项。
- error: 单格红色边框 + 内联错误；整体失败用局部 EmptyState。
- disabled: `opacity-50 cursor-not-allowed`（无发布权限/内容不可上传）。
- empty: 空态提示拖拽或点击选择文件。

**响应式行为**
- PC/平板: 3 列九宫格；拖拽排序可用。
- 移动: 2 列网格；拖拽排序不保证（保留移除与首格标记），键盘/按钮化排序为可选增强。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击/拖拽触发多选上传；预览生成后进入九宫格。
- 键盘行为：移除按钮可 Tab 聚焦、Enter/Space 触发；格子顺序变更通过重新排序后的焦点位置声明。
- 媒体集数量、类型、宽高与 poster 的权威校验在后端发布链路（#83），前端只做合同化提示。

## Component: ExamQuestion

**Key Constraints**
- 赛博判官业务规则：只有具有对应类型的判官权限（judge_qualifications）或通过考核才能操作。
- 信誉分必须 >= 3 才能行使众裁权利，否则禁用功能。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface ExamQuestionProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: ReviewCard

**Key Constraints**
- 赛博判官业务规则：只有具有对应类型的判官权限（judge_qualifications）或通过考核才能操作。
- 信誉分必须 >= 3 才能行使众裁权利，否则禁用功能。
- 受控内容预览（T40/FIX-36d）：内容预警横幅常驻；内容本体点击「查看内容」后才请求（持资格判官读 under_review 豁免），媒体需再点「加载媒体」二次确认后才渲染；卡片提供「跳过本案」与「举报此内容」入口；已投案件不再出现在本人队列。
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface ReviewCardProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: EmptyState

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- 居中展示，图标 + 标题 + 说明 + 可选 CTA，不留空白区域。
- 无边框、无阴影容器，使用纯文本 + 图标布局。

**Props 接口**
```ts
interface EmptyStateProps {
  className?: string;
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: {
    label: string;
    href?: string;
    onClick?: () => void;
  };
}
```

**视觉结构**
- 外层容器: `<div className="flex flex-col items-center justify-center px-4 py-20 text-center md:py-24">`
- 图标区: 56×56 `rounded-full bg-accent-subtle text-accent-emphasis` 柔底圆形，内部图标 24×24。
- 标题: `<h3 className="mt-4 text-base font-medium text-foreground">{title}</h3>`
- 说明: `<p className="mt-2 max-w-sm text-sm text-fg-muted">{description}</p>`
- CTA: 可选 `<div className="mt-4">`，内部动作必须复用 Button 规范。

**尺寸规范**
- 图标柔底: 56×56，内部图标 24×24
- 标题: `text-base` (16px) 加粗
- 说明: `text-sm` (14px)
- CTA 高度按 Button 规范；独立移动动作至少 44px 触控目标

**状态变体**
- default: 图标 + 标题 + 说明 + 可选 CTA。
- 无 hover/active/disabled/loading 状态（静态展示，CTA 按钮遵循 Button 规范）。

## Component: ConfirmModal

**Key Constraints**
- Modal 使用 elevation 3 并保留 1px border。
- 遮罩层 `bg-black/50 backdrop-blur-sm`。
- ESC 和点击遮罩关闭；busy 状态下阻止关闭，保留 U-02A 的 focus trap 与焦点恢复。

**Props 接口**
```ts
interface ConfirmModalProps {
  className?: string;
  isOpen: boolean;
  onClose: () => void;
  title: string;
  message: string;
  confirmLabel?: string;
  cancelLabel?: string;
  variant?: 'default' | 'destructive';
  isLoading?: boolean;
  onConfirm: () => void;
}
```

**视觉结构**
- 遮罩: `<div className="fixed inset-0 z-50 bg-black/50 backdrop-blur-sm" />`
- Modal 容器: `<div className="fixed inset-0 z-50 flex items-center justify-center p-4">`
- 卡片: `<div className="w-full max-w-md rounded-lg border border-border bg-card p-6 shadow-md">`，其中 `shadow-md` 映射到 elevation 3。
- 标题: 20px semibold；消息为 14px muted。
- 消息: `<p className="text-sm text-fg-muted mb-6">{message}</p>`
- 按钮行: `<div className="flex justify-end gap-3">`
  - 取消按钮: `<button className="px-4 py-2 text-sm font-medium text-foreground bg-canvas-default border border-border-default rounded-md hover:bg-canvas-subtle">`
  - 确认按钮: variant 为 destructive 时使用 `bg-destructive text-primary-foreground`，default 使用 `bg-primary text-primary-foreground`

**尺寸规范**
- Modal 最大宽度: 448px (`max-w-md`)，移动端保留 16px viewport gutter
- 内间距: `p-6` (24px)
- 按钮遵循 Button 规范；coarse pointer 目标至少 44px

**状态变体**
- default: 白色背景 + 确认/取消按钮。
- destructive: 确认按钮使用危险色 (`bg-destructive`)。
- loading: 确认按钮内嵌 Spinner，取消按钮 disabled。
- 遮罩点击: 关闭 Modal。
- ESC: 关闭 Modal。

## Page: /agent Agent 工作台（A-06 DeepSeek 化形态；#854 起双主体）

**Key Constraints**
- 双主体路由（#854，2026-10-09）：登录用户需 `agent.web_agent_enabled=true` 且满足既有邮箱验证要求；匿名访客在 `features.guest_agent_enabled=true`（出厂 false）时进入游客工作台（同一组件 `variant="guest"`）。其余 (protected) 路由守卫不放宽；恢复中渲染中性壳，总闸关闭或游客不可用时降级为登录引导。任何携带凭证的请求不降级为游客。
- Agent 是顶部导航进入的独立全页工作台。不得在 Root Layout 挂载全站右下角聊天入口；现有 `AgentChatWidget.tsx` 仅是待迁移的旧实现名。
- 遵守全局 Indigo 三档层级规则：静置面板 `--elevation-1`，抽屉/搜索浮层 `--elevation-3`，阴影永远配合 1px border，不单独承担分隔；视觉 token 全部取自 SP-12 U-01/U-02 定稿（8px 矩形操作控件、高度三档、#f5f5f5 亮画布/#010409 暗画布、150ms 动效）。
- **反冗余原则**：全局导航已有的跳转/功能不在工作台重复；引用卡片打开 ContentDetailOverlay 属内容导航，不违反反冗余。
- 请求契约 = A-01 续写模型：`{conversation_id?, message, context}`，上下文由服务端按 token 预算组装；客户端不再上传历史。
- 唯一滚动模型：工作台固定为 Header 下方剩余视口高度，外壳与会话侧栏/主列不滚动，仅对话正文区域纵向滚动。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface AgentWorkspaceProps {
  initialConversationId?: number;
  onCitationOpen?: (citation: AgentCitation) => void;
  /** #854：'user'（缺省，既有形态）| 'guest'（匿名设备身份：游客端点 +
   *  输入框下沿余量 caption + 用尽转化卡 + 只读会话侧栏）。 */
  variant?: 'user' | 'guest';
}

interface AgentCitation {
  contentId: number;
  title: string;
  zone: 'original' | 'fanwork' | 'ip';
  excerpt?: string;
  /** zone='ip' 时的分类 slug（11 类词表单源）；内容引用不带。 */
  category?: string;
}

interface AgentToolStatus {
  name: 'search_content' | 'search_ips' | 'get_content_detail' | 'get_usage_guide' | 'suggest_publish_metadata';
  status: 'running' | 'success' | 'failed' | 'error' | 'skipped';
  args_summary?: string;   // 服务端派生的参数摘要（检索词/查询扩展词），不含原始 JSON
  hits?: number;           // 检索命中数
  duration_ms?: number;
}
```

**视觉结构**
- 页面外层：受保护的全高工作区，位于共享 Header 下方。
- 桌面布局：会话侧栏 + 主对话区；主区包含会话标题行、消息流（三层生成形态）、引用列表和固定输入区。
- **三层生成形态（A-06 核心，DeepSeek 同构顺序）**：思考折叠区（AgentThinkingBlock，流式展开→完成自动折叠，可手动重开）→ 工具步骤区（AgentToolStatus 可折叠，流式展开→完成折叠，展示步骤数/命中数/参数摘要/耗时）→ 逐字正文（react-markdown 受控渲染 + 行内 [n] 角标）。
- **回合级折叠组件族 V4 边框（#750，2026-10-01）**：思考内容框、工具步骤列表框、本轮详情内容框、引用卡外框四类主框 = `rounded-md border-[1.5px] border-border-strong bg-canvas-default px-3 py-2`（与页面默认底同色，靠边框分层）；折叠头胶囊（AgentMetaPill，含「已深度思考 / N 个工具步骤 / 本轮详情 / N 条参考来源」）同步 1.5px `border-strong` + `bg-canvas-default` 底、保持 `rounded-full` 与紧凑视觉高度，coarse 指针命中区放大至 ≥44px；激活态（参考来源入口）保留 `accent-subtle` 背景反馈，#720 键盘焦点仍为 1px 细描边；卡片内部徽标/侧栏分隔线/错误卡/消息气泡不在此例外内（例外登记见 design-system.md 核心原则 2）。
- **本轮详情胶囊触发（#750）**：一轮终态的用量/trace 入口从裸 `details/summary` 换成共享胶囊触发器（TurnDetailsDisclosure）——单一受控 button 触发（不嵌套 summary，杜绝双切换），默认折叠、可反复开合，`aria-expanded` 与内容可见状态同源；usage/trace 展示条件与管理员 trace 链接（普通用户纯文本 trace id）语义不变。
- 会话侧栏：展开态自上而下为 折叠按钮 → 全宽”开启新对话” → 会话历史；**置顶分组（Pinned）在最前，其后 Today/Yesterday/Earlier 时间分组**；每项显示 title（无 title 显示「未命名」）+ 置顶图钉 + 更新时间；悬停/聚焦显示 ⋯ 菜单 = 重命名 / 置顶(取消置顶) / 删除。可收为 56px 窄栏并持久化（localStorage）。
- 移动布局：单列全高页面，会话导航收进抽屉（Esc 关闭），顶部标题与底部输入区保持可达。
- 图标: `<Icon className=”text-fg-muted w-4 h-4” />`

**尺寸规范**
- 页面高度：`calc(100dvh - var(--header-h))`，外壳与主列不滚动，仅对话正文区域纵向滚动。
- 输入区自动增高：单行起步，随内容长高，约 8 行（208px）封顶转内部滚动。
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- empty：居中欢迎（图标 + 标题 + 描述）+ 推荐向建议 chips（药丸形态，点击直接发送）。
- thinking（流式）：思考折叠区展开跟随 think_delta；完成后自动折叠为「已深度思考」行。
- streaming：正文逐字增量渲染，显示停止按钮；`aria-live=”polite”` 按完整短句/节流批次播报，不能逐 token 打断读屏。
- tool-running：工具步骤区展开跟随新增步骤；只展示用户向短文案、参数摘要、命中数与耗时（≥1s），不得展示原始参数 JSON 或 chain-of-thought。
- grounded-success：回答下方展示引用列表；站内事实回答至少一个有效引用；行内 [n] 角标可点击锚定；done 事件携带 `follow_ups` 时引用列表下方渲染推荐追问药丸（`Component: AgentFollowUpChips`，SP-15 B #435：仅 grounded 轮、点击填入 composer 不自动发送、v1 不落库历史回放不渲染）。
- no-evidence：done 终态裁决撤下已流出正文，显示「未找到足够依据」和普通关键词搜索 CTA，不伪造回答。
- degraded：Provider 不可用但搜索可用时，撤下模型总结，显示降级说明和关键词回退结果。
- stopped：保留已收到的内容（含思考块）并显示「已停止生成」；允许重新发送。
- error：显示稳定的本地化错误与重试；保留用户输入和上一份成功回答；429 用专属文案且窗口内隐藏重试。
- moderation-blocked（A-05 历史回放）：被标记回答不回传原文，渲染占位提示卡。
- disabled：请求中仅禁用会产生冲突的动作，停止和关闭仍可用。

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行；701px 为侧栏常驻/抽屉分界。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量；代码块高亮 token 配色随 `.dark` 覆盖（globals.css hljs 段）。

**关键交互**
- Enter 发送，Shift+Enter 换行；流式时发送按钮切换为停止。
- **行内引用锚定（A-06 + FT-5 #697）**：正文句末 `[1][2]` 角标按**轮内全局编号**命中引用（跨多次检索累计、复验剔除不压缩；编号键控 `#agent-citation-{number}`）渲染为**标题小卡**——编号 + 引用标题截断（约 10 字，accent-subtle 底）的可点击按钮（`markdown.citationJump` a11y 名带编号）；桌面（hover:hover）悬停约 200ms 弹浮窗（完整标题 + 简介节选 + `markdown.citationView` 查看提示；Esc/移开关闭、滚动跟随、视口钳制），触屏不弹浮窗点按直跳；点击直接打开共享 `ContentDetailOverlay`（IP 引用直接进 `/ip/[id]` 详情页），2026-09-06 实测修复后的直开契约不变。编号未命中（越界/被剔）渲染为纯文本 sup 兜底；无引用轮不渲染角标。纯展示层映射，编号对齐由服务端（工具输出 cite 标注 + 编号集合剥离）保证。
- 引用必须是站内有效 `id/title/zone` 形成的可聚焦 Agent 引用卡片；点击后打开共享 `ContentDetailOverlay`，无效引用只显示不可点击 fallback 或直接丢弃；详情浮层关闭后恢复原会话滚动位置并把焦点返回引用卡片。
- **参考来源侧栏（FT-4 #696，2026-09-28；#751 修订 2026-10-01）**：回答底部「N 条参考来源」入口按钮 toggle 右侧「参考来源」面板（`AgentCitationsSidebar`）——桌面（≥768px）为对话区右缘固定宽 `min(440px,38vw)` 侧栏（最大 440px、窄桌面按 38vw 收窄；顶栏下方起高，flex 推挤对话区左移，消息列 max-w-3xl 与文本宽度不变；双通道关闭 = 再点来源按钮 / 侧栏 X）；移动（<768px）为底部抽屉（`inset-x-0` 全宽，把手拖拽过半 / 快滑 / 内容滚动到顶后继续下拉三路关闭，手写 pointer events 不引依赖）。面板内容 = 最近一次点击来源的那条回答的引用卡（复用 AgentCitationCard）；原内联折叠列表（#399 FOLD_THRESHOLD）退役。**无横向溢出约束（#751）**：桌面/移动两分支内容区仅纵向滚动（`overflow-x-hidden` 仅兜底）；列表 `grid-cols-1` + `li min-w-0` + 卡片 `min-w-0` + 标题行「序号定宽 + 标题 `min-w-0 flex-1 truncate` + 单徽标 `ml-auto shrink-0`」构成完整收缩链；IP 双徽标（含英文长分类）独立元信息行可换行；摘录 `break-words` 限两行；标题完整可达名称保留在 `aria-label`。
- **IP 引用卡（SP-19 G2-1，Q16/Q5）**：`zone='ip'` 引用卡 = 标题（truncate）+ 独立元信息行「IP」徽标 + 分类徽标（`ipCategory.*` 11 类词表，可换行）+ 简介摘录，无统计字段；与内容卡混排同一「参考来源」面板。点击与行内 `[n]` 角标均不走 `ContentDetailOverlay`，直接 `router.push('/ip/[id]')` 落 IP 详情页。
- **消息操作（A-06）**：最后一条 assistant 消息悬停/聚焦显示操作行 = 复制（clipboard + toast）/ 重新生成（保留用户消息、撤下本轮 think/answer 行重发同一 query）；流式中 = 停止（composer 内切换）。
- **侧边栏 ⋯ 菜单（A-06）**：重命名 = 内联输入（Enter 提交 PATCH title / Esc 取消，≤50 rune）；置顶切换 PATCH pinned（列表置顶分组重排）；删除 = ConfirmModal + owner-scoped `DELETE /api/v1/agent/conversations/:id`，取消不发请求。头部不再放置删除按钮（反冗余）。
- “开始新对话”不删除旧会话且无需确认。删除不会同时删除服务器脱敏 trace、审计或聚合用量记录。
- 会话标题：active 会话显示 title（无 title 显示「未命名 #id」）；自动标题由服务端首轮后异步生成。
- 仅当用户停留在消息底部附近时自动跟随流式内容；用户向上阅读后停止抢滚动，并显示可聚焦的“跳到最新”按钮。
- 焦点反馈遵循设计系统「焦点反馈分级」三层框架（FT-1 立档、#720 修订）：自明态控件软化聚焦（仅边框加深）；键盘 focus-visible 一律 1px 细描边；选中态只留筛选/状态类（参考来源按钮等激活用背景微变）；动画遵守 `prefers-reduced-motion`，流式文本本身不使用逐 token 位移动画。
- 代码块：rehype-highlight 高亮 + 悬停复制按钮（markdown.copyCode）；外链（http/https 绝对地址）`target=_blank rel=noopener noreferrer`，站内相对链接原样。
- Esc 只关闭当前打开的内容详情浮层或会话抽屉，不离开 Agent 工作台。

**可访问性与响应式**
- PC：全页双栏工作区；会话栏可收起，主对话列保持可读行宽，引用卡片不挤压消息正文。
- 移动：占满安全区内可用宽高，顶部固定标题/会话入口，底部固定输入区。
- 所有按钮触控目标不少于 44px；引用关系不能只靠颜色表达（角标带数字、卡片带序号）。
- 对话列表使用语义列表；流式内容不在每个 token 到达时抢焦点。
- 在 320/375/414/768/1024/1440px 检查无横向溢出；长标题、URL 和错误码必须可换行或截断且保留可访问名称。

**会话全文搜索（后续产品化，当前未实现）**
- 跨会话全文搜索属范围外（SP-13 明确延后）；侧栏当前不提供搜索触发框。owner-scoped 会话搜索 API 由后续计划提供后按 A1.6 契约接线。

**i18n key namespace**
- `agent.chat.*`、`agent.workspace.*`（侧栏/菜单/复制/删除确认等）、`agent.thinking.*`、`agent.tools.*`、`agent.citations.*`、`agent.noEvidence.*`、`agent.degraded.*`、`agent.errors.*`、`agent.a11y.*`、`markdown.copyCode`/`markdown.citationJump`（共享 markdown 渲染器命名空间）。zh/en 双语同步。

**Playwright 截图检查点**
- `screenshots/web-agent-grounded-desktop.png`
- `screenshots/web-agent-citations-mobile.png`
- `screenshots/web-agent-citation-overlay-desktop.png`
- `screenshots/web-agent-no-evidence.png`
- `screenshots/web-agent-degraded-search.png`
- A-06 追加：`screenshots/a06-thinking-desktop.png`、`screenshots/a06-sidebar-menu.png`、`screenshots/a06-citation-anchor.png`、`screenshots/a06-dark-desktop.png`、`screenshots/a06-narrow-mobile.png`

## Component: UploadAssistPanel

**Key Constraints**
- 必须读取 config.yaml 的文件大小限制（视频≤300MB, 图片≤20MB, 文本≤10MB等）。
- 破坏性操作（如放弃上传或退出）需弹 ConfirmModal。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface UploadAssistResult {
  suggestedTitle?: string;
  suggestedDescription?: string;
  suggestedTags?: string[];
  suggestedCategory?: string;
}

interface AgentUploadAssistPanelProps {
  uploadedFiles: string[];
  contentId?: number;
  title?: string;
  description?: string;
  contentType?: string;
  className?: string;
  onFill?: (result: UploadAssistResult) => void;
  applyDisabled?: boolean;
  applyDisabledReason?: string;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: ComplianceCheckBadge

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface ComplianceResult {
  riskLevel: 'safe' | 'warning' | 'violation';
  reason?: string;
  suggestions?: string[];
  details?: Record<string, unknown>;
}

interface AgentComplianceCheckBadgeProps {
  contentId?: number;
  title?: string;
  description?: string;
  contentType?: string;
  className?: string;
  onResult?: (result: ComplianceResult) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: UsageGuidePanel

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface UsageGuidePanelProps {
  contentId: number;
  className?: string;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: GlobalSearchInput

**Key Constraints**
- 搜索输入本体始终提供关键词搜索、建议、历史和热搜，不显示 Agent 模式切换或 Agent 专属状态。
- 自然语言问答和受控协助通过顶部导航进入 `/agent`；不得在搜索框内复刻 Agent 工作台。
- 现有 `SearchAgentInput.tsx` 是待迁移的旧实现名；实现任务可重命名为 `GlobalSearchInput.tsx`。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface GlobalSearchInputProps {
  className?: string;
  value: string;
  onValueChange: (value: string) => void;
  onSubmit: (query: string) => void;
  onCancel?: () => void;
  isLoading?: boolean;
  disabled?: boolean;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- keyword：默认可靠模式，调用普通搜索。
- loading：输入保留，按钮显示进度并提供取消。
- error：局部错误 + 重试；不清空 query。
- disabled：保持原因说明，不能只降低透明度。

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- Enter 提交关键词搜索；Esc 关闭建议或取消当前建议请求。
- 搜索建议和热搜均进入普通搜索结果页；不得把查询静默转交 Agent Provider。
- 输入框具有可见 label 或等价可访问名称；提交、取消均有可见 focus ring，状态不能只靠颜色表达。

**i18n key namespace**
- `search.input.*`、`search.suggestions.*`、`search.history.*`、`search.a11y.*`。

## Component: FollowButton 关注按钮（#415 O1b 恒宽规范，2026-09-07 裁决定稿）

> 覆盖文件：`frontend/components/social/FollowButton.tsx`。
> **裁决更替记载（2026-09-07 SP-14 O1b，用户确认）**：本节取代 #64 决策 20 / 审计问题 10 的「已关注 = 克制 outline 态」旧契约——实测已关注 outline 底色与页面画布同值、辨识度不足，且按钮宽度随状态/悬停跳变。

**Key Constraints**
- **宽度恒定**：以最长状态文案「取消关注」（en: Unfollow）为常驻隐藏占位（grid 同格叠放），未关注/已关注/悬停取消关注三态与任意位置宽度不变；禁止外部 `min-w-[...]` 补丁。
- **底色一致**：已关注与未关注同为 primary 实底（`variant="default"`），不得按状态翻转 outline；勾号与加号图标一律移除（纯文字，视觉与宽度恒定）。
- **悬停已关注**：文案变「取消关注」+ destructive 红色边框与文字（`hover:border-destructive! hover:text-destructive!`，focus-visible 同理），宽度不变。
- 未登录点击跳转 `/login`；信誉/封禁禁用态沿用 AuthContext capabilities（`can_interact`）与 denial title 提示；busy 期间禁用。
- 可选 `onFollowed?: () => void`：关注成功后回调（提案页一键关注原地解锁投票权等）。

**Props 接口**
```ts
interface FollowButtonProps {
  targetType: "user" | "ip";
  targetId: number;
  initialFollowing?: boolean;
  className?: string;
  onFollowed?: () => void;   // 关注成功回调（#415 新增）
}
```

**视觉结构**
- 恒宽占位：`<span className="grid justify-items-center">` 内三格同位叠放——常驻 `invisible` 的「取消关注」占位 + 当前态文案（已关注时再叠 hover 态「取消关注」，`group-hover:hidden/inline` 切换）。
- 可访问名称（SP-26 A-7，#780）：按钮按态设 `aria-label`（关注 / 取消关注，定态覆盖子树计算，invisible 占位 span 双排除不进 accname）+ `aria-pressed={isFollowing}`（toggle 语义）；不得以清理 invisible 占位的方式破坏宽度恒定。
- 未关注态：primary 实底 + 「关注」；已关注态：primary 实底 + 「已关注」（hover → 「取消关注」+ 红边红字）。
- 尺寸沿用 Button `size="sm"`；圆形胶囊变体（侧栏创作者卡片）由接入方传 `rounded-full` 类。

**接入位（四处交互位 + 两处收敛，全部同一组件/同一视觉）**
- IP 详情身份区（IPHubClient，原 `min-w-[104px]` 过宽补丁已移除）/ 内容浮层作者侧栏 + 浮层竖屏作者行（ContentDetailOverlayLayer 两处）/ 用户主页（UserProfileClient）。
- 内容侧栏静态兜底拷贝（ContentSidebar，SSR 无交互场景）与提案页一键关注引导（IPProposalsTab FollowHint，经 `onFollowed` 解锁）已收敛为同一视觉/同一组件。

**状态变体**
- default（未关注/已关注）：primary 实底；hover 微反馈沿用 Button 默认。
- hover/focus-visible（已关注）：destructive 边框与文字 + 文案切换。
- disabled：busy/interactionBlocked；title = denial 原因的可读文案。

## Component: NotificationDropdown 顶栏通知下拉（SP-18 #509 分类直达菜单）

**Key Constraints**
- B 站式分类直达菜单（参考图 4）：职责收敛为导航——图标 + 文案 + 未读徽标（七通知分类 + 私信占位）+ 底部通栏「查看全部 → /messages」；**不再展示最近通知条目**（行为变更，spec 默认接受）。
- 面板 `shadow-md` + 8px 圆角（rounded-lg）为本节明确 elevation（SP-18 #509 §4.3，覆盖全局扁平默认）。
- 徽标数据复用 AuthContext unread-count 拉取节奏（进入页面/展开时刷新），不新增轮询。

**Props/内部状态**
```ts
// 无外部 props；数据 = useAuth().unreadCounts
// 状态：open、focusIndex（键盘菜单项游标）、开/关防抖计时器
```

**视觉结构**
- 面板宽 288px（w-72），紧贴 Header 下缘与铃铛右对齐（absolute right-0 top-full mt-1）。
- 头行 = 「消息通知」标题（border-b）；菜单区 `role="menu"`，每项 = 频道图标 16px + 文案 14px + 未读 pill（`bg-accent-emphasis text-white`，0 不渲染，>99 显示 99+）；底部通栏 = 「查看全部 →」accent 文字按钮（border-t）。
- 与 `MessageCategoryNav` 共用频道定义与图标（components/messages/MessageCategoryNav.tsx 的 MESSAGE_CHANNELS/DM_CHANNEL）。

**状态变体**
- default：分类菜单；触屏点击切换开合（遮罩层仅移动端渲染）。
- hover：进入触发器/面板 150ms 展开，移出 250ms 收起（移入面板取消收起计时）。
- keyboard：按钮 focus + Enter/↓ 展开；↑↓ 在菜单项与触发器间移动（focus 高亮 bg-canvas-subtle）；Enter 选中跳 `/messages?channel=<c>`；Esc 收起并归还焦点。
- badge：各频道 unread_counts；顶栏总徽标 = total（destructive 底，>99 显示 99+）。

**响应式行为**
- 移动：点击切换（hover 不可用）；面板宽 `min(20rem, calc(100vw-2rem))` 语义。

**关键交互**
- 菜单项 = 真链接 `<a>`（可 tab、中键新开），点击 preventDefault 走 router.push 并收起。
- 「查看全部」→ `/messages`（默认 all 分类）。

## Component: MessageCategoryNav 消息分类导航（SP-18 #509）

**Key Constraints**
- 消息中心左栏（B 站式）：通知七分类（全部/回复我的/收到的赞/关注/PR/系统消息/广播）+ 分隔线 + 私信；每项 = 频道图标 + 文案 + 未读 pill 徽标。
- 选中态 = `bg-canvas-subtle` 圆角块（8px）+ `text-accent-emphasis` + 图标着色——与背景明确区分（本组件即「融入背景」痛点的解面）。
- 频道定义与图标单一来源：`MESSAGE_CHANNELS` / `DM_CHANNEL`（顶栏下拉共用）。

**Props 接口**
```ts
interface MessageCategoryNavProps {
  active: MessageChannel;                 // 'all'|'reply'|'like'|'follow'|'pr'|'system'|'broadcast'|'dm'
  unreadCounts: UnreadCounts;             // 通知各频道（含 total）
  dmUnread: number;                       // 私信会话未读聚合（页面上抛）
  onSelect: (channel: MessageChannel) => void;
  orientation?: 'vertical' | 'horizontal'; // 桌面侧栏 / 移动水平 chips
}
```

**视觉结构/状态**
- 垂直形态：`flex flex-col gap-1`，项 `px-3 py-2 rounded-lg text-sm`；水平形态：`flex-row overflow-x-auto` + compact 间距。
- 未读 pill：`bg-accent-emphasis text-white h-5 min-w-5 rounded-full text-[10px]`，ml-auto，>99 显示 99+；0 不渲染。
- 当前项 `aria-current="page"`；全部项键盘可聚焦（focus ring）。

## Component: NotificationDetailItem 通知详情条目（SP-18 #509 §4.1）

**Key Constraints**
- B 站式三行结构：触发者（UserHoverCard 头像 32px + 用户名，#505 吸收）+ 动作词 + 相对时间 / 动作载荷摘录（安全 Markdown）/ 原内容引用块（target_summary：kind 徽标 + 标题，点击跳原内容）/ 分类操作行。
- 未读 = 左侧 3px accent 竖条 + `bg-accent-subtle/40` + 用户名/标题 semibold；已读手动（hover「标记已读」，§5.3）。
- 系统/广播 = 图标圆（Info/Megaphone + 灰底）非头像；正文最多 3 行安全 Markdown。

**分类操作行（§4.1 表）**
- 回复我的：回复 / 查看对话 → 原内容评论锚点（kind=content 带 `?comments_focus=1#comments` 聚焦输入框，Q2 裁决 A；kind=discussion 落 IP Hub 讨论浮层）。
- 收到的赞：查看作品（target url）；关注：关注 TA（真 FollowButton）；PR：查看 PR（/studio/pr-requests）。
- 相对时间：Intl.RelativeTimeFormat（分钟/小时/天，≥30 天回退日期）。

**数据形状（后端装饰，响应只增不改）**
```ts
interface DecoratedNotification {
  /* …原 Notification 字段原样… */
  sender?: { id: number; username: string; avatar_url: string; bio?: string } | null;
  target_summary?: { kind: string; title?: string; url?: string; zone?: string } | null;
}
```
- **深链 zone 分流（#786）**：`target_summary.url` 由后端 decorate 层按 `content_items.zone` 分流——original → `/original/{id}`（`/content/{id}` 对 zone=original 有意 notFound）、fanwork → `/content/{id}`；`zone` 字段同步透出，前端兜底路径也须经 `lib/content.ts getContentHref` 分流（kind=content 与 comment 同规则，comment 通知 target 即所属内容）。

**状态变体**
- unread/read 如上；sender 缺失（装饰查询无此用户）= 头像占位圆 + 退化首行标题；target_summary 缺失 = 无引用块无操作行跳转。

**暗色模式适配**
- 全局切换暗色类后自动映射 token 变量。

## Component: ConversationList

**Key Constraints**
- 用于 `/messages` 私信 Tab 的会话列表；数据来源为 `GET /api/v1/messages`，不得再调用旧 `/api/v1/conversations`。
- 遵守扁平 1px divider 设计；头像、未读数、最后消息摘要必须有稳定尺寸，避免 unread 状态导致布局跳动。
- typed message 只显示安全摘要，不在会话列表展开 `CollabInviteCard`。

**Props 接口**
```ts
interface ConversationParticipant {
  id: number;
  username: string;
  avatar_url?: string;
}

interface ConversationSummary {
  id: number;
  participants: ConversationParticipant[];
  last_message?: {
    id: number;
    text?: string;
    body?: string;
    msg_type?: 'text' | 'collab_invite';
    created_at: string;
    sender_id: number;
  };
  unread_count: number;
  updated_at: string;
}

interface ConversationListProps {
  className?: string;
  conversations: ConversationSummary[];
  selectedConversationId?: number;
  isLoading?: boolean;
  error?: string;
  onSelect: (conversation: ConversationSummary) => void;
  onRetry?: () => void;
}
```

**视觉结构**
- 外层为纵向列表，`divide-y divide-border-default`。
- 每项：Avatar 固定 40px，中央用户名/最后消息/时间，右侧 unread badge。
- 多 participant 时显示第一个对方用户名；MVP 只支持 1:1，会话为空 participant 时显示安全 fallback。
- `msg_type='collab_invite'` 摘要使用 localized `messages.conversations.collabInviteSummary`。

**尺寸规范**
- 列表项最小高度 `64px`，`px-3 py-3`。
- Avatar `w-10 h-10`，unread badge 最小 `min-w-5 h-5`。
- 最后消息摘要 `line-clamp-1`，不得撑宽左栏。

**状态变体**
- default: 会话按 `updated_at` 倒序。
- selected: 当前会话使用 `bg-canvas-subtle` 和左侧 accent marker。
- unread: unread badge 显示数量，超过 99 显示 `99+`。
- loading: skeleton 会话 x6。
- empty: localized EmptyState，可引导从用户主页/内容页发起私信。
- error: 局部错误 + retry button。

**响应式行为**
- PC/平板：在左栏固定宽度内渲染。
- 移动：点击会话进入 `ChatWindow` 单栏详情，列表隐藏；返回按钮由父页面或 ChatWindow header 提供。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击/Enter/Space 选择会话；不得用 hover-only 控件承载核心操作。
- `onSelect` 收到完整 conversation summary，`ChatWindow` 通过 participants 推导 recipient_id。
- 所有可见文案走 `messages.conversations.*`。

## Component: ChatWindow

**Key Constraints**
- 用于 `/messages` 私信详情；读取 `GET /api/v1/messages/:id`，发送 `POST /api/v1/messages`。
- 正常 text message 渲染为消息气泡；`msg_type='collab_invite'` 渲染 `CollabInviteCard`；未知 typed message 显示安全 fallback。
- 输入框固定在窗口底部，但不得遮挡消息列表；移动端使用正常文档流或 sticky 区域。
- 不渲染原始 metadata；只把经过 normalizer 验证的邀请字段传给子组件。

**Props 接口**
```ts
interface ChatMessage {
  id: number;
  sender_id: number;
  text?: string;
  body?: string;
  msg_type?: 'text' | 'collab_invite';
  metadata?: {
    invite_id?: number;
    content_id?: number;
    content_title?: string;
    /* #793：读侧装饰字段——后端按数据库当前 zone 恒发（目标可解析时），
       旧响应/装饰失败缺键时前端回退 getContentHref 镜像。 */
    content_zone?: string;
    content_url?: string;
    inviter_id?: number;
    inviter_username?: string;
  };
  created_at: string;
}

interface ChatWindowProps {
  className?: string;
  conversation: ConversationSummary;
  messages: ChatMessage[];
  currentUserId: number;
  isLoading?: boolean;
  isSending?: boolean;
  error?: string;
  onSend: (payload: { recipient_id: number; text: string }) => Promise<void> | void;
  onBack?: () => void;
  onRetry?: () => void;
}
```

**视觉结构**
- 外层为 `flex flex-col min-h-0 border border-border-default rounded-md bg-canvas-default`。
- Header：对方头像/用户名，移动端可显示返回 icon button。
- 消息列表：`flex-1 overflow-y-auto px-4 py-3 space-y-3`，`aria-live="polite"`。
- 本人 text 气泡靠右，使用 primary/accent subtle；对方 text 气泡靠左，使用 canvas-subtle。
- 输入区：`border-t border-border-default p-3`，textarea/input + send icon button。

**尺寸规范**
- PC 消息气泡最大宽度 `min(70%, 620px)`；移动端最大宽度 `86%`。
- 输入框最小高度 44px；发送按钮触控目标 44px。
- 邀请卡片宽度跟随消息列，不超过 text 气泡最大宽度。

**状态变体**
- default: 渲染已有 messages，初次进入滚动到底部。
- loading: header skeleton + 消息气泡 skeleton x6，输入区 disabled。
- empty: 显示 localized 空对话提示，输入区仍可用。
- sending: 发送按钮 disabled 并显示 spinner；输入内容保留直到请求成功。
- error: 局部重试按钮；发送失败用 Toast，不抢焦点。
- cold-start-error: 后端返回 `DM_REPLY_REQUIRED` 时显示 localized Toast，不清空输入。
- typed-unknown: 显示 `messages.chat.unsupportedMessage`，不显示 metadata。

**响应式行为**
- PC/平板：填满右栏高度，`min-width: 0`，长文本换行。
- 移动：单栏全宽，header 返回按钮可见；输入区不遮挡系统导航。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- Enter 发送、Shift+Enter 换行；空白内容禁用发送。
- 发送 payload 使用 `{ recipient_id, text }`，recipient 从当前会话 participant 中排除 currentUserId 后得到。
- 新消息到达时，如果用户接近底部则自动滚到底；用户正在查看旧消息时不强制跳动。
- 所有可见文案走 `messages.chat.*`、`messages.error.*`、`messages.a11y.*`。

## Component: CollabInviteCard 联合创作邀请卡片

**Key Constraints**
- 仅在 `ChatWindow` 渲染 `message.msg_type === "collab_invite"` 时使用；普通 text message 继续使用消息气泡。
- 必须清楚区分 `pending`、`accepted`、`declined`、`expired`，但不得设计成广告横幅或高饱和 CTA。
- 邀请最终状态以后端 invite DTO 为准，前端本地状态只做乐观/即时更新。

**目标与放置**
- 目标：让被邀请者在私信里理解邀请来源、关联内容，并接受或拒绝联合创作。
- 放置：`frontend/components/social/CollabInviteCard.tsx`，嵌入 `ChatWindow` 消息流；`ConversationList` 只显示简短摘要，不展开卡片。
- 与 `CollabUserPicker` 关系：Picker 负责发送邀请，InviteCard 负责接收方响应。

**Props 接口**
```ts
interface CollabInviteCardProps {
  invite: {
    id: number;
    status: 'pending' | 'accepted' | 'declined' | 'expired';
    contentId: number;
    contentTitle: string;
    /* #793：后端消息读侧按数据库当前 zone 装饰 metadata.content_url /
       content_zone——url 为导航真源，缺省（旧响应/装饰失败）回退 zone 镜像
       （getContentHref，再缺省 /content/）。 */
    zone?: string;
    url?: string;
    inviterUsername: string;
  };
  isCurrentUserInvitee: boolean;
  onAccept: (inviteId: number) => Promise<void>;
  onDecline: (inviteId: number) => Promise<void>;
}
```

**布局规范**
- PC (>1100px)：卡片最大宽度 `420px`，位于消息列内，与对方消息左对齐；`border border-border-default rounded-lg bg-canvas-default p-4`。
- 平板 (701-1100px)：最大宽度 `min(420px, 80%)`，按钮保持一行。
- 移动 (<=700px)：宽度 `100%`，按钮可两列或纵向；每个按钮高度至少 44px。
- 内容结构：小号类型行 -> 邀请描述 -> 内容标题链接/摘要 -> 状态说明 -> 操作区。
- 状态标识使用低饱和 TagBadge 语义：pending blue、accepted green、declined rose/neutral、expired muted；必须配合文本。

**状态变体**
- pending：接收方看到接受/拒绝按钮；非接收方只看到等待状态。
- accepted：只读成功状态，按钮隐藏；可显示内容链接。
- declined：只读拒绝状态，按钮隐藏。
- expired：灰色只读状态，按钮隐藏，整体 `bg-canvas-subtle` 但文字仍可读。
- loading：点击接受/拒绝后，仅对应按钮显示 Spinner，另一按钮 disabled。
- error：响应失败时卡片内显示短错误 + Toast；卡片状态回到操作前。
- disabled：用户不是 invitee、状态非 pending、请求中或账号受限时操作 disabled。
- empty/invalid：metadata 缺少 invite_id/content_id/content_title 时不渲染操作卡，回退为安全文本消息摘要。

**核心交互与焦点顺序**
- 焦点顺序：内容链接 -> 接受按钮 -> 拒绝按钮；非 pending 状态只有内容链接可聚焦。
- 接受：调用 `/api/v1/collab-invites/:id/accept`，成功后状态变为 returned invite.status。
- 拒绝：调用 `/api/v1/collab-invites/:id/decline`，成功后状态变为 returned invite.status。
- 不在卡片内放二次确认；接受/拒绝是可明确理解的小范围操作。
- 键盘：Enter/Space 触发按钮；焦点环必须在消息流中可见。

**可访问性**
- 状态文本与背景对比度不低于 4.5:1；不能只靠 TagBadge 颜色表达状态。
- 操作按钮触控目标不小于 44px。
- 接受/拒绝按钮 `aria-label` 包含内容标题；loading 时设置 `aria-busy="true"`。
- 卡片容器可使用 `role="group"` 和 `aria-labelledby` 指向邀请标题。

**i18n key namespace**
- 建议 namespace：`collabInviteCard.*`。
- 覆盖：`collabInviteCard.status.*`、`collabInviteCard.actions.*`、`collabInviteCard.errors.*`、`collabInviteCard.summary.*`、`collabInviteCard.a11y.*`。
- 不硬编码 pending/accepted/declined/expired 的可见文案。

**与现有组件关系**
- `ChatWindow` 根据 msg_type 分支渲染本组件；消息列表布局、滚动和输入框仍归 ChatWindow 管理。
- `ConversationList` 对 typed message 只显示 i18n 摘要和状态，不嵌入完整卡片。
- 接受后 contributor 状态由后端写入；`ContentDetail` 后续可显示贡献者，但本卡不直接修改内容详情状态。

**Playwright 截图检查点**
- `screenshots/community-collab-invite-pending.png`：pending 卡片含接受/拒绝，视觉不像广告横幅。
- `screenshots/community-collab-invite-states.png`：accepted、declined、expired 三种只读状态可区分。
- `screenshots/community-collab-invite-mobile.png`：移动端按钮 44px，文本不溢出。
- 交互检查：接受成功、拒绝成功、过期不可操作、API 失败回退、普通消息不受影响。

## Component: CourseCard

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface CourseCardProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: CourseContent

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface CourseContentProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: ReputationDetail

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface ReputationDetailProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: DiscussionCard（已移除，#494）

- 组件已删除：`frontend/components/social/DiscussionCard.tsx` 及其唯一消费方 `DiscussionBoard.tsx` 为 #290 枢纽重构后的未挂载死代码（全库仅单测引用；viewAll/帖卡链接依赖 next.config 301 收敛），#494 随门语义移植到 IPDiscussionsTab 一并移除。讨论区列表/卡片的规范形态 = `Page: /ip/[ipId]` 的 discussions tab；本节仅作历史索引，不再是实现依据。

## Component: ReplyList

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。
- 回帖作者 = UserHoverCard 触发器（#494）：20px 头像（avatar_url 真图/首字母兜底）+ 昵称链接 /user/:id；两级嵌套缩进展示。

**Props 接口**
```ts
interface ReplyListProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: VerdictDetail

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface VerdictDetailProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: LLMConfigTable

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface LLMConfigTableProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: LLMConfigModal

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface LLMConfigModalProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: ActiveConfigCard

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface ActiveConfigCardProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: UserProfileCard

**Key Constraints**
- ContentCard 上的「一键部署」按钮：`agent_enabled=true && content_type IN ('mod','prompt')` 才显示。
- 支持渲染 SWR 或 SSR，并提供加载骨架 Skeleton 动画。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface UserProfileCardProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: FollowerListModal

**Key Constraints**
- FollowButton 未登录时：点击跳转 `/login`，不显示已关注状态。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface FollowerListModalProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: CreatorSupportPanel

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface CreatorSupportPanelProps {
  className?: string;
  data?: any;
  isLoading?: boolean;
  disabled?: boolean;
  onAction?: (payload: any) => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 内部布局: 依据业务包含 Flex 纵向/横向排列，以及 `gap-3` 分隔。
- 图标: `<Icon className="text-fg-muted w-4 h-4" />`

**尺寸规范**
- 默认尺寸: height 自适应，padding 16px (p-4)
- 字号: `text-sm` (14px) 主要信息，`text-xs` 辅助说明
- 间距: 元素间隙 8px (`gap-2`) 或 12px (`gap-3`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: `hover:bg-canvas-subtle` 并伴随图标颜色变深
- active: `active:bg-canvas-subtle scale-95`
- focus: `focus:outline-none focus:ring-2 focus:ring-accent-emphasis`
- disabled: `opacity-50 cursor-not-allowed` 禁用事件
- loading: 内部嵌 `Spinner` 并替换默认图标文本
- empty/error: 显示红色边框 `border-border-destructive` 或局部 EmptyState

**响应式行为**
- 内部采用 Flex/Grid wrap，小屏下 `flex-col`，大屏下排成一行。

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 点击行为触发传入的回调 `onAction` 或 Link 路由跳转。
- 键盘行为：支持 Tab 索引切换，Enter 选中，Esc 取消浮层。

## Component: StudioSidebar

**Key Constraints**
- 创作者工作室的可折叠侧边栏，必须在 `/studio/*` 布局中使用。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 展开宽度 228px (`w-[228px]`)，收起宽度 48px (`w-12`)，过渡动画 `transition-all duration-200`。
- 收起态：仅显示图标，hover 图标时在右侧弹出 tooltip（`absolute left-full ml-2`，延迟 300ms）。
**Props 接口**
```ts
interface StudioSidebarProps {
  className?: string;
  collapsed: boolean;
  onToggle: () => void;
  currentPath: string;
  sections: SidebarSection[];
}

interface SidebarSection {
  id: string;
  title: string;
  items: SidebarItem[];
}

interface SidebarItem {
  key: string;
  icon: React.ReactNode;
  label: string;
  href: string;
  badge?: number;
}
```

**视觉结构**
- 外层容器: `<aside className="h-full flex flex-col bg-canvas-subtle border-r border-border transition-all duration-200" style={{ width: collapsed ? 48 : 228 }}>`
- 顶部分组区：Logo/标题 + 折叠切换按钮（`→` / `←` 箭头图标）
- 中间导航区：按 section 分组渲染
  - 展开态：分组标题 (`text-xs text-fg-muted uppercase tracking-wider px-3 pt-4 pb-1`) + 项列表
  - 收起态：仅图标，分组间 `border-t border-border my-2` 分隔
- 每个导航项：
  - 展开态：`h-10 px-3 flex items-center gap-3 rounded-md`（图标 20px + 文字 `text-sm` + 可选未读 Badge）
  - 收起态：`h-12 flex items-center justify-center relative group`（仅图标居中 + hover tooltip）
  - 选中态：`bg-accent-emphasis/10 text-accent-emphasis font-medium` + 左侧 3px accent 色竖线（`border-l-3 border-accent-emphasis`）
  - 未选中态：`text-fg-muted hover:bg-canvas-default hover:text-foreground`

**Tooltip 规范**（收起态 hover）
- 触发：`opacity-0 group-hover:opacity-100 transition delay-300`
- 定位：`absolute left-full ml-2 top-1/2 -translate-y-1/2`
- 样式：`bg-canvas-default border border-border rounded-md px-3 py-1.5 text-sm text-foreground whitespace-nowrap shadow-md z-50`

**状态变体**
- default: 默认展开态，当前路由对应项高亮选中。
- collapsed: 收起态，仅图标可见。
- hover: 未选中项 hover 背景变亮，收起态触发 tooltip。
- active: 选中项 accent 色左侧指示器。
- disabled: `opacity-50 cursor-not-allowed`（如收益数据 P1 占位，点击不跳转）。
**响应式行为**
- 移动 (≤700px): 侧边栏默认收起，点击展开为浮层覆盖主内容区（`absolute z-20 h-full`），点击主内容区自动收起。
- 平板+ (≥701px): 侧边栏固定，展开/收起按钮可见。
**关键交互**
- 折叠按钮点击 → `onToggle()` → 父组件更新 `collapsed` 状态，写入 `localStorage: studio_sidebar_collapsed`。
- 收起态图标 hover 300ms → tooltip 弹出，鼠标移出 → tooltip 消失。
- 键盘：`Tab` 在图标间移动，`Enter` 导航到目标路由。

## Component: ContentTypeGrid

**Key Constraints**
- 内容类型选择卡片网格，用于 `/studio/publish/*` 发布流程步骤 1。
- 卡片排列从 `config.yaml > publish.type_order_original` 或 `publish.type_order_fanwork` 读取（`applyTypeOrder` 重排，配置缺失/为空回退前端默认清单；清单即配置，配置里不存在的类型不展示）。
- 类型图标统一 lucide 线性体系（SP-26 A-9，#780；原 emoji 与全站视觉语言割裂），由两个发布页声明性映射传入组件引用：image=Image、video=Clapperboard、article=FileText、audio=Music、sheet_music=Music2、template=LayoutTemplate、mod=Puzzle、prompt=Bot、3d_print=Printer、other=Package。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
**Props 接口**
```ts
interface ContentTypeGridProps {
  types: ContentType[];
  selected?: string | null;
  onSelect: (type: string) => void;
}

interface ContentType {
  value: string;
  icon: LucideIcon;  // lucide 组件引用（非 emoji 字符串）
  label: string;
  description: string;
}
```

**视觉结构**
- 外层容器: `<div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">`
- 每张卡片: `<button className="flex flex-col items-center gap-3 rounded-lg border p-5 text-center transition-all duration-150 cursor-pointer select-none">`
  - 图标: `<type.icon className="h-8 w-8 text-primary" aria-hidden="true" />`（lucide 32px primary 线性图标）
  - 标题: `<div className="text-sm font-semibold text-foreground">`
  - 描述: `<div className="mt-1 text-xs text-muted-foreground">`

**状态变体**
- default: 卡片底 `bg-card` + 1px `border-border`，hover `border-accent/20` + `bg-accent-subtle/5`。
- selected: `border-accent-emphasis` + `bg-accent-subtle`。
- active（按压）: `bg-accent-subtle/10`。
**响应式行为**
- 移动（<640px）: 2 列（`grid-cols-2`）。
- sm（≥640px）: 3 列（`sm:grid-cols-3`）。
- lg（≥1024px）: 4 列（`lg:grid-cols-4`）。
**关键交互**
- 点击卡片 → `onSelect(type.value)` → 父组件切换到发布表单（步骤 2），zone + content_type 锁定。
- 键盘：原生 `<button>` 语义，`Tab` 在卡片间移动，`Enter`/`Space` 选中。
- 发布表单顶部提供「← 返回选择类型」按钮。

## Component: SourceContentPicker 来源内容选择器

**Key Constraints**
- Canonical 组件名为 `SourceContentPicker`；旧原创来源选择器和 fanwork 专用来源选择器命名应收敛为此组件的不同 `sourceKind` 配置。
- 仅用于 fanwork 发布/编辑流程；original zone 表单不得渲染此组件。
- 同一表单中 `source_original_id` 与 `source_fanwork_id` 互斥，选择一类来源必须清除另一类来源。

**目标与放置**
- 目标：让发布二创时可选择原创来源或二创来源，并支持 URL query 预填来源摘要。
- 放置：`PublishForm` 中 IP 选择器之后、标签/权限之前；如果同时存在 IP，来源仍可选但两个来源 ID 不可共存。
- 与 `SourceAttribution` 关系：本组件写入来源字段，`SourceAttribution` 在详情页只读展示。

**Props 接口**
```ts
interface SourceContentPickerProps {
  sourceKind: 'original' | 'fanwork';
  selected?: { id: number; title: string; zone: 'original' | 'fanwork' };
  disabled?: boolean;
  onSelect: (content?: { id: number; title: string; zone: 'original' | 'fanwork' }) => void;
}
```

**布局规范**
- PC (>1100px)：表单行内区域宽度跟随 PublishForm；搜索输入 + 结果 Popover，已选来源以紧凑 summary row 展示。
- 平板 (701-1100px)：输入和已选 summary 单列；Popover 宽度等于输入。
- 移动 (<=700px)：结果使用底部 Sheet 或全宽下拉，避免窄屏 Popover 溢出；已选 summary 保持 44px 高度。
- 结果项展示封面缩略图（可选）、标题、作者、zone badge，使用 1px border 或列表分隔线，不使用嵌套卡片。

**状态变体**
- default：输入可搜索，未选择时显示 placeholder 文案 key。
- loading：搜索中在输入右侧显示 Spinner，结果区域 skeleton x3。
- empty：无搜索结果显示局部 EmptyState。
- error：搜索失败显示内联错误和重试按钮；不清除已选来源。
- success：选择成功后 summary row 展示来源标题和清除按钮；清除按钮调用 `onSelect(undefined)`。
- disabled：PublishForm 提交中、zone 非 fanwork、用户无发布权限时输入和清除按钮 disabled。
- prefilled：URL query 带 `source_original_id` 或 `source_fanwork_id` 时先加载 summary；加载失败显示 unavailable 内联错误并允许清除。

**核心交互与焦点顺序**
- 焦点顺序：source kind label -> 搜索输入 -> 结果项 -> 已选 summary 清除按钮 -> 下一个表单字段。
- 输入 debounce 搜索；original 调用 original 内容搜索，fanwork 调用 fanwork 内容搜索；结果必须只包含 published 内容。
- 选择 original 后调用父级清除 fanwork；选择 fanwork 后清除 original；清除当前选择时调用 `onSelect(undefined)`。
- 键盘：输入聚焦后 `ArrowDown` 进入结果，`Enter` 选择，Esc 关闭结果层，清除按钮可 Tab 聚焦。

**可访问性**
- 输入有 `<label>` 和 `aria-describedby`，说明 fanwork 至少需要 IP 或来源之一。
- 结果列表使用 combobox/listbox 语义或等价 aria；当前高亮项用 `aria-activedescendant`。
- 所有结果项和清除按钮触控目标不小于 44px。
- 文本对比度不低于 4.5:1；错误提示不只靠红色，需有文本说明。

**i18n key namespace**
- 建议 namespace：`sourceContentPicker.*`。
- 覆盖：`sourceContentPicker.original.*`、`sourceContentPicker.fanwork.*`、`sourceContentPicker.search.*`、`sourceContentPicker.prefill.*`、`sourceContentPicker.error.*`、`sourceContentPicker.a11y.*`。
- 不硬编码“来源原创/来源二创/搜索/清除”等文案。

**与现有组件关系**
- 嵌入 `PublishForm`；不得单独提交内容，只通过父表单写入 `source_original_id` 或 `source_fanwork_id`。
- 与 `ContentTypeGrid` 无直接交互，ContentTypeGrid 只选择内容类型。
- 与 `RelatedFanworks` 的开始创作链接配合，支持 query 预填来源。

**Playwright 截图检查点**
- `screenshots/community-source-picker-desktop.png`：PublishForm 中 original/fanwork 来源选择、互斥清除。
- `screenshots/community-source-picker-mobile.png`：移动 Sheet 结果列表不溢出。
- 交互检查：IP-only 可提交、original-source 可提交、fanwork-source 可提交、无 IP/来源禁用提交、两个来源 ID 不会同时进入 payload。

## Component: CollabUserPicker 联合创作者选择器

**Key Constraints**
- 用于发布成功后发送联合创作邀请；不能把被选用户提前写入内容作者或 contributor 列表。
- 搜索结果只显示安全用户字段：id、username、avatar_url。
- 选择器不得绕过后端防骚扰链路；前端只做重复选择和基础可用性提示。

**目标与放置**
- 目标：让创作者在 `PublishForm` 中选择一个或多个待邀请用户，并在内容创建成功后逐个发送邀请。
- 放置：`PublishForm` 的主要内容字段之后、提交操作之前；source-linkage 字段之后再显示。
- 与 `ChatWindow`/`CollabInviteCard` 关系：本组件触发邀请发送，真正响应发生在私信卡片中。

**Props 接口**
```ts
interface CollabUserPickerProps {
  selectedUsers: Array<{ id: number; username: string; avatarUrl?: string }>;
  maxSelected: number;
  disabled?: boolean;
  onChange: (users: Array<{ id: number; username: string; avatarUrl?: string }>) => void;
}
```

`maxSelected` comes from public config `collaboration.max_invitees_per_publish`; show a localized limit message when reached. The backend remains authoritative and must reject over-limit requests even if the prop is stale or bypassed.

**布局规范**
- PC (>1100px)：表单内单列；已选用户以紧凑 chips 列表展示，搜索输入下方弹出结果 Popover。
- 平板 (701-1100px)：chips 自动换行，结果 Popover 等宽。
- 移动 (<=700px)：搜索结果使用全宽下拉或底部 Sheet；chips 每行可换行，移除按钮保持 44px 命中区。
- 不使用大头像墙；头像 24-32px，信息密度与 PublishForm 其他字段一致。

**状态变体**
- default：搜索输入可用，已选用户 chips 可移除。
- loading：搜索中显示 Spinner，结果 skeleton x3。
- empty：无结果显示局部 EmptyState。
- error：搜索失败显示内联错误 + 重试，不清空已选。
- success：发布后邀请发送成功可由父级 Toast 汇总；本组件不单独显示成功 banner。
- disabled：提交中、用户信誉不足、内容创建失败、发布权限不足时禁用搜索和移除。
- duplicate：重复用户不可添加，结果项显示 disabled 状态并说明已选择。

**核心交互与焦点顺序**
- 焦点顺序：字段 label -> 已选 chips 的移除按钮 -> 搜索输入 -> 结果项 -> 下一个表单字段。
- 输入 username 搜索；点击/Enter 选择；选择后输入清空并保持焦点。
- chips 移除按钮可键盘触发；本轮不实现 Backspace 删除最后一个 chip，避免新增未测试键盘路径。
- 发布成功后父级按 selectedUsers 逐个调用邀请 API；单个邀请失败只产生 warning toast，不回滚内容发布。

**可访问性**
- 输入使用 combobox/listbox 语义或等价 aria；结果项有 `aria-selected`。
- chips 移除按钮必须有 `aria-label`，包含用户名。
- 所有结果项、chips、移除按钮触控目标不小于 44px。
- 对比度不低于 4.5:1；duplicate/disabled 状态不只靠颜色。

**i18n key namespace**
- 建议 namespace：`collabUserPicker.*`。
- 覆盖：`collabUserPicker.label`、`collabUserPicker.search.*`、`collabUserPicker.selected.*`、`collabUserPicker.error.*`、`collabUserPicker.disabled.*`、`collabUserPicker.a11y.*`。
- 不硬编码“搜索用户/已选择/移除/邀请失败”等文案。

**与现有组件关系**
- 嵌入 `PublishForm`；不参与 `ContentDetail` 展示。
- 邀请发送结果最终在 `ChatWindow` 中以 `CollabInviteCard` 展示。
- 与 `SourceContentPicker` 同属 PublishForm 扩展字段，视觉密度和表单 label 规则保持一致。

**Playwright 截图检查点**
- `screenshots/community-collab-picker-desktop.png`：PublishForm 中搜索结果、已选 chips、重复 disabled。
- `screenshots/community-collab-picker-mobile.png`：移动结果层不溢出，chips 可移除。
- 交互检查：搜索用户、选择、重复不可加、移除、发布成功后邀请失败 warning 不阻断发布成功。

## Page: /studio 创作者工作室

**Key Constraints**
- 所有 `/studio/*` 子页面共享 `StudioLayout`（侧边栏 + 主内容区）。
- 需要登录，未登录 redirect `/login`。
- 参考 B 站创作中心和 Reddit 创作者后台设计。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
**视觉层级**
- 顶部：Header `h-[var(--header-h)]`，底边框 `border-b border-border`
- 主容器：`flex h-[calc(100vh-52px)]`（Header 下方全高），背景 `bg-canvas-subtle`
- 左侧：StudioSidebar（展开 `w-[228px]` / 收起 `w-12`），右侧 1px border 分隔
- 右侧：主内容区 `flex-1 overflow-y-auto`，padding `p-6`；移动端（<701px）左 padding 加大为 `pl-16` 让位浮动「展开侧边栏」按钮（SP-26 A-3，#780——浮钮 fixed left-4 top-[60px] 44×44，是移动端侧栏唯一入口不可隐藏；≥701px 浮钮隐藏恢复对称 `px-6`）

**核心组件清单**
- `Header`
- `StudioLayout`（共享布局容器）
- `StudioSidebar`（可折叠侧边栏）
- `ContentTypeGrid`（内容类型选择）
- `FileUploader`, `MarkdownEditor`（复用）
- `FollowerTrendChart`, `FollowerSourceChart`（粉丝分析图表）

**布局规范**
- 侧边栏 + 主内容区水平排列，`flex` 布局
- 主内容区垂直滚动（`overflow-y-auto`），无外层 card 包裹

**状态变体**
- default: 默认进入 `/studio/publish/original`（ContentTypeGrid）。
- loading: 主内容区骨架屏。
- empty: 无内容/无数据时对应 EmptyState。
- error: Toast 右上角报错。
- 特殊状态：信誉分 < 3 时发布入口 disabled + tooltip「信誉分不足，暂时无法发布」。
**响应式规则**
- 移动 (≤700px): 侧边栏默认收起（48px），点击展开为浮层覆盖；主内容区 `p-4`。
- 平板 (≤1100px): 侧边栏展开，主内容区自适应。
- PC (>1100px): 侧边栏展开 228px，概览/内容管理 max-w 1280px，发布表单 max-w 960px。
**交互细节**
- 侧边栏折叠状态持久化到 `localStorage: studio_sidebar_collapsed`。
- 发布流程：类型选择 → 发布表单（同页状态切换，不改 URL）。
- 发布成功后跳转 `/studio/contents`。
- 数据加载：SWR 客户端加载概览统计、粉丝趋势等个性化数据。

## Page: /studio/publish/original 发布原创

**Key Constraints**
- 步骤 1 显示 ContentTypeGrid（原创区 7 种类型，按 config.yaml > publish.type_order_original 排序）。
- 步骤 2 显示发布表单，zone='original' + content_type 锁定，category 必填。
- 二创专属字段（ip_id、source_original_id）不渲染。
- 破坏性操作需 ConfirmModal。
- **媒体集发布约束（#80/#84 权威）**：image = 纯图片集 2~9 张；video = 纯视频集 1~3 个；数量/类型/宽高/顺序与 poster 的权威校验在后端发布链路（#83），前端只消费 public config 合同并做提示；「第一张即封面」（image），视频缺省取第一帧为封面并可在上传区上传自定义封面。
**视觉层级**
- 步骤 1：居中标题「选择原创内容类型」+ ContentTypeGrid 网格
- 步骤 2：标题「发布原创 — [类型名]」+ 发布表单（编辑列为主体，随 StudioLayout 容器弹性，表单上限 880px；≥1280px 双栏：编辑列 + 320px 侧挂手机预览，#548 B 站式）
**核心组件清单**
- `ContentTypeGrid`
- `FileUploader`, `MarkdownEditor`, `TagInput`
- `ComplianceCheckBadge`, `UploadAssistPanel`
- `ConfirmModal`（放弃确认）

**布局规范**
- 发布表单垂直排列：标题 → 描述/Markdown → 文件上传 → 分类选择 → 标签 → 权限开关 → 提交按钮

**状态变体**
- default: 步骤 1 类型选择网格。
- form: 步骤 2 发布表单。
- loading: 提交按钮内嵌 Spinner。
- error: 行内红字 + Toast。
- 特殊状态：信誉分不足显示拦截提示。
**响应式规则**
- 移动 (≤700px): 表单全宽 `p-4`，编辑器高度 250px。
- 平板 (≤1100px): 表单 max-w 720px 居中。
- PC (>1100px): 表单随容器弹性，上限 880px。
- ≥1280px: 双栏 `minmax(0,1fr) 320px`——编辑列主体 + 侧挂手机预览（PublishPhonePreview 280×560 固定纵向比例、2px 中性描边、正文区内滚动、sticky）；<1280px 降级「编辑/预览」tab（#548）。
**交互细节**
- 步骤 1 → 2：`onSelect(type)` 切换状态。
- 步骤 2 → 1：顶部「← 返回选择类型」按钮（有未保存内容时弹 ConfirmModal）。
- 发布成功 → Toast + redirect `/studio/contents`。

## Page: /studio/publish/fanwork 发布二创

**Key Constraints**
- 类似发布原创，ContentTypeGrid 显示二创区 8 种类型（按 config.yaml > publish.type_order_fanwork 排序）。
- 发布表单比原创区多 fanwork 来源选择区；`ip_id`、`source_original_id`、`source_fanwork_id` 三者至少填写一个。
- `source_original_id` 与 `source_fanwork_id` 互斥；选择任一内容来源时必须清除另一个内容来源。
- 本计划阶段中 `SourceContentPicker` 负责来源字段；`CollabUserPicker` 由后续 collaboration-invites 计划追加，必须位于来源字段之后、提交按钮之前。
- **媒体集发布约束**：与发布原创一致（见 `/studio/publish/original` 章节），image/video 走媒体集编排（FileUploader media-gallery 模式），其他类型维持附件语义。

**目标与放置**
- 目标：让创作者发布二创时明确选择内容类型，并在 IP、原创来源、二创来源三类灵感来源中至少提供一类。
- 放置：`frontend/app/(protected)/studio/publish/fanwork/page.tsx`，使用 `StudioLayout`；未登录和封禁状态由 protected route group 兜底。
- Query prefill：`?source_original_id=<id>` 预填原创来源，`?source_fanwork_id=<id>` 预填二创来源；两者同时存在时前端保留 `source_original_id`、清除 `source_fanwork_id` 并显示 localized warning。

**核心组件清单**
- `ContentTypeGrid`
- `IPSelector`（IP 搜索下拉）
- `SourceContentPicker`（原创来源/二创来源统一选择器）
- `CollabUserPicker`（future/additive，由 collaboration-invites 计划实现）
- `FileUploader`
- `MarkdownEditor`
- `TagInput`
- `ComplianceCheckBadge`
- `ConfirmModal`（放弃未保存内容）
- 其余与发布原创相同

**布局规范**
- 同发布原创，额外插入来源选择区；来源选择区字段之间使用 `space-y-3`，不要卡片套卡片。
- PC (>1100px)：表单随容器弹性、上限 880px；来源区是普通表单 fieldset，不做独立浮动卡片；≥1280px 双栏 = 编辑列 + 320px 侧挂手机预览（同发布原创，#548）。
- 平板 (701-1100px)：表单最大宽度 `720px`；来源选择器结果层等宽。
- 移动 (<=700px)：表单 `p-4`，来源选择器结果使用底部 Sheet 或全宽下拉；提交按钮保持 44px 高度。

**状态变体**
- default：步骤 1 显示 ContentTypeGrid；选择类型后显示步骤 2 fanwork 表单。
- loading：提交中按钮内嵌 Spinner，来源选择器和内容字段 disabled。
- prefill-loading：query prefill 正在加载来源 summary，来源区显示 skeleton row。
- prefill-error：query prefill id 不存在、不可见或 zone 不匹配时显示内联 warning，可清除后继续填写。
- validation：IP、原创来源、二创来源均为空时显示来源区行内错误并禁用提交。
- error：API 错误 Toast + 字段级错误；保留用户输入。
- success：发布成功 Toast + redirect `/studio/contents`。
- disabled：信誉分不足、账号封禁、无发布权限时显示 protected EmptyState 或禁用表单。

**交互细节**
- IP、原创来源、二创来源三者均为空时提交按钮 disabled，并在来源选择区显示 i18n 校验说明。
- 选择原创来源会清除二创来源；选择二创来源会清除原创来源。
- 来源内容不存在/已删除时预填失败，显示可清除的内联错误。
- 发布成功 → Toast + redirect `/studio/contents`。

**可访问性**
- 来源区使用 `fieldset` + `legend` 或等价语义，说明“IP 或灵感来源至少填写一项”。
- `SourceContentPicker` 的两个实例 label 必须不同，分别通过 i18n 表示原创来源和二创来源。
- Query prefill warning 使用 `role="status"`；提交 validation 使用 `aria-describedby` 关联到来源区。
- 所有来源选择、清除、提交、返回按钮触控目标不小于 44px。
- 未保存内容返回类型选择时打开 `ConfirmModal`，焦点锁定，Esc 关闭。

**i18n key namespace**
- 建议 namespace：`studio.publish.fanwork.*`。
- 覆盖：`studio.publish.fanwork.typeGrid.*`、`studio.publish.fanwork.source.*`、`studio.publish.fanwork.prefill.*`、`studio.publish.fanwork.validation.*`、`studio.publish.fanwork.toast.*`、`studio.publish.fanwork.a11y.*`。
- 不在页面组件中硬编码 IP/来源/二创/预填失败/至少一项等文案。

**与现有组件关系**
- `SourceContentPicker` 是来源字段 canonical 组件；本页不得引入 fanwork 专用来源 picker。
- `CollabUserPicker` 是 collaboration-invites 计划的 additive component；source-linkage 实现不得提前发送协作邀请。
- `RelatedFanworks` 的“开始创作”入口通过 query prefill 进入本页。

**Playwright 截图检查点**
- `screenshots/community-source-picker-desktop.png`：PC 表单含 IP、原创来源、二创来源，互斥清除可见。
- `screenshots/community-source-picker-mobile.png`：移动来源选择结果层不溢出，validation 文案不遮挡提交按钮。
- 交互检查：IP-only、original-source-only、fanwork-source-only 均可提交；无 IP/来源禁用提交；query prefill 成功和失败状态均覆盖。

## Page: /studio/publish/ip 创建 IP

**Key Constraints**
- 位于 `(protected)` 路由组内，未登录由既有 auth guard 拦截；使用 `StudioLayout`（含 `StudioSidebar`）。
- 表单字段与后端 `CreateIPInput` 对齐：name（必填 1-255）、description（可选）、cover_url（单图，可选）、category（单选，来源 `ipCategoryOptions` 排除 `all`）、tags（chips 输入，最多 10 个，单 tag ≤50 字符，提交由后端规范化）。
- 封面走既有 presign 链：`POST /contents/oss-token`（file_type=image）→ PUT 上传 → 以 `oss_domain + "/" + oss_key` 组装规范裸 URL 提交；后端 CreateIP 契约不变（仍接收完整 cover_url），响应侧签名由 DisplayURLSigner 出口装饰。
- 创建成功后 IP 处于 `pending`（AI 审核 + 管理员通过后才公开），页面必须给出明确的「已提交，等待审核」反馈并提供跳转 IP 详情页入口，禁止静默成功。
- 遵守全局 Indigo 三档层级规则：本页表面 shadow-none、1px border、语义 token；所有交互目标 ≥44px。
- 双入口：`/studio` 侧边栏「内容发布」组「创建 IP」项 + `/ips` 浏览页工具栏「创建 IP」按钮（登录态可见；空态 EmptyState 提供同目标 CTA）。

**视觉层级**
- 页面标题 `text-xl font-bold` + 表单卡片：`rounded-xl border border-border bg-card`，字段垂直排列。
- 分类为 rounded-full chips 单选组（选中 `border-accent-emphasis bg-accent-subtle text-accent-emphasis`）；tags 使用 `TagBadge`（removable）。
- 成功态：内联成功面板（1px border、`bg-accent-subtle` 淡色底）显示 pending 说明与跳转按钮，不自动重定向。

**核心组件清单**
- `FileUploader`（attachment 模式，fileType=image，单图）
- `TagBadge`
- `Input`、`Button`、`Toast`
- `EmptyState`（仅 /ips 页空态复用）

**布局规范**
- 表单最大宽度 672px（max-w-2xl）居中；字段顺序：name → description → cover → category → tags → 提交按钮。
- 元素间距 16px（gap-4 / space-y-6 分区）。

**状态变体**
- default: 空表单。
- uploading: FileUploader 内嵌进度条，提交按钮不禁用但提交校验上传未完成时 toast 阻止。
- loading: 提交按钮 Spinner + 禁用。
- error: API 错误 toast + 字段级红字（name 必填/超长），保留用户输入。
- success: 内联「已提交，等待审核」面板 + 「查看 IP 详情」链接 + 「继续创建」重置按钮。
- 特殊状态：未登录访问由 protected 组重定向登录页。

**响应式规则**
- 移动 (≤700px): 表单全宽 `p-4`，chips 换行。
- 平板 (≤1100px): 表单 max-w 720px 居中。
- PC (>1100px): 表单 max-w 672px 居中。

**暗色模式适配**
- 背景 token: `canvas-default`/`card` dark 变体；边框 `border` dark 变体；文字 `foreground`/`muted-foreground` dark 变体。

**交互细节**
- name 前端校验 1-255 字符，空或超长时禁用提交并红字提示；后端 400 映射为字段错误。
- tags 输入框 Enter 添加（preventDefault）、去重、trim、上限 10 个；TagBadge X 移除。
- 提交成功 → toast + success 面板；不自动 redirect。
- 破坏性操作无；「继续创建」重置表单无需 ConfirmModal。

**可访问性**
- 分类 chips 使用 `aria-pressed`；tags 容器有 i18n label。
- 上传、提交按钮触控目标 ≥44px。

**i18n key namespace**
- `studio.publishIP.*`：title/nameLabel/namePlaceholder/nameRequired/nameTooLong/descriptionLabel/descriptionPlaceholder/coverLabel/coverHint/categoryLabel/categoryPlaceholder/tagLabel/tagPlaceholder/addTag/submit/submitting/successTitle/successPending/successView/successCreateAnother/failed。
- `studio.sidebar.createIP`、`ip.createIP`（/ips 入口）。
- 不硬编码任何用户可见文案。

**Playwright 截图检查点**
- `screenshots/b003-b001-local-20260901/`：创建表单（含分类 chips 与 tags chips）、提交成功 pending 面板、IP 详情页 TagBadge 行。

## Page: /studio/overview 数据概览

**Key Constraints**
- 参考 B 站创作中心首页：统计卡片 + 趋势图 + 排行 + 待办事项。
- 数据从多个 API 聚合。
**视觉结构**
- 统计卡片行：4 卡片（总内容/总访问/总点赞/粉丝），每卡片含环比变化百分比 + 上升/下降箭头
- 访问量趋势：近 30 天 recharts LineChart，全宽卡片
- 下方双栏：左「内容排行 Top 5」，右「待处理事项」
**核心组件清单**
- `StatsCard`（含变化百分比）
- `ViewsTrendChart`（recharts LineChart）
- `ContentRankList`（Top 5 列表）
- `PendingTasksCard`（待处理 PR/标签建议/举报数）

**布局规范**
- 统计卡片：`grid grid-cols-2 lg:grid-cols-4 gap-4`
- 趋势图卡片：全宽，高度 300px
- 下方双栏：`grid grid-cols-1 lg:grid-cols-2 gap-6`

**状态变体**
- default: 数据正常，图表完整。
- loading: 卡片骨架屏 + 图表区灰色块。
- empty: 新用户「暂无数据，快去发布第一条内容吧」EmptyState + CTA。
- error: Toast 报错 + 单卡片内联错误提示。
**响应式规则**
- 移动: 统计卡片 2 列，趋势图 100%，下方单列。
- 平板+: 统计卡片 4 列。
- PC: max-w 1280px。
**交互细节**
- 内容排行项可点击跳转详情页。
- 待处理事项项可点击跳转对应管理页。

## Page: /studio/series 内容系列管理

**Key Constraints**
- 所有 `/studio/*` 页面共享 `StudioLayout`；本页必须使用 `StudioSidebar` 的既有折叠行为和宽度 token。
- 首版只管理公开系列，不提供私有/草稿系列开关。
- 系列 owner 才能创建、编辑、删除、添加、移除和排序系列项。

**目标与放置**
- 目标：让创作者创建系列、编辑元信息、添加自己发布或已确认贡献的内容，并用上/下移动或可测试排序控件维护顺序。
- 放置：`frontend/app/(protected)/studio/series/page.tsx`，StudioSidebar 内容管理分组内新增入口。
- 与 `PublishForm` 关系：发布时不强制选择系列；系列归档是发布后的管理动作。

**核心组件清单**
- `StudioLayout`
- `StudioSidebar`
- `ContentCard`（可添加内容搜索结果的紧凑形态）
- `ConfirmModal`
- `EmptyState`
- `LoadingSpinner`
- `Toast`

**布局规范**
- PC (>1100px)：主区最大宽度 `1280px`；左侧为 series 列表栏 `320px`，右侧为详情/编辑区 `minmax(0,1fr)`；两栏同级，使用 1px border 分隔，不嵌套卡片。
- 平板 (701-1100px)：列表栏宽 `280px`，详情区自适应；添加内容搜索结果单列。
- 移动 (<=700px)：StudioSidebar 默认收起；本页采用列表/详情两步视图，选中 series 后详情全屏显示，顶部提供返回列表图标按钮。
- 详情区结构：zone 副标题 -> 元信息表单（系列名仅在 title 字段出现一次，不重复渲染只读标题）-> 保存 -> 已添加内容有序列表 -> 添加内容搜索区 -> 底部危险区（删除按钮，分隔线隔离、远离编辑区防误触）。

**状态变体**
- default：左侧列出我的系列，右侧显示选中系列详情和 items。
- loading：列表和详情分别显示骨架，避免整页空白。
- empty：无系列时显示 EmptyState + 创建按钮；空态且创建表单未开时页头创建按钮隐藏（单 CTA，T24/FIX-40②）；选中系列无 items 时显示局部 EmptyState。
- error：Toast + 局部错误；列表加载失败不显示详情区假数据。
- success：创建、保存、添加、移除、重排、删除成功均使用 Toast；保存后保持当前选中系列。
- disabled：保存中禁用表单；删除默认不可用状态不适用；无权限/信誉不足时创建和管理控件 disabled 或由受保护布局拦截。

**核心交互与焦点顺序**
- 焦点顺序：StudioSidebar -> 页面标题 -> 创建按钮 -> series 列表 -> 元信息表单 -> items 上/下移动按钮 -> 移除按钮 -> 添加内容搜索 -> 保存/删除。
- 创建 series：打开内联表单或 Modal；必填 title 和 zone，zone 创建后不可变更。
- 添加内容：搜索 owner 自己发布或 owner 已确认贡献的内容；选中后追加到末尾。
- 排序：首版优先使用上移/下移按钮；若实现拖拽，必须保留键盘排序按钮。
- 删除 series：ConfirmModal 二次确认；删除成功后返回列表第一项或 EmptyState。

**可访问性**
- 所有控件触控目标不小于 44px；排序按钮使用 lucide 图标并提供 `aria-label`。
- 列表项选中状态使用 `aria-current` 或 `aria-selected`，不能只靠颜色。
- 表单字段有 `<label>`；错误提示与字段通过 `aria-describedby` 关联。
- 对比度不低于 4.5:1；禁用态说明仍需可读。

**i18n key namespace**
- 建议 namespace：`studio.series.*`。
- 覆盖：`studio.series.list.*`、`studio.series.form.*`、`studio.series.items.*`、`studio.series.search.*`、`studio.series.confirm.*`、`studio.series.toast.*`、`studio.series.a11y.*`。
- 不硬编码“创建系列/上移/下移/删除”等文案。

**与现有组件关系**
- 必须挂在 `StudioLayout`，入口由 `StudioSidebar` 提供。
- 内容搜索结果复用内容摘要/ContentCard 视觉，不新建营销卡片。
- `SeriesNav` 在 `ContentDetail` 中消费本页创建的系列 membership；本页不渲染 `SeriesNav`。

**Playwright 截图检查点**
- `screenshots/community-content-series-studio-desktop.png`：PC 两栏，列表、详情、排序按钮、添加搜索区。
- `screenshots/community-content-series-studio-mobile.png`：移动列表/详情切换，StudioSidebar 收起。
- 交互检查：创建系列、添加两条内容、上移/下移排序 payload、移除 item、删除 series、空状态。

## Page: /studio/favorites 收藏集管理

**Key Constraints**
- 所有 `/studio/*` 页面共享 `StudioLayout`；本页必须使用 `StudioSidebar` 的既有折叠行为和宽度 token。
- 页面放在 `frontend/app/(protected)/studio/favorites/page.tsx`；未登录、封禁和信誉限制由 protected route group 与后端权限兜底。
- 收藏集按 `zone` 分区管理；原创收藏集和二创收藏集必须分开展示、创建和筛选。
- 默认收藏集 `is_default=true` 不可删除；UI 删除按钮必须 disabled，并通过 tooltip 或行内说明解释。
- 收藏集可见性、默认保护、owner 权限和内容可见性最终以后端 API 为准，前端不得拿全量数据后自行隐藏私有数据。

**目标与放置**
- 目标：让创作者管理自己的原创/二创收藏集，创建、编辑、删除普通收藏集，并快速进入收藏集详情页查看内容。
- 放置：StudioSidebar 内容管理分组内新增「收藏集」入口；页面主区不使用公共 Header。
- 数据源：`GET /api/v1/collections`（需要认证，未传 `owner_id` 时列出当前用户全部收藏集）；创建、编辑、删除分别调用对应 collections API。

**核心组件清单**
- `StudioLayout`
- `StudioSidebar`
- `CollectionCard`
- `ConfirmModal`
- `EmptyState`
- `LoadingSpinner` / `SkeletonCard`
- `Toast`

**布局规范**
- PC (>1100px)：主区最大宽度 `1280px`，顶部为标题 + 新建按钮；下方使用两个同级 zone section，分别为原创收藏集和二创收藏集，每个 section 使用 `grid grid-cols-3 gap-4`。
- 平板 (701-1100px)：主区最大宽度 `960px`，两个 zone section 单列堆叠，卡片网格 `grid-cols-2`。
- 移动 (<=700px)：主区 `p-4`，StudioSidebar 默认收起；顶部操作换行，新建按钮全宽；每个 zone section 使用 2 列紧凑网格。
- 两个 zone section 是页面同级区块，禁止把整个页面包成大卡片；`CollectionCard` 只用于单个收藏集。

**状态变体**
- default：展示原创/二创两组收藏集；默认收藏集排在各自 zone 第一项。
- loading：页面标题保留，两个 zone section 各显示 `SkeletonCard` x3，网格尺寸稳定。
- empty：某个 zone 没有普通收藏集时仍显示默认收藏集；若 API 返回空列表，显示全页 EmptyState + 创建/修复默认收藏集入口。
- error：Toast + 局部重试按钮；不得展示过期缓存中的私有收藏集作为“成功”状态。
- success：创建、编辑、删除成功均 Toast，并重新验证列表数据；删除成功后焦点返回对应 zone 的新建按钮或第一张卡片。
- disabled：默认收藏集删除 disabled；保存中禁用对应表单和按钮；非 owner 场景理论上不会进入本页，若后端返回 403 显示 EmptyState。

**核心交互与焦点顺序**
- 焦点顺序：StudioSidebar -> 页面标题 -> 新建原创按钮 -> 原创收藏集卡片 -> 新建二创按钮 -> 二创收藏集卡片。
- 新建收藏集：选择 zone 后打开 Modal 或内联表单；必填 title，description 和 is_public 可选；zone 创建后不可变更。
- 编辑收藏集：从 `CollectionCard` action 打开编辑表单；仅允许修改 title、description、is_public、sort_order。
- 删除收藏集：普通收藏集必须 ConfirmModal 二次确认；默认收藏集删除按钮不可触发请求。
- 卡片主区域点击跳转 `/collections/[id]`；owner action 按钮必须阻止冒泡，不能误触跳转。

**可访问性**
- zone section 使用明确 heading，并将网格 `aria-labelledby` 指向对应 heading。
- `CollectionCard` 主链接和编辑/删除 action 是独立可聚焦元素；键盘用户可完成创建、编辑、删除和进入详情。
- 默认收藏集删除禁用说明不能只靠颜色；删除按钮有 `aria-disabled` 或 disabled 属性。
- 所有按钮和卡片 action 触控目标不小于 44px；ConfirmModal 焦点锁定，Esc 可关闭。

**i18n key namespace**
- 建议 namespace：`studio.favorites.*`。
- 覆盖：`studio.favorites.header.*`、`studio.favorites.zone.*`、`studio.favorites.actions.*`、`studio.favorites.form.*`、`studio.favorites.default.*`、`studio.favorites.empty.*`、`studio.favorites.error.*`、`studio.favorites.toast.*`、`studio.favorites.a11y.*`。
- 不硬编码“原创收藏集/二创收藏集/默认收藏集/公开/私有/删除”等文案。

**与现有组件关系**
- 收藏集卡片复用 `CollectionCard`；不要为 Studio 管理页另建第二套收藏集卡片视觉。
- 公共详情仍由 `/collections/[id]` 负责；本页只做 owner 管理入口和跳转。
- 内容详情的添加收藏弹窗使用 `CollectionPicker`；本页不承担给当前内容添加到收藏集的弹窗。

**Playwright 截图检查点**
- `screenshots/community-collections-studio-desktop.png`：PC 两个 zone section、默认收藏集、普通收藏集 owner actions。
- `screenshots/community-collections-studio-mobile.png`：移动两列网格、新建按钮全宽、默认删除 disabled。
- 交互检查：创建 original/fanwork 收藏集、编辑名称/可见性、默认收藏集删除 disabled、普通收藏集删除 ConfirmModal、卡片跳转 `/collections/[id]`。

## Page: /studio/followers 粉丝分析

**Key Constraints**
- 新增页面。数据源：`GET /api/v1/users/:id/followers/stats?days=30`。
- 参考 B 站粉丝分析页：总数 + 趋势 + 来源。
**视觉结构**
- 统计卡片：粉丝总数 + 本月新增 + 本月流失
- 粉丝增长趋势：近 30 天双线折线图（新增 / 净增）
- 粉丝来源分布：按内容来源的饼图或横向柱状图
**核心组件清单**
- `StatsCard`
- `FollowerTrendChart`（recharts LineChart，双线）
- `FollowerSourceChart`（recharts PieChart）
**布局规范**
- 统计卡片：`grid grid-cols-3 gap-4`
- 双图表：`grid grid-cols-1 lg:grid-cols-2 gap-6`

**状态变体**
- default: 数据正常。
- loading: 骨架屏。
- empty: 「你还没有粉丝，快去发布内容吸引关注吧」EmptyState。
- error: Toast + 重试按钮。
**响应式规则**
- 移动: 卡片 1 列，图表单列。
- 平板+: 卡片 3 列，图表双栏。
- PC: max-w 1280px。

## Page: /studio/revenue 收益数据

**Key Constraints**
- P1 预留页面。`features.creator_support_enabled: false`（默认）时显示占位。
**视觉结构**
- 居中 EmptyState：图标 + 「收益功能即将开放，敬请期待」说明文字

**状态变体**
- disabled: EmptyState（MVP 默认）。
- P1 enabled: 累计收益卡片 + 趋势图 + 提现按钮。

---

<!-- 以下是 Task 99-145 优化任务新增页面规格 -->

## Page: /forgot-password 忘记密码（Task 117）

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 邮件发送限流：同一邮箱 60 秒内只能发送一次重置邮件。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：邮箱输入表单卡片（带 1px border），居中展示

**核心组件清单**
- `Header`
- `LoadingSpinner`（提交时按钮内嵌）
- `EmptyState`（邮件发送成功提示）

**布局规范**
- 页面最大宽度：1280px
- 表单卡片：最大宽度 400px，垂直水平居中
- 区域间距（block）：32px (`space-y-8`)

**状态变体**
- default: 邮箱输入框 + 「发送重置链接」按钮 + 返回登录链接。
- loading: 按钮内嵌 Spinner，输入框 disabled。
- success: 邮件发送成功提示卡片（图标 + "重置链接已发送到您的邮箱" + 返回登录链接）。
- error: 行内红字错误提示（邮箱格式错误、邮箱未注册、发送过于频繁等）。
- 特殊状态：已登录用户自动跳转首页。

**响应式规则**
- 移动 (<=700px): 表单卡片全宽（margin 16px），padding 20px。
- 平板 (<=1100px): 表单卡片最大宽度 400px，居中。
- PC (>1100px): 表单卡片最大宽度 400px，居中，两侧留白。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 破坏性操作必须 ConfirmModal 二次确认。
- 邮箱提交后 60 秒倒计时禁用按钮，防止重复发送。

## Page: /reset-password 重置密码（Task 117）

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- token 有效期 1 小时，过期需重新申请。

**视觉层级**
- 顶部区域：导航栏 `h-[var(--header-h)]`，背景 `bg-canvas-default`，底边框 `border-b border-border`
- 主容器：居中最大宽度，页面背景 `bg-canvas-subtle`
- 内容模块：新密码 + 确认密码输入表单卡片

**核心组件清单**
- `Header`
- `LoadingSpinner`（提交时按钮内嵌）

**布局规范**
- 页面最大宽度：1280px
- 表单卡片：最大宽度 400px，垂直水平居中
- 区域间距（block）：32px (`space-y-8`)

**状态变体**
- default: 新密码 + 确认密码输入框 + 「重置密码」按钮。
- loading: 按钮内嵌 Spinner，输入框 disabled。
- success: 密码重置成功 -> 自动登录 -> 跳转首页（3 秒倒计时提示）。
- error: 行内红字错误提示（密码长度不足、两次密码不一致、token 无效或过期等）。
- 特殊状态：token 无效或过期时显示「链接已失效，请重新申请重置」EmptyState + 跳转 `/forgot-password`。

**响应式规则**
- 移动 (<=700px): 表单卡片全宽（margin 16px），padding 20px。
- 平板 (<=1100px): 表单卡片最大宽度 400px，居中。
- PC (>1100px): 表单卡片最大宽度 400px，居中，两侧留白。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`

**交互细节**
- 按钮 hover/active/disabled: 依据 Global Interaction Patterns。
- 密码强度指示器：实时显示密码强度（弱/中/强），使用 `fg.danger` / `fg-muted` / `accent-emphasis` 颜色。
- 重置成功后自动调用登录 API，无需用户再次输入密码。

## Page: /series/[id] 内容系列详情

**Key Constraints**
- 首版只展示公开系列；页面位于 `(public)` route group，未登录用户可浏览。
- 系列内容顺序完全以后端 `sort_order` 为准，前端不得重新排序或猜测封面。
- 遵守扁平、克制的信息页风格；不得使用大 hero、装饰背景或营销型 CTA。

**目标与放置**
- 目标：展示一个创作者整理的有序内容系列，让用户按顺序进入每个内容详情。
- 放置：`frontend/app/(public)/series/[id]/page.tsx`；从 `SeriesNav` 的目录链接、作者主页或分享链接进入。
- 与 `ContentDetail` 关系：这是系列目录页，不重复渲染内容正文。

**核心组件清单**
- `Header`
- `ContentCard`（紧凑列表/网格变体）
- `EmptyState`
- `SkeletonCard`
- `Toast`

**布局规范**
- PC (>1100px)：主容器最大宽度 `1080px`，顶部为紧凑 series summary（封面 220x140、标题、作者、zone、item_count、描述），下方为有序内容列表；列表使用单列 table-like rows 或 2 列紧凑卡片，优先可扫描。
- 平板 (701-1100px)：summary 保持横向，列表单列；内容标题和序号不截断关键字。
- 移动 (<=700px)：summary 单列，封面 16:9；列表单列，每项触控区域不小于 44px。
- 序号显示为低权重 `text-xs text-fg-muted`，不作为主要视觉装饰。

**状态变体**
- default：显示 series summary + ordered items；每项可进入对应内容详情。
- loading：summary 骨架 + 列表骨架 x6。
- empty：series summary 保留，列表区域显示 EmptyState。
- error：404 使用 EmptyState；网络错误 Toast + 重试按钮。
- success：本页无写操作；从管理页跳转回来不显示额外成功状态。
- disabled：后端返回不可见或无效内容时不渲染可点击项；不要显示断链卡片。

**核心交互与焦点顺序**
- 焦点顺序：Header -> series summary 中作者链接 -> 内容列表第一项 -> 后续内容项 -> 返回顶部/分页。
- 内容项点击或 Enter 跳转详情；不得在整页上增加拖拽或管理控件。
- 如果后端后续返回分页，分页控件位于列表底部并使用 `page` + `page_size`。

**可访问性**
- 正文与背景对比度不低于 4.5:1；序号辅助信息也需可读。
- 内容项主链接触控目标不小于 44px。
- 列表容器使用 `aria-label={t('series.detail.items.ariaLabel')}`；封面图 alt 使用系列标题。
- 不只靠颜色表达 zone 或当前状态；使用文本 Badge。

**i18n key namespace**
- 建议 namespace：`series.detail.*`。
- 覆盖：`series.detail.header.*`、`series.detail.items.*`、`series.detail.empty.*`、`series.detail.error.*`、`series.detail.a11y.*`。
- 不在页面硬编码“目录/共 N 项/暂无内容”等文案。

**与现有组件关系**
- 内容列表可复用 `ContentCard` 的紧凑变体；不要引入新的卡片视觉系统。
- `SeriesNav` 从内容详情跳转到本页；本页不展示 `SeriesNav` 以免导航重复。
- 不依赖 `StudioLayout`；管理操作只出现在 `/studio/series`。

**Playwright 截图检查点**
- `screenshots/community-content-series-detail-desktop.png`：未登录打开公开系列，summary + 有序列表。
- `screenshots/community-content-series-detail-mobile.png`：移动单列，内容项触控高度达标。
- 交互检查：404 EmptyState、空系列 EmptyState、列表顺序按 sort_order、内容链接可键盘打开。

## Page: /collections/[id] 收藏集详情（Task 122-124）

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 私有收藏集仅创建者可见；公开收藏集允许未登录用户浏览 published 内容。
- 页面必须放在 `(public)` route group；是否可见由后端 detail API 兜底，不在前端猜测私有权限。
- 收藏集按 `zone` 创建后不可变更；内容卡片只渲染后端返回的 published 内容。

**目标与放置**
- 目标：展示一个收藏集的公开信息、筛选后的内容列表，以及创建者可用的管理操作。
- 放置：`frontend/app/(public)/collections/[id]/page.tsx`；从用户主页收藏集列表、`CollectionPicker` 和内容详情入口跳转进入。
- 视觉角色：公共内容浏览页，信息层级弱于内容详情页，不使用 hero；收藏集信息区是页面摘要，不是营销头图。

**核心组件清单**
- `Header`
- `CollectionInfoCard`（封面、标题、描述、作者、内容数、可见性 Badge）
- `ContentTypeFilter`（按 content_type 筛选：全部/图文/视频/音频/模板...）
- `ContentCard`
- `MasonryGrid`
- `EmptyState`
- `LoadingSpinner`
- `ConfirmModal`（创建者删除收藏集/移除内容）
- `Toast`

**布局规范**
- PC (>1100px)：页面最大宽度 `1280px`，`px-6 py-6`；顶部信息区为单个横向 summary block（封面或默认缩略区域 160x106 + 文本 + owner 操作），下方为筛选栏和 4 列 MasonryGrid。
- 平板 (701-1100px)：信息区保持横向但封面缩小；内容网格 3 列；筛选标签横向滚动。
- 移动 (<=700px)：信息区单列，封面 16:9；网格 2 列；筛选栏横向滚动并贴近网格，不加额外卡片包裹。
- 区域间距 `space-y-6`；信息区、筛选栏、网格是同级区块，禁止卡片套卡片。

**状态变体**
- default：收藏集信息 + content_type 筛选 + 内容网格；公开收藏集未登录也可浏览。
- loading：信息区骨架 + 筛选栏骨架 + 网格 `SkeletonCard` x8，尺寸稳定。
- empty：保留收藏集信息区；内容区显示 EmptyState。创建者看到添加内容 CTA，非创建者仅看到说明。
- error：404/403 使用 EmptyState，不泄露私有收藏集标题；网络错误 Toast + 可重试按钮。
- success：编辑信息、移除内容、删除收藏集成功后 Toast；删除收藏集成功跳转用户收藏集列表。
- disabled：非 owner 隐藏编辑/删除/移除控件；默认收藏集删除按钮 disabled 并提供 tooltip/说明。

**响应式规则**
- 移动 (<=700px): 瀑布流 2 列，筛选标签横向滚动。
- 平板 (<=1100px): 瀑布流 3 列，筛选标签横向滚动。
- PC (>1100px): 瀑布流 4 列，筛选标签居中。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`
- 图片/图标特殊处理: 图片和占位图 SVG 使用反色或透明度调整 (`opacity-90`)。

**交互细节**
- 筛选标签点击：切换 `content_type` 过滤并更新 URL query；当前筛选使用 `aria-current="true"`。
- 内容卡片点击：跳转对应内容详情；后端未返回的内容不渲染占位。
- 创建者操作：信息区提供编辑、删除；删除需 ConfirmModal。默认收藏集不可删除。
- 内容移除：owner 视角在卡片 hover/focus 时显示低权重移除按钮；移动端始终显示图标按钮，避免 hover 依赖。
- 焦点顺序：Header -> 收藏集标题区 -> owner 操作 -> 筛选标签 -> 内容卡片 -> 卡片内移除操作 -> 分页/加载更多。
- 键盘：筛选标签、编辑/删除、移除按钮均可 Tab 聚焦，Enter/Space 触发；ConfirmModal 焦点锁定。

**可访问性**
- 文字/背景对比度不低于 4.5:1；可见性 Badge 不能只靠颜色区分，需有文本或 `aria-label`。
- 所有按钮和内容卡片可点击区域触控目标不小于 44px。
- 封面图片使用收藏集标题作为 alt；无封面时占位图 `aria-hidden="true"`。
- 网格区域使用 `aria-label={t('collections.detail.grid.ariaLabel')}`，筛选栏使用 `role="tablist"` 或一组语义按钮。

**i18n key namespace**
- 建议 namespace：`collections.detail.*`。
- 覆盖：`collections.detail.header.*`、`collections.detail.filters.*`、`collections.detail.ownerActions.*`、`collections.detail.empty.*`、`collections.detail.error.*`、`collections.detail.toast.*`、`collections.detail.a11y.*`。
- 不在页面组件中硬编码公开/私有、空状态、错误、按钮文案。

**与现有组件关系**
- 内容网格复用 `MasonryGrid` + `ContentCard`；不要为收藏集另建内容卡片体系。
- 收藏入口从 `ContentDetail`/`ReactionBar` 打开 `CollectionPicker`；收藏集详情页本身不承担添加当前内容的弹窗。
- 与旧添加收藏弹窗关系：`CollectionPicker` 是后续 canonical 名称，旧 modal 只能作为其内部呈现或兼容导出。

**Playwright 截图检查点**
- `screenshots/community-collections-desktop.png`：公开收藏集未登录访问，信息区、筛选栏、4 列内容网格。
- `screenshots/community-collections-owner-mobile.png`：owner 移动端，编辑/移除控件可见且 44px。
- 交互检查：公开未登录可访问、私有非 owner 显示 EmptyState、筛选更新 query、owner 移除内容、默认收藏集删除 disabled。

## Page: /user/[userId]/collections 用户收藏集列表（Task 122-123；SP-18 #508 起为 301 重定向）

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。
- 私有收藏集仅创建者可见。
- **SP-18 #508（2026-09-14）**：独立路由收敛为个人主页页内 tab——`next.config.ts` redirects 将 `/user/:userId/collections` **301** 至 `/user/:userId?tab=collections`（路由层重定向，先于文件系统路由）；原 332 行页面 UI 整体迁移为 `UserCollectionsPanel`（见 `Page: /user/[userId]` 节），本节以下规格由该面板在主页 tab 内继续承载，文件系统路由已删除。

**目标与放置**
- 目标：收藏集列表作为个人主页「收藏集」页内 tab，让访客浏览公开收藏集，owner 管理自己的公开/私有收藏集；旧深链 301 收敛不失效。
- 放置：`frontend/app/(public)/user/[userId]/UserCollectionsPanel.tsx`（由 `UserProfileClient` 在 `?tab=collections` 时渲染）；从用户主页 tab、收藏集详情 owner 链接和公开分享入口进入。
- 可见性过滤必须由后端 `GET /api/v1/collections?owner_id=:userId` 兜底，前端不得通过拿到全量后自行隐藏私有收藏集。

**核心组件清单**
- `CollectionCard`（封面缩略图 + 标题 + 内容数 + 可见性 Badge）
- `EmptyState`
- `SkeletonCard`
- `ConfirmModal`（owner 删除收藏集）
- `Toast`

**布局规范**
- tab 内顶部工具行：左侧可见收藏集计数文案，右侧刷新 + owner 新建按钮；下方 `grid grid-cols-2 gap-4 md:grid-cols-3`。
- 区域间距 `space-y-4`；不要把整个 tab 包进大卡片（页面级头部由个人主页承载）。

**状态变体**
- default：收藏集网格列表；owner 看到公开与私有收藏集，非 owner/匿名只看到公开收藏集。
- owner-empty：EmptyState + 新建收藏集 CTA。
- visitor-empty：只读 EmptyState，不展示创建 CTA。
- loading：用户摘要骨架 + `CollectionCard` skeleton x6，稳定网格高度。
- error：Toast + 局部重试按钮；404 用户不存在时显示 non-leaking EmptyState。
- disabled：默认收藏集删除 disabled；非 owner 不渲染编辑/删除。

**响应式规则**
- 移动：卡片触控区域不小于 44px；owner 操作图标按钮始终可见，避免 hover-only。
- 平板/PC：卡片可在 hover/focus 时展示 owner 操作，但键盘 focus 必须可见。

**暗色模式适配**
- 背景色 token: `canvas-default` -> `canvas-default.dark`
- 边框色 token: `border-default` -> `border-default.dark`
- 文字色 token: `foreground` -> `foreground.dark`

**交互细节**
- 收藏集卡片点击：跳转 `/collections/[id]`。
- 「新建收藏集」按钮：弹出 Modal（标题输入 + 公开/私有选择 + 创建按钮）。
- 卡片 owner 操作：编辑打开表单/Modal，删除必须 ConfirmModal；默认收藏集删除按钮 disabled 并显示说明。
- `GET /api/v1/collections?owner_id=:userId` 返回空列表时按 owner/visitor 分支显示空态。
- 焦点顺序：Header -> 用户摘要链接/信息 -> 新建按钮（owner only） -> 收藏集卡片 -> 卡片 owner actions -> 分页/加载更多。

**可访问性**
- 收藏集卡片主链接和 owner action 必须是独立可聚焦元素；点击整卡时不得吞掉 action 按钮事件。
- 公开/私有 Badge 必须有文本或 aria-label，不能只靠颜色。
- 网格使用 `aria-label={t('collections.userList.grid.ariaLabel')}`。
- 所有图标按钮提供 `aria-label`；删除确认弹窗使用 `role="dialog"` 和焦点锁定。

**i18n key namespace**
- 建议 namespace：`collections.userList.*`。
- 覆盖：`collections.userList.header.*`、`collections.userList.actions.*`、`collections.userList.empty.*`、`collections.userList.error.*`、`collections.userList.toast.*`、`collections.userList.a11y.*`。

**Playwright 截图检查点**
- `screenshots/community-collections-user-list-desktop.png`：PC 访客视角，只显示公开收藏集网格。
- `screenshots/community-collections-user-list-owner-mobile.png`：移动 owner 视角，私有 Badge、新建按钮和 owner 操作可见。
- 交互检查：匿名访客访问公开列表、他人私有不泄露、owner 创建/删除默认保护、卡片跳转 `/collections/[id]`。

## Component: CollectionInfoCard 收藏集信息摘要

**Key Constraints**
- 仅用于 `/collections/[id]` 顶部摘要；不是通用页面 section wrapper。
- 保持 1px border 扁平设计，无 box-shadow；封面、文本、owner 操作在同一个 summary block 内。
- 不泄露私有收藏集信息；当后端返回 403/404 时父页面直接显示 EmptyState，不渲染本组件。

**Props 接口**
```ts
interface CollectionInfoCardProps {
  collection: {
    id: number;
    title: string;
    description?: string;
    zone: 'original' | 'fanwork';
    is_public: boolean;
    is_default: boolean;
    item_count: number;
    owner: { id: number; username: string; avatar_url?: string };
    cover_url?: string;
  };
  isOwner?: boolean;
  onEdit?: () => void;
  onDelete?: () => void;
}
```

**布局规范**
- PC (>1100px)：横向 `grid-cols-[160px_minmax(0,1fr)_auto]`；封面 160x106，文本区 line-clamp，owner 操作右侧对齐。
- 平板 (701-1100px)：封面 132x88，操作按钮仍在右侧但可换行。
- 移动 (<=700px)：单列；封面 16:9；操作按钮在标题下方一行，触控目标 44px。

**状态变体**
- default：标题、描述、作者、zone、公开/私有、内容数均显示。
- owner：显示编辑、删除；默认收藏集删除 disabled。
- non-owner：隐藏编辑、删除。
- no-cover：使用低对比默认缩略区域，`aria-hidden="true"`。

**可访问性**
- 封面图片 alt 使用收藏集标题；默认缩略图隐藏于辅助技术。
- 公开/私有状态用文本和图标双重表达，不只靠颜色。
- 删除按钮必须触发 `ConfirmModal`，焦点锁定。

**i18n key namespace**
- `collections.info.*`，覆盖 badge、actions、a11y、default-protected tooltip。

## Component: ContentTypeFilter 内容类型筛选

**Key Constraints**
- 用于收藏集详情内容列表筛选；不作为全站内容分类 tab 的替代。
- 筛选值固定为 `all`, `image`, `article`, `video`, `audio`, `template`, `sheet_music`, `mod`, `prompt`, `other`。
- 点击后更新 URL query `content_type` 并触发数据重新加载；不做客户端私有过滤。

**Props 接口**
```ts
interface ContentTypeFilterProps {
  value: string;
  counts?: Record<string, number>;
  onChange: (value: string) => void;
}
```

**布局规范**
- PC (>1100px)：横向按钮组，允许换行但不改变网格列宽。
- 平板/移动：横向滚动 chips，左右 padding 与页面内容对齐；滚动条不遮挡内容。
- 每个筛选按钮高度至少 36px；移动端触控目标 44px。

**状态变体**
- default：未选中项使用 `border-border-default`。
- selected：当前项使用 `aria-current="true"` 或 `aria-selected="true"`，并使用 tokenized accent border。
- loading：禁用所有项但保持当前选中态。
- zero-count：可点击但显示计数 0；后端返回空列表后由父页面 EmptyState 处理。

**可访问性**
- 使用 `role="tablist"`/`role="tab"` 或语义按钮组。
- 当前筛选状态不能只靠颜色；添加文本状态或 `aria-current`。

**i18n key namespace**
- `collections.filters.*`，覆盖每个 content type label、all label、a11y label。

## Component: CollectionCard 收藏集卡片（Task 122-123）

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，颜色引用预定义 token。
- 组件必须保持 1px border 扁平设计，无阴影 `shadow-none`。
- 所有间距（gap/padding/margin）使用 Tailwind 类名。

**Props 接口**
```ts
interface CollectionCardProps {
  className?: string;
  collection: {
    id: number;
    title: string;
    description?: string;
    is_public: boolean;
    item_count: number;
    cover_url?: string;
    created_at: string;
  };
  isOwner?: boolean;
  isLoading?: boolean;
  onEdit?: () => void;
  onDelete?: () => void;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default overflow-hidden cursor-pointer group">`
- 封面区: 3:2 比例容器，`object-cover` 图片填满；无封面时使用集合 SVG 占位图
- 信息区: `p-3`，标题（`text-sm font-medium line-clamp-1`）-> 内容数 + 可见性 Badge行（`text-xs text-fg-muted`）
- 可见性 Badge: 公开 `text-fg-muted` + unlocked图标；私有 `text-fg-muted` + locked图标
- 悬停: `group-hover:-translate-y-1 transition-transform duration-200`

**尺寸规范**
- 卡片: 自适应宽度，padding 12px (p-3)
- 封面区: aspect-ratio 3:2
- 字号: `text-sm` (14px) 标题，`text-xs` (12px) 辅助信息
- 间距: 元素间隙 4px (`gap-1`) 或 8px (`gap-2`)

**状态变体**
- default: `bg-canvas-default text-foreground`
- hover: 边框颜色加深 + 轻微上浮
- loading: SkeletonCard 占位
- empty: 不渲染（由父级处理 EmptyState）

**暗色模式适配**
- 全局切换暗色类后组件自动映射 `canvas-default.dark` 等 token 变量。

**关键交互**
- 整卡可点击跳转 `/collections/[id]`
- 创建者视角：hover 时右上角显示编辑/删除按钮（低视觉权重，`opacity-0 group-hover:opacity-100`）

## Component: CollectionPicker 收藏集选择器

**Key Constraints**
- Canonical 组件名为 `CollectionPicker`；现有旧添加收藏弹窗可作为兼容包装或内部实现，但新代码只能引用 `CollectionPicker`。
- 仅展示与当前内容 `zone` 匹配的收藏集；是否已添加由列表 API 的 `contains_item` / `item_id` 决定，不通过制造重复请求判断。
- Modal/Popover 可使用 `shadow-md`，其余内部列表项保持 1px border、无阴影。
- **关闭行为（#80 决策 / 审计问题 14 配套 权威，对齐 ConfirmModal 既有模式）**：背板点击与 Esc 关闭、焦点陷阱与焦点恢复；添加/创建/移除请求进行中（busy/creating）时阻止关闭，不丢失进行中的操作。只改本弹窗，不扩及其他浮层。

**目标与放置**
- 目标：从内容详情页把当前内容添加到同 zone 收藏集，支持已添加状态、移除、搜索和内联新建收藏集。
- 放置：由 `ContentDetail` 或 `ReactionBar` 的收藏/添加按钮打开；不在 `/collections/[id]` 详情页内默认打开。
- 与发布流程无关，不依赖 `PublishForm`。

**Props 接口**
```ts
interface CollectionPickerProps {
  contentId: number;
  contentTitle: string;
  zone: 'original' | 'fanwork';
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onChanged?: () => void;
}
```

**布局规范**
- PC (>1100px)：居中 Modal，宽度 `480px`，最大高度 `min(70vh, 640px)`；顶部标题/说明，正文为可滚动收藏集列表，底部为新建表单/取消。
- 平板 (701-1100px)：Modal 宽度 `min(92vw, 480px)`，列表高度限制不超过视口 60%。
- 移动 (<=700px)：底部 Sheet 形式，圆角只在顶部 `rounded-lg`；列表占可用高度，底部操作固定在 Sheet 内，不遮挡系统导航。
- 收藏集列表项：`button` 或 `div + button` 结构，`border border-border-default rounded-md p-3`，标题、item_count、公开状态、已添加状态清晰排列。

**弹窗内通知（#80 决策 权威）**
- 添加/创建/移除的结果与错误以弹窗内短暂通知呈现（footer 上方绝对定位浮动小条）：`pointer-events-none`、半透明底、约 2 秒自动淡出、出现/消失不引起布局跳动；成功与失败都走通知。
- 行内「已加入」徽标保留为持久状态标记，不因短通知消失。
- 弹窗内不再触发全局 toast；弹窗外的收藏动作不受影响。

**状态变体**
- default：显示同 zone 收藏集列表；已添加项显示只读状态和可选移除操作。
- loading：Modal 骨架列表 x5，保持标题和关闭按钮可见。
- empty：该 zone 无收藏集时显示 EmptyState + 内联新建入口。
- error：加载失败显示内联错误和重试按钮，同时 Toast 报错。
- success：添加/移除/新建成功后行内状态即时更新 + 弹窗内通知；不强制关闭 Modal。
- disabled：当前用户未登录、信誉不足、内容不可收藏、请求进行中时相关按钮 disabled。
- busy/creating：添加/创建/移除请求在途，阻止背板点击/Esc 关闭，直到请求落定。
- search：收藏集数量超过 10 时显示搜索框；无匹配结果显示局部 EmptyState。

**核心交互与焦点顺序**
- 打开后焦点落在关闭按钮或标题后的搜索框；关闭后焦点返回触发按钮。
- 焦点顺序：关闭 -> 搜索 -> 收藏集列表项 -> 已添加项移除按钮 -> 新建入口 -> 取消。
- 点击未添加项：调用添加接口；点击已添加项的移除按钮：使用 `item_id` 调用移除接口。
- 内联新建：展开标题、描述、公开开关和创建按钮；创建成功后新集合进入列表并可直接添加当前内容。
- 键盘：`ArrowDown/ArrowUp` 可在列表项内移动焦点（可选），`Enter/Space` 执行当前主操作，Esc 关闭（busy 中除外）。

**可访问性**
- Modal 使用 `role="dialog"`、`aria-modal="true"`、`aria-labelledby`；移动 Sheet 同样保持 dialog 语义。
- 所有按钮和列表项主操作触控目标不小于 44px。
- 已添加、公开/私有状态不能只靠颜色；使用文本、图标 aria-label 或 `aria-pressed`。
- 正文对比度不低于 4.5:1；disabled 状态即使降低透明度也需保留可读说明。

**i18n key namespace**
- 建议 namespace：`collections.picker.*`。
- 覆盖：`collections.picker.title`、`collections.picker.search.*`、`collections.picker.actions.*`、`collections.picker.create.*`、`collections.picker.states.*`、`collections.picker.errors.*`、`collections.picker.a11y.*`。
- 不硬编码“已添加/新建/公开/私有”等可见文案。

**与现有组件关系**
- 由 `ContentDetail`/`ReactionBar` 触发；成功后可通知父级刷新收藏状态。
- 可复用 `ConfirmModal` 做移除确认，但不要在 Modal 中再嵌套卡片容器。
- 与 `CollectionCard` 只共享收藏集摘要数据，不复用展示卡片布局。

**Playwright 截图检查点**
- `screenshots/community-collections-picker-desktop.png`：PC Modal，包含搜索、已添加、未添加和新建入口。
- `screenshots/community-collections-picker-mobile.png`：移动 Sheet，列表滚动和底部操作可见。
- 交互检查：只列同 zone 收藏集、contains_item 状态、创建后添加、移除使用 item_id、无重复请求。

## Component: DownloadButton 下载按钮（Task 121）

**Key Constraints**
- 信誉分 < 3 用户：下载按钮 disabled，hover tooltip 提示「信誉分不足」。
- 封禁用户：下载按钮 disabled，tooltip 提示「账号已被封禁」。
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- 绝无 box-shadow（Indigo 扁平风），使用 1px border。

**Props 接口**
```ts
interface DownloadButtonProps {
  className?: string;
  contentId: number;
  contentTitle: string;
  contentType: string;
  isDisabled?: boolean;
  disableReason?: string;
  onDownloadComplete?: () => void;
}
```

**视觉结构**
- 按钮: `<button className="inline-flex items-center gap-2 px-4 py-2 border border-border-default rounded-md bg-canvas-default text-sm font-medium hover:bg-canvas-subtle transition-colors">`
- 图标: `<Icon name="download" className="w-4 h-4" />`
- 文字: "下载" 或 content_type 对应的文字（如 "下载乐谱"）

**尺寸规范**
- 按钮高度: `h-9` (36px)
- 内间距: `px-4 py-2`
- 字号: `text-sm` (14px)
- 图标: `w-4 h-4` (16px)

**状态变体**
- default: `bg-canvas-default text-foreground border-border-default`
- hover: `hover:bg-canvas-subtle hover:border-border.emphasis`
- active: `active:bg-canvas-subtle scale-95`
- disabled: `opacity-50 cursor-not-allowed`，hover 显示 tooltip 提示原因
- loading: Spinner 替换图标，文字变为 "下载中..."

**暗色模式适配**
- 全局切换暗色类后组件自动映射 token 变量。

**关键交互**
- 点击 -> 调用 `GET /api/v1/contents/:id/download` -> 获取 OSS 签名 URL -> 触发浏览器下载
- 下载完成后 `download_count + 1`（异步，不影响用户操作）
- 信誉分不足时按钮 disabled + tooltip 显示「信誉分不足，无法下载」

## Component: LoadingSpinner 加载旋转器

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- 行内使用，不占据额外块级空间。
- 颜色继承当前文字色。

**Props 接口**
```ts
interface LoadingSpinnerProps {
  className?: string;
  size?: 'sm' | 'md' | 'lg';
  color?: 'foreground' | 'muted';
}
```

**视觉结构**
- `<svg className="animate-spin" width={size} height={size}>` + `<circle>` 描边动画
- 默认 `text-foreground`，轻量场景用 `text-muted-foreground`
- 尺寸: sm 16px / md 20px / lg 28px

**状态变体**
- default: 正常旋转动画。
- 无 hover/active/disabled 状态（装饰性元素）。

## Component: SkeletonCard 骨架屏卡片

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；SkeletonCard/Detail 镜像带边框最终面板时使用 elevation 1。
- 仅用于内容加载占位，不可交互。
- pulse 周期为 1.6s；`prefers-reduced-motion: reduce` 下静止。

**Props 接口**
```ts
interface SkeletonCardProps {
  className?: string;
  zone?: 'original' | 'fanwork';
  count?: number; // 占位卡片数量，默认 1
}
```

**视觉结构**
- 外层容器: `<div className="rounded-lg border border-border bg-card p-4 shadow-sm">`，`shadow-sm` 映射到 elevation 1。
- 封面区: `<div className="rounded-lg bg-canvas-subtle animate-[pulse_1.6s_ease-in-out_infinite] motion-reduce:animate-none" />`
- 信息区: `p-3 space-y-2`
  - 标题行: `<div className="h-4 bg-canvas-subtle rounded-sm w-3/4 animate-pulse" />`
  - 描述行: `<div className="h-3 bg-canvas-subtle rounded-sm w-1/2 animate-pulse" />`

**尺寸规范**
- 二创区: 封面固定 3:4 比例
- 原创区: 封面最小高度 150px，无固定比例

## Component: Toast 消息提示

**Key Constraints**
- 位置固定右上角，z-50。
- 自动消失 4s，支持手动关闭。
- Toast 是浮层反馈，使用 elevation 3 并保留 1px status border。
- success/error/warning/info 复用 green/rose/orange/blue 标签柔和背景与前景 token，不引入任意 Tailwind 色常量。

**Props 接口**
```ts
interface ToastProps {
  id: string;
  type: 'success' | 'error' | 'info' | 'warning';
  message: string;
  duration?: number;
  onClose: (id: string) => void;
}
```

**视觉结构**
- 容器: `<div className="flex items-start gap-3 rounded-lg border bg-card p-3 text-sm shadow-md">`，`shadow-md` 映射到 elevation 3。
- 图标: type 对应图标（success=check-circle, error=x-circle, info=info, warning=alert-triangle）
- 文字: `flex-1 text-foreground`
- 关闭按钮: `<button className="text-fg-muted hover:text-foreground">`，含本地化可访问名称和 coarse-pointer 44px 目标。

**状态变体**
- success: `--tag-green-bg` / `--tag-green-fg`
- error: `--tag-rose-bg` / `--tag-rose-fg`
- info: `--tag-blue-bg` / `--tag-blue-fg`
- warning: `--tag-orange-bg` / `--tag-orange-fg`
- 入退场动效: 200ms opacity + horizontal translate；reduced-motion 下只保留即时显隐。
- 移动端容器左右各 16px 且不超过 viewport；桌面最大宽度 384px。

## Component: Footer 页脚

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- 页脚内容：版权信息 + 可选链接。

**Props 接口**
```ts
interface FooterProps {
  className?: string;
}
```

**视觉结构**
- 外层容器: `<footer className="border-t border-border bg-canvas-default py-8 px-4">`
- 内部: 居中容器 `max-w-7xl mx-auto text-center`
- 版权文字: `<p className="text-sm text-fg-muted">` © OmniCraft 2026
- 可选链接行: `flex justify-center gap-6`，链接使用 `text-sm text-fg-muted hover:text-foreground`

**暗色模式适配**
- 全局切换暗色类后 token 自动映射。

## Component: StatsCard 统计卡片

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none，使用 1px border。
- 仅用于数据概览页面（/studio/overview, /studio/followers）。

**Props 接口**
```ts
interface StatsCardProps {
  className?: string;
  label: string;
  value: number | string;
  change?: number; // 环比变化百分比，正数增长负数下降
  icon?: React.ReactNode;
  isLoading?: boolean;
}
```

**视觉结构**
- 外层容器: `<div className="border border-border-default rounded-md bg-canvas-default p-4">`
- 图标区: 左侧/上方图标 `text-fg-muted w-8 h-8`
- 数值: `<p className="text-2xl font-semibold text-foreground">`
- 标签: `<p className="text-sm text-fg-muted">`
- 变化百分比: 正数 `<span className="text-green-600 text-xs">↑ +N%</span>`，负数 `<span className="text-destructive text-xs">↓ -N%</span>`

**状态变体**
- default: 数值 + 标签 + 可选变化率。
- loading: `<div className="h-8 w-20 bg-canvas-subtle rounded-sm animate-pulse" />` 占位数值。

## Component: NotificationBell 通知铃铛

**Key Constraints**
- 位置：Header 右侧，用户菜单前。
- 5 分钟轮询 `GET /api/v1/notifications/unread-count`。
- 可选 SSE 实时推送连接。

**Props 接口**
```ts
interface NotificationBellProps {
  className?: string;
  unreadCount: number;
  onClick: () => void;
}
```

**视觉结构**
- 按钮容器: `<button className="relative p-2 text-fg-muted hover:text-foreground transition-colors">`
- 铃铛图标: `<Icon name="bell" className="w-5 h-5" />`
- Badge 容器: `<span className="absolute -top-0.5 -right-0.5 flex items-center justify-center min-w-[18px] h-[18px] px-1 rounded-full bg-destructive text-[11px] font-medium text-white">`
- Badge 逻辑: `unreadCount > 0` 显示，`> 99` 显示 `99+`

**响应式行为**
- 移动端无变化（固定显示在 Header 右侧）。

## Component: SortSelect 排序选择器

**Key Constraints**
- 遵守全局 Indigo 三档层级规则；本节未声明 elevation，故该表面保持 shadow-none。
- **共享自定义排序控件（#64 决策 5 / 审计问题 13 权威，替换三处原生 select）**：二创区（`/`）、原创区（`/original`）、IP 库（`/ips`）统一复用本组件；由 trigger + 定位 listbox/menu 构成，不使用原生 `<select>`（原生平台弹出会覆盖触发本体且无法定位）。
- 支持键盘导航、focus 返回、外部点击与 Esc 关闭、sticky 工具栏堆叠（z-index 处理）与视口碰撞处理；跨平台不要求像素一致的弹层位置，优先可用性与视觉质量。
- 所有选项与触发控件有可访问名称；打开后焦点进入 listbox，Esc 关闭并把焦点返回 trigger。

**Props 接口**
```ts
interface SortSelectProps {
  className?: string;
  value: string;
  options: { value: string; label: string }[];
  onChange: (value: string) => void;
  ariaLabel: string;   // 可访问名称（i18n）
}
```

**视觉结构**
- 外层容器（trigger）: `<button role="combobox" aria-haspopup="listbox" aria-expanded="false" className="inline-flex items-center gap-2 border border-border-default rounded-md bg-canvas-default px-3 py-1.5 text-sm text-foreground focus:outline-none focus:ring-2 focus:ring-accent-emphasis">` — 显示当前选项 label + lucide `ChevronDown`
- 弹层: `<ul role="listbox">`，定位在 trigger 下方，`--elevation-3` 浮层阴影 + 1px border + `rounded-md`；打开时不得遮挡 trigger 本体（视口碰撞时向上翻转）
- 每个选项: `<li role="option" aria-selected={value===option.value}>`，当前选项用 accent-subtle 背景 + accent-emphasis 文字
- 在 sticky 工具栏内使用时，弹层 z-index 高于工具栏其余内容

**状态变体**
- default: 显示当前选中选项。
- open: `aria-expanded=true`，弹层可见，焦点在 listbox 内；ArrowUp/ArrowDown 移动，Home/End 到首尾，Enter/Space 选择并关闭，Esc 取消并返回 trigger。
- focus: `ring-2 ring-accent-emphasis`。
- disabled: `opacity-50 cursor-not-allowed`（无选项或页面禁用）。

## Component: AttachmentPreview 附件预览分发

详情页附件区的统一预览入口（#688）。主路由 = 附件持久化 `file_type` → 族群内 subtype 按扩展名 → MIME 辅助；无查看器的族群回落下载卡（story 10）。

**布局**
- 垂直堆叠容器，占满详情主栏宽度；每个附件一张卡，`gap-3`。
- 卡片基底：`rounded-lg border border-border bg-card p-4`，行内 `flex items-center justify-between gap-3`。

**状态变体**
- scan-card（扫描门拦截）：`data-testid="attachment-scan-card"`；ShieldAlert 图标 + 扫描状态文案（content.preview.scanStatus.*）+ 右侧下载入口（allow_copy 时）。scannable 族群非 clean（含 not_required 接线异常、pending/scanning/manual_review/blocked/failed/legacy_unscanned）一律此态，与下载门同源同判。
- entry（#722 预览入口卡，document/model3d/audio 三族群且有签名 URL 的默认态）：`data-testid="attachment-preview-entry"`；族群图标（FileText/Box/Music）+ 族群标签 + 原始文件名 + 大小（MB，两位小数）+「预览」按钮（`data-testid="attachment-preview-button"`，primary 药丸）+ 下载入口（allow_copy 时）。默认不请求预览字节；点击后才挂载对应查看器（组件内 `active` 状态机，一旦激活不回退）。
- viewer：点击 entry 后按族群挂载——document → DocumentViewer（懒加载）、model3d → ModelViewer（懒加载）、audio → AudioPlayer。
- download-card（无查看器/缺 URL/.mtl）：FileWarning 图标 + 原始文件名（历史行回退类型标签）+ 大小（MB，两位小数）+ 下载按钮，`data-testid="attachment-download-card"`。

## Component: AudioPlayer 音频播放器

音频附件的内置播放器（#722）：SoundCloud 式紧凑条，底层原生 `<audio>`（preload=metadata，不引新依赖）；经 AttachmentPreview 预览入口点击后挂载。

**布局**
- 卡片基底 `rounded-lg border border-border bg-card p-4 w-full`（移动端全宽自适应），`data-testid="audio-player"`。
- 上行：圆形播放/暂停钮（`h-9 w-9 rounded-full bg-primary`，Play/Pause 图标）+ 右侧文件名（truncate）+ 时间行 `当前 / 总时长`（`data-testid="audio-time"`，m:ss；未知时长显加载中文案）。
- 下行：进度条 `h-1.5 rounded-full bg-muted`，已播段 `bg-primary`；`role="slider"` `tabindex=0`（←/→ ±5s、Home/End），点击/拖动 seek（pointer capture）。

**交互合同**
- 卸载/切换附件：暂停 + 移除 src + load() 释放资源；StrictMode 双挂载时 effect 重挂载显式恢复 src。
- 错误态：AlertTriangle +「预览加载失败」+ 下载入口（与其他查看器错误卡同形）。

## Component: DocumentViewer 文档查看器

docx = mammoth → DOMPurify 严格 sanitizer → 富文本渲染；xlsx = exceljs 只读网格 + 多 sheet 页签；csv = 文本解析同网格。全站首个 `next/dynamic` 用例（`ssr:false`），重依赖不进主包。

**布局**
- docx：`prose prose-sm max-w-none rounded-lg border border-border bg-card p-4`；图片 `max-w-full`。
- 网格：`overflow-x-auto` 表格容器；sheet 页签药丸（`role="tablist"`，选中 `bg-primary text-primary-foreground`）；首屏 100 行，"已显示 x/y 行" 按页加载。
- 错误/降级/加载态均为单行卡片（图标 + 文案 + 右侧下载入口）：loading = Loader2 旋转；degraded = FileText +「文件较大，暂不提供在线预览」；error = AlertTriangle（destructive）+「预览加载失败，可下载后查看」。三态保留下载入口（story 9）。

**安全合同**
- 渲染前双重净化：DOMPurify 白名单（标签/属性/URI 协议，禁 script/style/iframe/object/embed/link/meta，禁 data-* 属性）+ DOMParser 后处理（img src 仅接受内嵌 `data:image/*`，外链资源剥除；a 补 rel 并中和危险 href）。
- 预算合同：`document_preview_max_mb`（压缩体积，默认 10MB）+ 解析规模上限（xlsx 200k cells、docx 2MB HTML）；超限走 degraded，不在浏览器解析。

## Component: ModelViewer 3D 模型查看器

three.js 精确锁版 + OrbitControls + 自动居中 fit-to-view + XY 底面网格 + 三视图按钮（#689）。独立懒分块（next/dynamic ssr:false），three 全家桶不进主包。

**布局**
- 画布：`h-80 w-full overflow-hidden rounded-lg border border-border bg-card`，`role="img"` + aria-label（文件名）；底行左侧视图按钮组（`role="group"`）右侧下载入口。
- 视图按钮药丸：orbit/front/side/top，选中 `bg-primary text-primary-foreground`，`aria-pressed`。

**坐标合同（唯一权威）**
- 统一 Z-up、XY=build plate；GridHelper 旋到 XY 平面、置于 bbox 底面之下。
- Top=+Z / Front=-Y / Side=+X；三视图用正交机位（禁用 orbit 交互），自由旋转为透视机位（阻尼 + 滚轮缩放）。
- 俯视图 up 用水平轴 (0,1,0)（观察方向与 +Z up 平行时确定朝向）；其余视图维持 Z-up。
- 正交 frustum 随容器宽高比同步（垂直基准半幅 = radius×1.4，水平按比例），resize/比例变化不失真（#722）。

**场景句柄合同（#722）**
- `SceneHandle = { setView(view), dispose() }`：切换机位与销毁分离；裸函数（含清理函数）被 `asSceneHandle` 运行时守卫拒绝（历史缺陷：清理函数被误存为视图控制器，按钮 `.apply` 命中 Function.prototype.apply 执行卸载 → 切视图空白）。
- 画布 CSS 尺寸由 `setSize` 写 style（DPR 2 下不再按物理像素当 CSS 尺寸渲染）。

**状态变体**
- loading：Loader2 + 百分比进度。
- degraded：FileText +「文件较大，暂不提供在线预览」+ 下载入口（预算合同：model3d_max_preview_mb / model3d_max_triangles / gcode_max_lines，解析前估计规模，超限不渲染）。
- error：AlertTriangle（destructive）+ 失败文案 + 下载入口。
- ready：画布 + 视图按钮 + 下载。

**族群合同**
- stl/obj/ply/3mf/gcode 五格式预览；.mtl 落下载卡不预览（V1 无 OBJ+MTL 材质匹配——OSS key 随机化使 basename 匹配不可实现）。
