# OmniCraft 设计系统

> 版本 3.0 | 2026-09-02 | SP-12 UI 精细化批次（U-01 规范定稿）：分层画布 / 控件高度三档 / 形状语义 / 统一筛选选中态 / 150ms 动效；FIX-05 dark token 裁决并入定稿（token 落地换血由 U-02 执行，差异清单见 `docs/working/2026-09-02-u02-token-diff-list.md`（本地证据，未入库））

## 设计参考

- **小红书**: 纯白背景、无边框瀑布流、图文卡片
- **Bilibili**: 侧边栏分类导航、顶部极简导航
- **GitHub**: 高信息密度、扁平设计、1px 边框

## 核心原则

1. **三档细腻层级** — 静态卡片/面板、悬浮反馈、浮层分别使用 elevation 1/2/3；阴影必须配合 1px 边框，不单独承担分隔
2. **1px 边框** — 扁平基因不变，通过 `border-border` 分隔；交互态可提升为 `border-strong`。**局部例外（#750，2026-10-01）**：Agent 工作台回合级折叠组件族——思考内容框、工具步骤列表框、本轮详情内容框、引用卡外框四类主框及其折叠头胶囊（AgentMetaPill）统一 **1.5px `border-border-strong` + `bg-canvas-default`**（与页面默认底同色，靠边框分层，无浮起感）；范围外维持 1px：卡片内部徽标、侧栏壳层分隔线、错误卡、消息气泡、全站其余组件，及 #720 键盘焦点 1px 细描边
3. **分层画布** — 亮色：画布 `#F5F5F5` + 卡片/弹层纯白 `#FFFFFF` + 1px `#E8E8E8` 描边；暗色：卡片族不动（`#0D1117`），画布退深至 `#010409`。「卡片不动、画布退一档」对称分层，内容区与页面底一眼可分
4. **极简滚动条** — 3px 宽，默认透明，hover 半透明
5. **圆角与形状语义** — `rounded-lg` (8px) 为默认，操作控件与卡片同档；矩形 = 操作控件，药丸 `rounded-full` = 筛选选择与信息标签（见组件规范「形状语义」）

---

## 设计令牌

### 颜色

| Token | Light | Dark | 用途 |
|-------|-------|------|------|
| `--background` | `#F5F5F5` | `#010409` | 页面画布背景 |
| `--foreground` | `#18181B` | `#E6EDF3` | 主文字色 |
| `--primary` | `#4F46E5` | `#4F46E5` | 主色调/CTA（白字双主题 6.29:1 ≥AA；FIX-05 裁决 dark 不再用 #6366F1 底配白字） |
| `--secondary` | `#F5F5F5` | `#161B22` | 次要背景 |
| `--muted` | `#F5F5F5` | `#161B22` | 柔和背景 |
| `--muted-foreground` | `#52525B` | `#848D97` | 次要文字 |
| `--border` | `#E8E8E8` | `#30363D` | 边框色 |
| `--destructive` | `#E11D48` | `#F87171` | 错误/危险 |
| `--accent-hover` | `#4338CA` | `#4338CA` | 主色交互态（白字 7.90:1 ≥AA；「加深一档」双主题对称，dark 禁用 #818CF8 底配白字——仅 2.98:1） |
| `--ring` | `#4F46E5` | `#6366F1` | 聚焦环（非文本指示，dark 对画布 4.24:1 ≥3:1） |
| `--border-strong` | `#D4D4D8` | `#444C56` | hover/active 强边框 |
| `--border-destructive` | `#E11D48` | `#F87171` | 错误/危险边框 |

### 标签颜色

| Tag | Light BG | Light FG | Dark BG | Dark FG |
|-----|----------|----------|---------|---------|
| blue | `#EEF2FF` | `#4F46E5` | `#6366F11A` | `#A5B4FC` |
| green | `#ECFDF5` | `#059669` | `#0596691A` | `#6EE7B7` |
| purple | `#F5F3FF` | `#7C3AED` | `#7C3AED1A` | `#C4B5FD` |
| orange | `#FFFBEB` | `#D97706` | `#D977061A` | `#FCD34D` |
| rose | `#FFF1F2` | `#E11D48` | `#E11D481A` | `#FDA4AF` |
| sky | `#F0F9FF` | `#0284C7` | `#0284C71A` | `#7DD3FC` |

### 自定义 Token

| Token | Light | Dark | 用途 |
|-------|-------|------|------|
| `--canvas-default` | `#F5F5F5` | `#010409` | 画布/通栏容器背景（Header、侧栏等；卡片面用 `--card`） |
| `--canvas-subtle` | `#F5F5F5` | `#161B22` | 微妙背景（TabsList、secondary hover） |
| `--border-default` | `#E8E8E8` | `#30363D` | 默认边框 |
| `--fg-muted` | `#52525B` | `#848D97` | 柔和前景 |
| `--accent-emphasis` | `#4F46E5` | `#818CF8` | 强调色（dark 提亮为 #818CF8，对暗卡片 #0D1117 为 6.34:1 ≥AA；FIX-05 裁决） |
| `--accent-subtle` | `#EEF2FF` | `#6366F11A` | 柔和强调色（筛选选中态底色） |

### 布局 Token

| Token | 值 | 用途 |
|-------|-----|------|
| `--sidebar-w` | `228px` | 侧边栏展开宽度 |
| `--header-h` | `52px` | 顶部导航高度 |
| `--max-w` | `1440px` | 内容最大宽度 |

### 间距

间距只使用 4px 基线上的批准值；页面或组件不得再引入 10px、18px 等任意间距。

| 用途 | 值 | 约束 |
|------|-----|------|
| 卡片内边距 | `12px` | `p-3` |
| 区块内边距 | `16px` | `p-4` |
| 详情卡内边距 | `20px / 24px` | 按信息密度选一档 |
| 页面 gutter | `16px (mobile) / 24px (desktop)` | 不随弹性轨道分散 |
| 网格 gap | `16px` | 所有断点保持一致；P-01 已批准的 `/ips` 页面在 ≤700px 使用 12px gap（页面级例外，其他网格不适用） |
| 区块间距 | `24px / 32px` | 同层级保持一致 |

### 高度体系（控件三档）

| 档位 | 高度 | Tailwind | 适用 |
|------|------|----------|------|
| 紧凑 | `28px` | `h-7` / `min-h-7` | 工具栏、卡片内次级动作、密集列表行内动作 |
| 常规 | `36px` | `h-9` / `min-h-9` | 默认按钮、输入框、下拉、搜索框 |
| 表单与主 CTA | `44~48px` | `min-h-11` ~ `h-12` | 发布/提交等表单控件与页面级主 CTA；44 为标准值，48 仅限页面 hero 主 CTA |

- **硬规则：同排控件同高** — 同一水平行内的按钮、输入框、下拉、筛选等可操作控件必须取同一档高度；信息标签（TagBadge）与纯文本不在此列，但同排呈现时不得与操作控件形成参差。
- 筛选药丸取 44px 触控高度（`min-h-11`），见组件规范「筛选选择控件」。
- icon-only 按钮取所在档位的同尺寸正方形；coarse pointer 下保持 44px 触控目标。

### 圆角

| Token | 值 | 用途 |
|-------|-----|------|
| `--radius-sm` | `3px` | 小元素（checkbox） |
| `--radius-md` | `8px` | 按钮/输入框/下拉（操作控件，与卡片同档） |
| `--radius-lg` | `8px` | 卡片/容器 |
| `--radius-xl` | `12px` | 大卡片 |
| `--radius-full` | `9999px` | 标签/药丸（筛选选择与信息标签） |

`rounded-2xl`、`rounded-3xl`、`rounded-4xl` 仅作为迁移兼容别名映射到 `--radius-xl`，不得扩展新的视觉圆角档位。

### 字体

| Token | 值 |
|-------|-----|
| `--font-sans` | `-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif` |
| `--font-mono` | `'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace` |

### 字阶

| 用途 | 字号 / 字重 / 行高 |
|------|--------------------|
| 详情页标题 | `24px / 600 / tight` |
| 区域标题 | `20px / 600 / normal` |
| 卡片/区块标题 | `14px / 500 / normal` |
| 正文 | `16px / 400 / relaxed` |
| 作者、meta、标签 | `12px / 400 / normal` |
| 侧栏小节标签 | `12px / 600 / uppercase / tracking-wider` |

只允许 12/14/16/20/24px 五档正文与标题字号；紧凑指标数字例外必须在对应组件规格中登记。

### 微阴影

| Token | Light | Dark | 用途 |
|-------|-------|------|------|
| `--elevation-1` | `0 1px 2px 0 rgb(24 24 27 / 0.05)` | `0 1px 2px 0 rgb(0 0 0 / 0.30)` | 静置卡片、面板 |
| `--elevation-2` | `0 4px 12px -2px rgb(24 24 27 / 0.10), 0 2px 4px -2px rgb(24 24 27 / 0.05)` | `0 4px 12px -2px rgb(0 0 0 / 0.50), 0 2px 4px -2px rgb(0 0 0 / 0.30)` | hover 升起 |
| `--elevation-3` | `0 12px 32px -8px rgb(24 24 27 / 0.14), 0 4px 8px -4px rgb(24 24 27 / 0.06)` | `0 12px 32px -8px rgb(0 0 0 / 0.60), 0 4px 8px -4px rgb(0 0 0 / 0.40)` | Dropdown、Drawer、Modal |

用于“升起”层级反馈的 hover 只允许 transform、border 与 shadow 过渡，不得造成布局位移；按钮、链接、选中态仍可按语义 token 进行颜色/背景过渡。`prefers-reduced-motion: reduce` 下禁用缩放、位移和脉冲。

### 动效（全站统一）

- 交互过渡统一 **150ms** transition（颜色/背景/边框/阴影）；Modal/Sheet 开合维持 300ms 不变。
- `active:scale` 按压缩放**仅保留页面级主 CTA**；其余按钮 active 反馈用颜色/边框变化，不用缩放。
- hover 维持「加深一档」现行规则（token 层 `--accent-hover` / `--border-strong`）。
- reduced-motion 下禁用缩放、位移与脉冲（既有规则不变）。

### 落地页（Persuade 面）动效豁免（2026-10-09 #853 定档，Q3 条款）

- **适用范围**：仅访客落地页路由组（`frontend/app/(landing)/`，即未登录态 `/` 的叙事面）；社区页面、创作者工作室等一切应用内（Operate 面）表面**不适用本节**，仍受「动效（全站统一）」约束。
- **豁免的动效类型**：入场揭示（滚动入视口渐显/上浮）、背景视差与 Ken Burns 缓动、章节转场、演示窗/机制卡的循环演示动画。本面不受 150ms 克制基线与「压缩仅限主 CTA」限制。
- **硬性约束（两条均不可让渡）**：
  - `prefers-reduced-motion: reduce` 下**全降级为即时完整可见**：入场揭示直接呈现终态、循环动画冻结于代表性帧、视差/转场/位移全部停用，不残留任何滚动劫持感；
  - **禁止滚动劫持——滚动永远属于用户**：滚动事件不得被拦截或消费；整屏 scroll-snap 只允许随落地页挂载期生效（卸载即移除、社区页面零残留），窄屏与低视口必须允许自然滚动读完全部内容。

---

## 组件规范

### 形状语义（全站统一）

- **矩形（8px 圆角）= 操作控件**：按钮、输入框、下拉、搜索框。
- **药丸（`rounded-full`）= 选择与信息**：筛选/类目选择控件、TagBadge、状态徽标。
- 同一概念控件不得出现两套形态；筛选类控件一律用药丸（见「筛选选择控件」），操作按钮一律用矩形。

### 焦点反馈分级（2026-09-28 FT-1 立档；2026-09-30 #720 修订为三层框架，全站规则）

三层框架（用户立场：**有且只有筛选/状态类组件保留选中态**）：

- **层 1 · 鼠标点击零粗环**。交互组件（对话/Agent 区、弹层抽屉、全局公共区）不使用任何「点击即出」的 `focus:ring-*`/outline 声明；鼠标反馈一律由 hover/active 背景微变表达。机制注：`:focus-visible` 匹配由浏览器启发式决定（非规范强制恒匹配），文本输入类与原生 select 的表现在浏览器/系统间有差异——按目标浏览器实测区分 CSS focus 样式、UA outline 与系统菜单高亮，不假定恒匹配。
- **层 2 · 键盘可及性 = 1px 细描边**。所有交互组件（含 `ui/button.tsx` 全站 Button 基座）的键盘焦点指示统一为 `focus-visible:ring-1 focus-visible:ring-ring`（无 ring-offset；1px 形态为设计选择，WCAG 2.4.7 要求焦点可见而非描边形态）。亮暗两主题下均须可见。
- **层 3 · 选中态（状态承载）只留筛选/状态类**。筛选药丸、勾选框、开关、tab、深度思考开关、会话列表项、发布品类格等保留既有选中表达（背景/边框/实底）；其余组件（参考来源按钮、思考/工具/角标折叠头、消息动作、代码复制钮等）不设选中环，激活/选中用背景微变表达。
- **select 展开态**：边框微加深（`focus:border-border-strong focus:outline-none`），键盘 1px 细描边兜底；无样式原生 select 一律接此软基座（UA 直角环清零）。OS 原生展开菜单的系统级高亮（如 macOS select 展开项）是系统行为，不在治理范围。
- **禁止项**：`ring-accent`（裸色，亮色近白的隐形坏环——以全仓 grep 清零为准，不含 ring-accent-emphasis）；非常规 ring 粗细（ring-3/ring-1 选中环）；「状态即环」的选中表达（选中用背景/边框）。
- skip-link 等:help 无障碍焦点样式不受本规则影响。

### 按钮 (Button)

- 5 种变体: `default` (primary 色), `outline`, `secondary`, `ghost`, `destructive`
- 圆角 `rounded-lg` (8px)，与卡片同档；操作按钮不用药丸形
- 高度三档：紧凑 28 (`h-7`) / 常规 36 (`h-9`) / 表单与主 CTA 44-48（`min-h-11`~`h-12`）；**同排控件同高**（见「高度体系」）
- `active:scale` 按压缩放仅限页面级主 CTA；其余 active 用颜色/边框反馈
- Primary 按钮使用 `bg-primary text-primary-foreground`
- Hover: 加深一档亮度（`--accent-hover`，双主题白字 ≥AA）
- Disabled: `opacity-50 cursor-not-allowed`
- Focus: 键盘 `focus-visible` 出 `ring-1 ring-ring` 1px 细描边（#720 起 Button 基座同步降级，无 offset；见「焦点反馈分级」层 2）

### 卡片 (Card)

- 背景 `bg-card`，首选用 1px `border-border`
- **原创区**: 无边框 (`border-0`)，图片优先，hover 时微上移
- **二创区**: 1px 边框，信息密度高
- 静态面板可使用 elevation 1，hover 使用 elevation 2；无边框原创卡只在 hover 时使用 elevation 2
- 圆角 `rounded-lg`

### 输入框 (Input)

- 1px `border-input`，聚焦时仅边框加深到 `border-strong`（无 ring、无背景变化；分级规则见「焦点反馈分级」）
- 圆角 `rounded-lg` (8px)
- 高度：常规 36px；表单内取 44-48px 并与提交按钮同高（同排同高硬规则）
- Placeholder: `text-muted-foreground/60`

### 侧边栏 (Sidebar)

- 宽度 228px（展开）/ 48px（折叠）
- 折叠动画: `transition-all duration-200`
- 折叠时仅显示图标，hover 显示 tooltip
- 热门内容区折叠时隐藏
- 折叠状态存储于 localStorage

### 标签 (TagBadge)

- 6 种颜色: blue, green, purple, orange, rose, sky
- 圆角 `rounded-full`（信息标签，形状语义见上）
- 可选 remove 按钮

### 筛选选择控件（FilterPills 形态基准）

> **裁决更替记载（2026-09-07 SP-14 O1a，用户确认）**：本节基准取代 SP-12 批次（2026-09-01）「IP 库现有效果即基准 = 44px 触控高度（`min-h-11`）+ Check 勾号图标」的旧裁决；旧形态自 #414 起不再是任何页面的合法形态。两者不得并存引用。

- 形态：药丸 `rounded-full`、**紧凑高度档（`px-3.5 py-1.5`，约 28px，即二创首页原基准）**、无勾号图标；容器默认横向滚动（溢出不换页布局），侧栏窄容器可传 `wrap` 换行堆叠；`aria-pressed` 表达选中。
- **选中态基准（全站唯一，零新 token）**：`bg-accent-subtle` 浅底 + `text-accent-emphasis` 文字 + 1px 主色描边（`border-accent-emphasis`）+ semibold。可及性四线索 = 底色 + 描边 + 字重 + `aria-pressed`（不依赖图标，满足「不只靠颜色」）。
- 未选中态：透明底/透明描边 + `text-muted-foreground`；hover `bg-muted` + `text-foreground`。
- 切换交互：**就地切换 + URL query 同步**（`router.replace`，不滚动不跳页）。选择模式由组件 `selectionMode` 显式声明：`single`（可选 `clearable` = 点击已选中项清空）/ `multiple`（点击添加、再次点击移除、可清空）。
- 基准实现：共享 `FilterPills` 组件（`frontend/components/ui/filter-pills.tsx`，组件规格见 `design/ui-spec.md`）；全站筛选/类目选择（IP 库、原创区、二创首页、IP 详情内容/提案、搜索侧栏、Studio 发布表单、收藏集）一律复用，禁止新增本地拷贝。
- 特例（裁决 #3，2026-09-07）：管理后台下拉保持；时间/排序类下拉为信息密度控件不药丸化；TagBadge 为信息标签非选择控件，不在本基准范围。

### Modal / Popover / Dropdown

- 使用 elevation 3，并始终保留 1px 边框
- 背景叠加: `bg-black/50`
- 圆角 `rounded-lg`

---

## 交互模式

| 状态 | 规则 |
|------|------|
| **Hover** | `cursor-pointer` + 颜色/背景过渡 150ms |
| **Loading** | 骨架屏 (Skeleton) + 按钮内联 Spinner |
| **Error** | Toast (右上角 4s 自动消失) + 内联红字 |
| **Empty** | EmptyState 组件 (图标 + 标题 + 说明) |
| **Disabled** | `opacity-50 cursor-not-allowed` |

---

## 布局模式

### 公共页面布局

```
Header (sticky, h-[var(--header-h)])
├── Logo + Nav
├── Search
├── Publish Button (primary)
└── Notifications + User Menu

AppLayout (flex)
├── Sidebar (228px, collapsible)
└── Main Content
    ├── Zone Banner
    ├── Toolbar (filters + sort)
    └── Masonry Grid (4-3-2 columns)
```

### 管理页面布局

```
AdminLayout
├── Sidebar (228px, collapsible)
└── Main
    ├── Page Header
    └── Content Area (table/list/cards)
```

### Studio 页面布局

```
StudioLayout
├── StudioSidebar (228px, collapsible)
└── Main
    ├── Page Header + Stats
    └── Content Area
```

---

## 暗色模式检查清单

- [ ] 所有颜色使用 CSS 变量，禁止硬编码
- [ ] 卡片/容器使用 `bg-card` 而非 `bg-white`
- [ ] 文字使用 `text-foreground` / `text-muted-foreground`
- [ ] 边框使用 `border-border`
- [ ] 标签使用 tag 颜色变量
- [ ] 图标颜色随文字色变化
- [ ] Modal 遮罩层 `bg-black/50` (dark 可用 `bg-black/70`)
- [ ] 主按钮与选中态文字对比度 ≥4.5:1：dark `--primary` #4F46E5 白字 6.29:1；dark `--accent-emphasis` #818CF8 对暗卡片 6.34:1；**禁止白字配 #818CF8 底**（仅 2.98:1）
