<p align="center">
  <img src="./assets/readme/hero.zh-CN.svg" width="100%" alt="OmniCraft 万象工坊——二创社区平台，Agent 只引用服务端复核过的内容。右侧卡片是一份回答的示意图：保留两条引用，丢弃一条编造的引用。">
</p>

[![English](https://img.shields.io/badge/English-2f81f7?style=flat-square)](README.md)
[![简体中文](https://img.shields.io/badge/简体中文-d0d7de?style=flat-square)](README.zh-CN.md)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](./LICENSE)
[![Live](https://img.shields.io/badge/live-app.leeppp.online-2ea44f)](https://app.leeppp.online)

全民创意分享平台——以 IP 二创内容聚合为核心流量底座，Agent 自动化为增值能力，GitHub 式 PR 协同为社区护城河。

工程核心是在模块化单体后端（Go/Gin）上实现的单 Agent RAG 工作台：带权限过滤的检索、服务端引用复核、可降级检索与可靠异步处理。Web-only，本地可运行、本地可测试。技术栈：Next.js + Go/Gin + PostgreSQL（pgvector）+ Redis + 阿里云 OSS/Green。

**访问站点**：[app.leeppp.online](https://app.leeppp.online)。根路径 `/` 对匿名访客展示访客落地页、对登录用户展示二创分区页；`/fanworks` 为双身份均可访问的同一二创分区页，内容深链直接可达。启用 `features.guest_agent_enabled` 与 `agent.web_agent_enabled` 后，`/agent` 提供每设备累计三轮、会话保留七天的受限匿名体验；该功能出厂关闭，授权边界见 [ADR 0006](docs/adr/0006-guest-agent-limited-anonymous-surface.md)。

![线上站点的二创内容流：IP 分类侧栏、内容类型筛选与瀑布流内容卡片](docs/screenshots/live-home-2026-09-19.png)

## 为什么回答可信

内容问答必须同时满足相关性、版本一致性和权限边界。本项目的核心取舍：**把模型当成不可信建议源，而不是权限或事实源。**

<p align="center">
  <img src="./assets/readme/pipeline.zh-CN.svg" width="100%" alt="回答如何被约束：用户问题、带服务端固定工具注册表的 Agent ChatStream、search_content 三路召回经 RRF 融合、版本与代际复核、按访客可见性过滤、RevalidateCitations，最后输出 SSE citation 与 done 事件。">
</p>

- chunk 绑定 `content_id / content_version / chunk_key / index_version`，检索、融合、复核全程使用稳定 chunk identity；
- RRF 融合分数不可比的各路召回；前 20 个候选批量复核，不足时按排序逐个补位；
- citation 不向客户端暴露内部分数，客户端只消费服务端生成的 `content_id / title / zone / route / chunk_key`；
- SSE 只允许服务端定义的七类 typed 事件（`start / tool_status / delta / citation / usage / done / error`）：工具调用片段按 index 在服务端合并，一轮 provider stream 完成后才执行工具；
- 模型伪造 title/route/version/source 或 chunk key 时，输出前的 `RevalidateCitations` 直接丢弃；取消、provider 超时、存储错误使用稳定错误码，不把原始 `err.Error()` 泄漏给客户端。

## 用数据说话

检索质量在冻结语料上用真实 provider 实测，并连同测试条件一起报出。语料与查询集冻结（63 golden cases / 169 published contents·chunks / generation 2，corpus identity 与 golden-set checksum 固化），真实 MiniMax Chat + embo-01 Embedding 差分运行（2026-08-26）：

| 口径（K=10） | Recall@10 | MRR | nDCG@10 | citation precision | P95 |
| --- | ---: | ---: | ---: | ---: | ---: |
| 同 run chunk keyword baseline | 0.413 | 0.370 | 0.380 | — | — |
| **hybrid（keyword + pgvector + RRF）** | **0.492** | **0.437** | **0.450** | 0.170 | 164.8ms |

- visibility leak count `0`；degradation success rate `1.000`；
- K=20 对照（citation 0.162 / coverage 0.508）排除 Top-K 截断解释；
- 历史 253-content baseline（citation precision 0.913）经 provenance 审计判定语料快照不可恢复、口径（content 级 vs chunk 级）不可比——已如实废弃并重建可信口径，**不做「提升/回归」对比**。

Agent 答案实测（同冻结语料，2026-08-29，63 case 真实工具循环）：**55/63 answered、0 降级、0 provider 错误**；SSE first-token P50 2078ms / P95 8259ms；平均 3226 tokens/答案（为此修复 MiniMax 流式 usage 两个缺陷）；引用平均 4.2 条/答案、全部通过服务端复核。groundedness/relevance 使用确定性代理指标（对转述型模型饱和，judge 层为规划中的后续叠加），不作为质量结论。

### 每个 PR 都跑的门禁（SP-22）

检索层指标是纯 ID 对账（golden 集 vs 检索返回 ID），不调任何 provider，毫秒级跑完——因此它不该是「偶尔跑一次的报告」，而应是**每个 PR 都跑的门禁**。

- **PR 级零成本门禁**：`evals/thresholds.yaml` 定义 `minimums` / `maximums` / `integrity` 三段阈值，`backend/cmd/rag-gate` 对冻结快照执行断言，本地运行 < 0.1s；红绿双路径与 exit 2（配置错误）分流已实证；`integrity` 段校验快照非空与元数据完整，堵住「空快照假绿」。
- **离线分层拒答报告（显式启用）**：`cd backend && go run ./cmd/rag-gate -refusal-report -snapshot testdata/rag_pr_gate_snapshot.jsonl`（加 `-json` 输出纯 `rag-refusal-report-v1` JSON，含固定顺序的 `splits[].cells`；`-verbose=false` 仅关闭人类可读表格）只读取已跟踪快照（无需凭证/模型/数据库/原始回答），输出 dev/test/overall 四格计数与 source label/checksum；结构性无效输入或 invalid 行非零退出且不输出成功标记。该模式不评估阈值、不改变默认门禁判定。旧键 `correct_answer_rate` / `hallucination_rate` 分别表示**可答非拒答率** / **不可答非拒答率**，是终态状态代理，不得解读为答案正确率、事实幻觉率或生产效果。正反例与离线测试记录见 [`scripts/evals/README.md`](scripts/evals/README.md)。
- **196 条生成层基线**（`label=sp22-e1-baseline-dev`，hybrid=on / expansion=off / rerank=off，152/196 参与检索层）：context recall@10 0.9605、hit@5 0.9539、MRR 0.9138；拒答状态四格（可答 176 / 不可答 20）：可答非拒答率（旧键 `correct_answer_rate`）0.9545、over-refusal 0.0455、**不可答非拒答率（旧键 `hallucination_rate`）0.9000 为已定位观察项（未修复）**、不可答拒答率（旧键 `correct_refusal_rate`）0.1000。以上为状态代理，不代表答案正确性或事实幻觉。Ragas 口径生成层 harness（judge=DeepSeek，896 次判官调用 ≈1.41M token）：faithfulness 0.792 / answer relevancy 0.716 / context precision 0.662 / noise sensitivity 0.021。
- **judge 校准**：18 条 × 3 次重跑，faithfulness mean|Δ| 0.187、同侧率 82.4%、Pearson 0.808；answer relevancy Pearson −0.174——**据此禁用该指标的门禁资格**（仅保留观测）。真值为模型标注（非人类标注）。
- **归因网格**：8 配置首扫发现 `rrf_k` 与候选池大小为零灵敏度轴；rerank 是唯一全指标正贡献格（recall@10 0.9833→0.9917、MRR 0.9338→0.9833、延迟 +206ms）。

> **两套口径不得混用**：上一节差分口径 = current-v1 冻结语料 63 cases、真实 provider 运行（偏质量诊断）；本节快照口径 = 196 条 ID-based 零成本快照（偏回归门禁）。报数时必须说清是哪一套、什么配置、什么日期。评测草稿绝不自动进入冻结集，必须人工策展。

## 系统其余部分

<p align="center">
  <img src="./assets/readme/runtime-map.zh-CN.svg" width="100%" alt="运行时拓扑：Nginx、Next.js 与 Go API 到 PostgreSQL，Redis、阿里云 OSS 与 MiniMax LLM 作为旁路通道；下方异步通道从 outbox_events 经 relay 与 Redis Streams 到 cmd/worker，再写入 inbox 与投影，重试耗尽后进入死信流由管理端重放。">
</p>

完整技术架构设计见 [architecture.md](architecture.md) · 详细运行时图：[docs/architecture.png](docs/architecture.png)。

- **可靠异步（Transactional Outbox / Worker / Inbox / DLQ）** — 业务事务把状态变更与 `outbox_events` 同事务提交；relay 以 at-least-once 投递 Redis Streams；独立 `cmd/worker` 消费，`(consumer_group, event_id)` 数据库唯一约束保证幂等，指数退避重试，永久失败进 `omnicraft:dead-letter`，由管理端 replay。DB 内副作用用 `ConsumeInboxTx`（业务写入与 inbox completion 同事务）；外部副作用（审核、embedding）必须自身幂等。明确 **at-least-once**，不声称 exactly-once。本地故障演练覆盖重复投递、ACK 丢失、Redis 停启恢复、DLQ replay。
- **索引世代与降级** — 索引是可重建投影，不是业务真相源：rebuild 走 staging → validation → 原子切 alias → 提升 PostgreSQL `is_current`，失败保留旧世代可恢复；增量投影与 rebuild 互斥锁防并发。OpenSearch 不可用降级 PG keyword、embedding provider 失败降级 keyword-only，降级结果显式标记 source。
- **归档文件安全门** — Mod 压缩包先过应用层流式结构校验（路径穿越 / symlink / 加密条目 / 嵌套递归 / 解压配额，超限立即中断），再经 ClamAV worker 扫描进状态机与 append-only 审计；发布与下载双 clean-only gate，quarantine 对象即使被错误标记也永不签名下载。
- **全链路可观测** — OpenTelemetry W3C trace context 贯穿 HTTP → DB → LLM → SSE 与 Outbox → relay → Redis → Worker → Inbox（traceparent 进 outbox envelope）；`omnicraft-server` / `omnicraft-worker` 服务级命名。已捕获认证 MiniMax Chat 同步链路与异步 embedding 链路真实 trace，并通过 Collector 停机演练（观测丢失不影响业务健康路径）。

## 本地运行

### 前提条件

| 工具 | 版本要求 | 说明 |
|------|---------|------|
| Go | 1.26+ | 后端 API 服务（CI 精确固定 1.26.11，见 `.github/workflows/ci.yml`） |
| Node.js | 22+ | 前端 Next.js（CI 固定 Node 22；`engines` 声明最低版本策略） |
| pnpm | 9+ (或 npm 10+) | 前端包管理 |
| PostgreSQL | 16+ | 需 pgvector ≥ 0.7 |
| Redis | 7+ | 缓存与会话 |
| Rust | 1.75+ | 仅 Tauri 客户端需要 |

本地满足「最低版本」即可；CI 的精确工具链由 `.github/workflows/ci.yml` 与 `tauri-ci.yml` 另行固定，二者不要混为一谈。

### 1. 克隆并启动基础设施

```bash
git clone https://github.com/Leewwp/OmniCraft.git
cd OmniCraft

# 启动 PostgreSQL + Redis（Docker）
docker compose up -d postgres redis
```

### 2. 初始化数据库

```bash
chmod +x scripts/init-db.sh
./scripts/init-db.sh
```

或手动执行迁移：

```bash
for f in backend/migrations/*.sql; do
  psql -h localhost -U omnicraft -d omnicraft -f "$f"
done
```

### 3. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env，填入本地开发配置
```

### 4. 启动后端

```bash
cd backend
go mod tidy
go run cmd/server/main.go
# API 运行在 http://localhost:8080
```

`cmd/worker` 是独立进程（ADR0005）：只启一个；不启则评论/点赞/PR/申诉等动态通知滞留在 Redis Stream，不落库。

### 5. 启动前端

```bash
cd frontend
pnpm install        # 或 npm install
pnpm dev            # 或 npm run dev
# 前端运行在 http://localhost:3000
```

### 6. 项目验证

统一验证入口遇到第一个失败子命令即停止，并向调用方返回非零退出码。

```bash
# Default：日常确定性工程门
bash scripts/verify-project.sh

# Full：Default + mocked Playwright contracts
bash scripts/verify-project.sh --full

# Release：Default + 完整 Playwright E2E
bash scripts/verify-project.sh --release

# 桌面客户端的叠加维度，可与 --full 或 --release 组合
bash scripts/verify-project.sh --tauri
```

| 档位 | 覆盖范围 | 前置条件 |
|------|----------|----------|
| `default` | 后端 `test/vet/build`、前端 `unit/lint/build`、doc-validator 测试与 strict `release` profile | Go、Node.js、锁定依赖已安装 |
| `full` | `default` + mocked Playwright 契约套件 | Playwright 浏览器、PostgreSQL、Redis，以及可启动的本地前后端配置 |
| `release` | `default` + 桌面/移动/mocked/跨栈完整 Playwright 套件 | 发布候选配置、Playwright 浏览器、PostgreSQL、Redis、测试数据与计划所需外部服务 |

`--full` 与 `--release` 互斥。归档链接欠账保持可见，但不阻塞当前发布真相：

```bash
cd tools/doc-validator
go run . --check --profile archive
```

聚合命令不替代任务要求的浏览器截图、真实外部服务 smoke、Tauri 安装包验证或人工发布证据。

### 7. 持续安全扫描

安全门以 `.github/workflows/security.yml` 中稳定的 `security-gate` job 运行——PR、main push，以及每周一 06:00 UTC。所有扫描工具均按版本或 digest 固定（见 `security/pinned-tools.json`）；禁止浮动引用与 `|| true` 掩盖失败，由 `scripts/security/verify-pinned-actions.sh` 静态检查。

```bash
# 扫描类别与豁免策略
bash scripts/security/verify-pinned-actions.sh
bash scripts/security/verify-security.sh -BuildImages -ReportDir artifacts/security

# 合约测试（伪造密钥、过期例外、脆弱 lockfile 各自只触发对应门）
bash scripts/security/verify-pinned-actions.tests.sh
bash scripts/security/verify-security.tests.sh
```

覆盖：Go `govulncheck`、frontend/tauri-client `npm audit`、Tauri `cargo audit`、gitleaks（worktree + 全历史）、Trivy 文件系统/IaC/容器镜像扫描。密钥命中与发布级 Critical 不可豁免；High 豁免必须落在 `security/exceptions.json`（受影响版本/digest、补偿控制、独立人工审批人、绑定 commit 的 `approval_ref` 与到期时间）。在单人维护仓库出现第二位合格人类 owner 之前，`high_exceptions_enabled` 保持 `false`——每个 High 都必须修复。

## 项目阶段与边界

已完成**单机生产部署**（[app.leeppp.online](https://app.leeppp.online) / api.leeppp.online，3.6 GiB 精简档；runbook：[docs/deploy/single-server-beta-runbook.md](docs/deploy/single-server-beta-runbook.md)，Status: PRODUCTION；部署/回滚演练证据归档于 `artifacts/ops-08/`）。**部署完成 ≠ 上线运营**：无公开运营、无真实用户、无 QPS/SLA 数据。当前默认配置与边界：

- 默认读路径为 PostgreSQL keyword/pgvector + RRF；`features.rag_hybrid_enabled=false`——OpenSearch 投影契约与降级路径就绪，最终投影是显式的 **Phase 2 决策**（隔离实验：新世代 + 小语料 + 不切基线 alias + 记录回滚点）；
- `observability.tracing.enabled=false`（可经环境变量按需开启）；`archive_malware_scan_enabled` / `desktop_deploy_enabled` 默认关闭；
- 真实 MiniMax Chat/Embedding provider 已接入并有本地链路证据；ClamAV 当前主要为 fake scanner 与协议级测试；无生产用户量/QPS/SLA 数据；
- Tauri 桌面客户端仅完成不安全原型关闭（见 [Tauri 客户端](#tauri-客户端)）。

## 部署与运维

### Docker Compose

根目录 `docker-compose.yml` 用于本地集成，不是公网服务器部署的权威配置。公网服务器必须使用 `docs/deploy/docker-compose.single-server.yml` 与 `docs/deploy/single-server-beta-runbook.md`，仅通过 Nginx 暴露 80/443。

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env，填入生产环境配置

# 2. 构建并启动
docker compose up -d --build

# 3. 查看状态
docker compose ps
docker compose logs -f
```

| 服务 | 端口 | 说明 |
|------|------|------|
| nginx | 80, 443 | 反向代理 + SSL 终止 |
| frontend | 3000 | Next.js SSR |
| backend | 8080 | Go API |
| postgres | 5432 | PostgreSQL 16（pgvector） |
| redis | 6379 | Redis 7 |
| migrate | 无 | 发布时一次性前向迁移，成功即退出 |

**3.6 GiB 精简部署档。** 资源受限的低配服务器常驻 `nginx`、`frontend`、`backend`、`postgres`、`pgbouncer`、`redis` 与裁剪版 `prometheus`；`migrate` 每次发布时运行后退出。Prometheus 只抓后端内部 `:9091/metrics`——不要复用需要 Alertmanager、exporters、cAdvisor、Blackbox 与 node-exporter 的完整配置。该档位保留结构化日志、Docker 日志轮转、健康/就绪检查、metrics 端点与备份恢复，并在本地评估后端指标 Agent SLA 规则子集（经本地 rules API 观察 firing 状态），暂缓 Loki/Alloy/loki-gate 与完整告警投递链路（Alertmanager）。它是 Web-only 轻量档，不是完整生产可观测档；完整服务清单、资源条件与切换门禁见单机 runbook。

**本地地址约定。**

| 调用方 | 地址 | 用途 |
|------|------|------|
| 浏览器 → frontend | http://localhost:3000 | 人工浏览与浏览器侧请求 |
| 浏览器 → backend | http://localhost:8080 | 浏览器侧 API 请求 |
| Docker frontend SSR | http://backend:8080 | Next.js 服务端渲染请求 |
| Docker backend | 容器内 :8080 | 映射到宿主机 8080 |

`NEXT_PUBLIC_API_URL` 面向浏览器，在前端构建时固化；`INTERNAL_API_URL` 只给 Next.js 服务端运行时使用。本地 Docker Compose 配置使用 `NEXT_PUBLIC_API_URL=http://localhost:8080` 与 `INTERNAL_API_URL=http://backend:8080`：前者服务宿主机浏览器，后者服务容器内 SSR。不要把 `backend` 用作 `NEXT_PUBLIC_API_URL`——浏览器无法解析 Compose 服务名。本地 Compose 映射两个宿主机端口（前端 3000、API 8080）以便调试；生产环境不要求用户访问两个端口，生产 Compose 只发布 Nginx 的 80/443，前端与 API 经域名/反向代理统一暴露。由于 `NEXT_PUBLIC_API_URL` 在构建时固化进浏览器 bundle，改动它需要重新构建前端镜像。

<details>
<summary>首次部署步骤与生产环境检查清单</summary>

1. **配置 SSL 证书**（Let's Encrypt）：

```bash
# 安装 certbot
apt-get install certbot

# 生成证书（standalone 模式）
certbot certonly --standalone -d your-domain.com

# 或使用 Docker certbot
docker run -it --rm -v /etc/letsencrypt:/etc/letsencrypt \
  -v /var/lib/letsencrypt:/var/lib/letsencrypt \
  -p 80:80 certbot/certbot certonly --standalone -d your-domain.com
```

2. **更新 nginx.conf**：把 `omnicraft.example.com` 换成真实域名。

3. **初始化数据库**：

```bash
docker compose exec postgres psql -U omnicraft -d omnicraft -c "SELECT 1;"
# 迁移文件在容器启动时通过 /docker-entrypoint-initdb.d 自动执行
```

4. **启动服务**：

```bash
docker compose up -d
```

生产环境检查清单：

- [ ] `.env` 中所有占位符已替换为真实值
- [ ] SSL 证书已配置（`/etc/letsencrypt/live/`）
- [ ] `nginx.conf` 的 `server_name` 已设为真实域名
- [ ] `JWT_SECRET` 已生成为强随机密钥
- [ ] 阿里云 OSS bucket 已创建并配置访问策略
- [ ] 阿里云内容安全（Green）服务已开通
- [ ] 已配置定时数据库备份（cron + `scripts/backup-db.sh`）
- [ ] 防火墙仅开放 80/443

</details>

### 环境变量说明

所有变量定义在 `.env.example`（本地开发）与 `.env.production.example`（生产模板；占位符会被 preflight 拒绝）。

**必需变量**

| 变量 | 说明 | 示例 |
|------|------|------|
| `DB_DSN` | PostgreSQL 连接串 | `host=localhost port=5432 user=omnicraft password=... dbname=omnicraft sslmode=disable` |
| `REDIS_ADDR` | Redis 地址 | `localhost:6379` |
| `JWT_SECRET` | JWT 签名密钥（生成：`openssl rand -base64 64`） | — |
| `ALIYUN_ACCESS_KEY_ID` | 阿里云 AccessKey（OSS 与内容安全共用） | — |
| `ALIYUN_ACCESS_KEY_SECRET` | 阿里云 AccessKey Secret | — |
| `OSS_ENDPOINT` | OSS endpoint | `https://oss-cn-hangzhou.aliyuncs.com` |
| `OSS_BUCKET_NAME` | OSS bucket 名称 | `omnicraft-prod` |
| `GREEN_ACCESS_KEY_ID` | 内容安全 AccessKey（可与 OSS 共用） | — |
| `GREEN_ACCESS_KEY_SECRET` | 内容安全 AccessKey Secret | — |

**可选变量**

| 变量 | 说明 | 默认 |
|------|------|------|
| `DB_READ_DSN` | 只读副本连接串（P1 阶段） | 空 → 主库 |
| `REDIS_PASSWORD` | Redis 密码 | 空 → 无密码 |
| `OSS_CDN_DOMAIN` | OSS CDN 域名 | 空 → 直连 OSS |
| `AGENT_LLM_API_KEY` | LLM API key（DeepSeek / Qwen） | — |
| `AGENT_LLM_API_BASE` | LLM API base URL | `https://api.deepseek.com` |
| `AGENT_LLM_MODEL` | LLM 模型名 | `deepseek-chat` |
| `AGENT_HMAC_SECRET` | 已禁用桌面原型的兼容构建变量；不得用于生产发布，D-03 后由 Ed25519 配置取代 | — |
| `GREEN_CALLBACK_URL` | 内容安全回调 URL | — |
| `FRONTEND_URL` | 前端 URL（CORS/OAuth） | `http://localhost:3000` |
| `INTERNAL_API_URL` | Next.js SSR → 后端的容器内地址；本地进程可为空 | `http://backend:8080`（Docker） |

### 数据库初始化与备份

```bash
# 确保 PostgreSQL 运行中，然后执行：
./scripts/init-db.sh

# 自定义数据库连接：
DB_HOST=prod-db.example.com DB_PASSWORD=secret ./scripts/init-db.sh
```

迁移文件位于 `backend/migrations/`，按编号顺序执行。Docker Compose 在 postgres 容器首次启动时自动执行。

```bash
# 手动备份
./scripts/backup-db.sh

# 保留最近 7 个备份
./scripts/backup-db.sh --retain 7

# 自定义备份目录
BACKUP_DIR=/mnt/backups ./scripts/backup-db.sh
```

用 cron 配置定时备份：

```bash
# 编辑 crontab
crontab -e

# 添加：每天凌晨 2 点备份，保留最近 7 份（与 release/backup-policy.json 一致）
0 2 * * * /path/to/OmniCraft/scripts/backup-db.sh >> /var/log/omnicraft-backup.log 2>&1
```

<details>
<summary>收藏集与旧收藏对账</summary>

迁移 `058_create_collections.sql` 之后，在旧 `favorites` 表双写兼容期内执行：

```bash
cd backend
DB_DSN="host=localhost port=5432 user=omnicraft password=... dbname=omnicraft sslmode=disable" \
  go run ./cmd/collection-reconcile
```

该命令默认只读，按用户与内容报告缺失的默认收藏集、双向缺失条目与逻辑重复；零漂移 exit `0`、有漂移 exit `1`、参数/连接/执行错误 exit `2`。审阅报告后可执行幂等的只增修复：

```bash
# 1. 先停止所有会写入 favorites / collection_items 的后端实例，或进入等效写停维护窗口
# 2. 在同一 DB_DSN 上执行修复；显式进程环境变量优先于工作目录中的 .env
go run ./cmd/collection-reconcile --apply --maintenance-window-confirmed
```

缺少 `--maintenance-window-confirmed` 时，`--apply` 在任何数据库写入前 exit `2`。该确认声明所有应用写入方已停止；仅限流而仍允许收藏写入不算。修复完成并只读复检干净后，后端实例可恢复。

旧 `favorites` 写路径只能由独立的前向清理计划与迁移移除，且必须**同时**满足：

1. 所有受支持的前端与客户端构建都不再调用旧收藏变更接口；
2. 对账命令连续七天零漂移；
3. 没有可回滚发布依赖旧表；
4. 推荐器只读 `collection_items` 时测试仍通过；
5. 移除由独立、可评审的前向清理计划与迁移执行。

</details>

## 发布工程

<details>
<summary>SBOM 与制品证明</summary>

每个发布候选生成 CycloneDX SBOM（Go module、frontend/tauri npm、tauri Rust、容器 OS packages），并绑定到制品 digest、迁移清单 digest 与 pinned 生成器版本。生成、验证与归档全部可在本地复现，CI 通过 `.github/workflows/sbom.yml` 执行同一脚本集合并为 release 生成 GitHub provenance attestation。

```bash
# 1. 生成确定性 SBOM 与 release-manifest.json（自动构建缺失的容器镜像）
bash scripts/release/generate-sbom.sh -OutputDir artifacts/ops-06

# 2. 验证 manifest schema、全部 digest 与 provenance 引用（-ImageDaemon 额外核对镜像 OCI label 与 commit 绑定）
bash scripts/release/verify-provenance.sh -Manifest artifacts/ops-06/release-manifest.json -ImageDaemon

# 3. 归档证据并生成一年保留期的机器可读 receipt（真实加密异地目的地需 Ops-08 凭据）
bash scripts/release/archive-release-evidence.sh -Manifest artifacts/ops-06/release-manifest.json -TargetDir /tmp/omnicraft-ops06-archive

# 4. 契约测试
bash scripts/release/generate-sbom.tests.sh
bash scripts/release/verify-provenance.tests.sh
bash scripts/release/archive-release-evidence.tests.sh
```

- 策略与 schema：`release/sbom-policy.json`、`release/release-manifest.schema.json`
- 确定性：生成的 SBOM 移除 `metadata.timestamp` 与 `serialNumber` 等易变字段，绝不改写包身份
- 发布阻塞：SBOM 与制品 digest 不绑定、生成器未 pin、provenance 身份不匹配、易变镜像 tag 作为证据

</details>

<details>
<summary>生产发布门（Ops-08）</summary>

生产发布候选必须通过配置 preflight 与 staging 部署/回滚演练：

```bash
# 1. 生产配置契约测试与 preflight（占位符/默认值/非 HTTPS/不安全 flags/TLS 策略/拓扑）
bash scripts/release/preflight.tests.sh
bash scripts/release/preflight.sh -EnvironmentFile /opt/omnicraft/.env -OverrideFile /var/lib/omnicraft/config_override.yaml -ReportDir artifacts/ops-08

# 2. 部署/回滚契约测试与 staging 演练（preflight → deploy digest → 验证 → schema 兼容回滚 → 重部署）
bash scripts/release/deployment-contract.tests.sh
bash scripts/release/staging-drill.tests.sh
bash scripts/release/staging-drill.sh -EnvironmentFile "$OMNICRAFT_STAGING_ENV_FILE" -OverrideFile "$OMNICRAFT_STAGING_OVERRIDE_FILE" -CandidateManifest "$OMNICRAFT_CANDIDATE_MANIFEST" -PreviousManifest "$OMNICRAFT_PREVIOUS_MANIFEST" -ReportDir artifacts/ops-08
```

- 镜像以不可变 sha256 digest 引用（`release/deployment-manifest.schema.json`）；回滚拒绝未知/不兼容 schema 的 digest，绝不执行破坏性 down SQL
- 发布入口 `.github/workflows/release.yml` 仅手动触发，部署 job 绑定 GitHub Environment `production` 保护
- 真实 staging 环境、OSS 与加密 off-site 归档凭据缺失时演练阻塞（exit 3），不得以模拟证据替代
- 生产环境变量模板：`.env.production.example`（预检拒绝占位符）

</details>

## 项目结构

```
OmniCraft/
├── README.md                # 英文版（默认）
├── README.zh-CN.md          # 简体中文版
├── CONTRIBUTING.md          # 贡献指南
├── SECURITY.md              # 安全策略与漏洞报告
├── architecture.md          # 技术架构设计
├── assets/readme/           # README 配图（SVG）
├── .env.example             # 环境变量模板（开发）
├── .env.production.example  # 环境变量模板（生产，占位符被 preflight 拒绝）
├── docker-compose.yml       # Docker Compose 编排
├── nginx/
│   └── nginx.conf           # Nginx 反向代理配置
├── scripts/
│   ├── init-db.sh           # 数据库初始化脚本
│   └── backup-db.sh         # 数据库备份脚本
├── backend/                 # Go 后端
│   ├── cmd/server/main.go
│   ├── config/
│   ├── internal/
│   │   ├── handler/         # HTTP 处理器
│   │   ├── service/         # 业务逻辑（agent_tools / agent_stream / rag / relay …）
│   │   ├── repository/      # 数据访问
│   │   ├── model/           # GORM 模型
│   │   ├── middleware/      # 中间件
│   │   └── pkg/             # 工具包（archivezip / clamav / llm / queue …）
│   ├── migrations/          # SQL 迁移文件
│   ├── config.yaml          # 应用配置
│   └── Dockerfile
├── frontend/                # Next.js 前端
│   ├── app/                 # App Router 页面
│   ├── components/          # React 组件（agent/AgentCitationCard 等）
│   ├── lib/
│   │   └── api.ts           # API 请求封装
│   └── Dockerfile
├── agent-access/            # 外部 Agent 接入（Skill 包：搜索/下载/发布）
├── tauri-client/            # Tauri PC 客户端
├── k8s/                     # K8s 配置（P2 预留）
└── design/
    ├── design-system.md     # 设计系统（色彩/字体/间距，唯一设计权威）
    └── ui-spec.md           # UI 规格书（页面和组件规格）
```

## API

```bash
# 启动后端后，访问健康检查
curl http://localhost:8080/healthz

# 完整 API 清单见 architecture.md §3.2
```

主要 API 路径：

- `/api/v1/auth/*` — 用户认证
- `/api/v1/contents/*` — 内容管理
- `/api/v1/ips/*` — IP 管理
- `/api/v1/social/*` — 社交互动
- `/api/v1/judge/*` — 赛博判官
- `/api/v1/admin/*` — 管理员后台

## Tauri 客户端

```bash
cd tauri-client

# 安装依赖
pnpm install

# 开发模式
pnpm tauri dev

# 生产构建
pnpm tauri build
```

客户端通过 `omnicraft://` URL Scheme 与 Web 前端联动。当前仓库仅完成了不安全原型的关闭（D-01）；HMAC 验签和 WebView 直接文件命令仍属于禁止发布的旧实现。`features.desktop_deploy_enabled` 必须保持 `false`，直至 D-02～D-05 与 R-02 完成短时单次 grant、Ed25519 canonical script、严格 Rust schema/路径边界、原生确认和端到端安全验证。

## 许可证

Apache-2.0，见 [LICENSE](./LICENSE)。
