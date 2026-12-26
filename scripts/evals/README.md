# Generation-layer eval harness (SP-22 E1, #561)

Ragas 口径四指标（faithfulness / answer relevancy / context precision /
noise sensitivity）离线跑批，judge = DeepSeek（OpenAI 兼容端点），embedding =
中文友好端点（默认 dashscope text-embedding-v4）。

## 输入

`cmd/rag-eval` 的 generation JSONL（`-out runs.jsonl` 产物）。harness 只读
question / answer / status / citations / retrieved_ids 五个字段；上下文文本
按「标题 + 前 240 rune 分片文本」（与生产工具结果面 `retrievalSummaries`
一致）从 PostgreSQL 回查重建：被引用候选用引用的 chunk_key 精确定位，未
引用候选取与 query 字符二元组重合度最高的分片（已记录的近似）。

## 运行

```bash
# 依赖：openai SDK（venv 即可，系统 3.9 可用）
python3 -m venv /tmp/evals-venv && /tmp/evals-venv/bin/pip install openai

# 密钥只从环境注入（不入脚本与文档）：
export EVALS_JUDGE_API_KEY=...      # DeepSeek
export EVALS_EMBED_API_KEY=...      # 默认 dashscope compatible-mode
# 可选覆盖：EVALS_JUDGE_API_BASE / EVALS_JUDGE_MODEL /
#          EVALS_EMBED_API_BASE / EVALS_EMBED_MODEL
# 服务器侧容器名不同：export EVALS_PG_CONTAINER=omnicraft-postgres-1

/tmp/evals-venv/bin/python scripts/evals/ragas_harness.py \
  --runs artifacts/.../runs.jsonl \
  --label sp22-e1-full \
  --baseline docs/working/<旧label>.ragas.json \
  --resume --sleep-ms 300
```

产物：`docs/working/<label>.ragas.json`（逐 case 指标 + 分桶均值 + judge
用量）与 `<label>.ragas.md`（均值表 / 基线逐指标 diff / 回归 case 清单，
回归阈值 0.03）。断点续跑：中断后同命令加 `--resume`（partial jsonl 逐
case 落盘）。

## 指标口径（Ragas 定义，直实现）

| 指标 | 计算 | 方向 |
|---|---|---|
| faithfulness | 两段式：抽取原子声明 → 对照上下文逐条裁决；支持数/总数 | 越高越好 |
| answer_relevancy | 判官由答案反向生成 3 问 → 与原问题 embedding 余弦均值 | 越高越好 |
| context_precision | 判官对排名序分片逐一相关性裁决 → MAP 式加权精确率 | 越高越好 |
| noise_sensitivity | 原支持声明加入 2 条无关分片后复裁，翻转比例 | 越低越好 |

拒答 case（no_evidence 等）跳过生成层指标，只进分桶计数。

## 为什么是直实现而不是 ragas 库

系统 Python 3.9 上 ragas 依赖树无法解析（2026-09-17 实测：resolver 15 分钟
零包落地）。指标公式按 Ragas 文档逐条对齐；判官 prompt 为可控双语模板，
为 E2 judge 校准（中英翻转偏差 10.7–14.4% 证据）预留全部改写空间。若后续
运行环境升到 Python ≥3.10，可平移回 ragas 库（输入/输出契约不变）。

## 成本锚点

4 指标 × ~5 次判官调用/case × 196 case ≈ 1000 次调用、约 1.1M judge
tokens/轮 —— DeepSeek 计价 ≈ ¥2–10/全量轮（与调查报告 §2.2 锚点一致）。
冒烟用 `--max-cases 5` 先行。

## SP-22 E2/E4 追加工具（2026-09-18）

- `judge_calibration.py`（E2）：标注真值 × DeepSeek judge 3 次重跑 + 中文
  prompt 翻转探针，产出一致率/方差/分层偏差（报告见
  docs/working/2026-09-18-sp22-e2-judge-calibration-report.md（本地证据，未入库））。真值文件
  `artifacts/evals/e2-human-labels.json`（模型标注口径，抽检前按该语义解读）。
- `grid_ablation.py`（E4）：混合权重网格驱动器（rrf_k / bm25+vector 候选数 /
  final_topk / rerank 开关；refusal_threshold 与 chunk_strategy 为 R3/R4 预留
  轴）。逐配置写 override yaml → `cmd/rag-eval -skip-generation -record` →
  身份断言 → `artifacts/evals/grid/<split>/comparison.md` + eval_runs 落行。
  首扫 8 配置结论：rerank 全指标最优（SP-24 R1 证据面），rrf/候选池在当前
  语料为零灵敏度轴。
- `cmd/rag-eval -record -run-key-prefix grid`：检索测量落 eval_runs；
  `rag_eval/grid_headline.go` 的 headline 指标与 PR 门禁同公式。
- 坑：eval_runs.dataset_checksum 是 varchar(64)（剥 sha256: 前缀入库）；
  make_pr_gate_snapshot.py 不得对 retrieved_ids 排序（E4 抓出的排名序伪影，
  MRR 曾被腰斩到 0.46，真实 0.91）。

## 发布前全量门（#611，2026-09-19 起生效）

`generation_gate.py` 是发布前全量门的断言层：读一份**新鲜的**
`ragas_harness.py` 全量产物（当前生产形态复跑），对照
`evals/thresholds.yaml` 的 `generation_layer_advisory` 段（已采纳，
post-R1 基线 2026-09-19 全量复跑）断言——faithfulness 硬地板 0.65 拦门 /
观察阈 0.70 告警、context_precision 0.55 下限、noise_sensitivity 0.10 上限、
answer_relevancy 永不拦门（E2 校准结论）、应答桶 ≥150 防空跑全绿。

```bash
/tmp/evals-venv/bin/python scripts/evals/ragas_harness.py \
    --runs <merged dev+test runs.jsonl> --label <label>   # 全量新鲜跑
/tmp/evals-venv/bin/python scripts/evals/generation_gate.py \
    --ragas docs/working/<label>.ragas.json
```

退出码 0 = PASS（可含观察告警）、1 = FAIL（逐项证据行）。PR 门禁
（rag-gate）不读该段——两层门各管一层，设计如此。

## 离线分层拒答报告（rag-gate -refusal-report，#1084/#1085）

`backend/cmd/rag-gate` 的显式离线选项，从冻结快照复算 dev / test / overall
的状态四格与分母；不需要凭证、模型、数据库或原始回答。默认调用（不带
`-refusal-report`）的 JSON 键、阈值判定与退出语义保持不变；本模式只读快照，
不读取也不评估 `evals/thresholds.yaml`，不改变默认门禁判定。

### 指标语义（状态代理）

- `correct_answer_rate`（旧 JSON 键）= **可答非拒答率** = `answered_answerable / answerable`；
  新报告键名为 `answerable_non_refusal_rate`。
- `hallucination_rate`（旧 JSON 键）= **不可答非拒答率** = `answered_unanswerable / unanswerable`；
  新报告键名为 `unanswerable_non_refusal_rate`。
- 拒答判定只来自快照终态字段：`layer == no_answer` 视为不可答；
  `answer_status == no_evidence` 或 `answer_kind == no_evidence` 视为拒答。
- 状态词表：`answer_status` 终态为 `answered` / `no_evidence`；已知非终态
  `degraded` / `provider_error` 仍记为 `invalid`，原因为 `non-final answer_status`；
  真正未知的 `answer_status` / `answer_kind` 同样记为 `invalid`，原因分别为
  `unknown answer_status` / `unknown answer_kind`，绝不进入成功格或静默丢行。
  `answer_kind` 已知取值为 `grounded_content` / `conversational` /
  `publish_suggestion` / `no_evidence`。
- 异常诊断不回显任意原始值：已知非终态只回显白名单词元（`degraded` /
  `provider_error`），未知值一律脱敏为 `<redacted>`，避免把正文或私有路径带入报告。
- 这是**状态代理**，不得解读为答案正确率、事实幻觉率，也不代表生产效果。
- 历史计数不设永久质量阈值；生成层评测（`ragas_harness.py` /
  `generation_gate.py`）与确定性快照门（`rag-gate`）保持分离。移除
  `-refusal-report` 分支与本节即可回退，默认门行为不变。

### 可复跑示例（仅用已跟踪快照）

```bash
cd backend
# 人类可读：显示 source label/checksum、dev/test/overall 四格、速率、异常
go run ./cmd/rag-gate -refusal-report -snapshot testdata/rag_pr_gate_snapshot.jsonl
# 人类表格仅在 verbose 时输出（-verbose=false 只保留成功标记）；JSON 模式始终输出纯 JSON
go run ./cmd/rag-gate -refusal-report -verbose=false -snapshot testdata/rag_pr_gate_snapshot.jsonl
# 机器可读：纯 JSON（schema_version=rag-refusal-report-v1），无 PASS 行
go run ./cmd/rag-gate -refusal-report -json -snapshot testdata/rag_pr_gate_snapshot.jsonl
# 默认门禁（行为不变）
go run ./cmd/rag-gate -snapshot testdata/rag_pr_gate_snapshot.jsonl -thresholds ../evals/thresholds.yaml
```

正例（已跟踪快照，label=`sp22-e1-baseline-dev`，checksum=
`sha256:e98c09112f87cec9f3b4f93fa67a70de23e4d3d05d3e0defa82c36198f785814`）：
dev 156 cases（可答 140：132 非拒答 / 8 拒答；不可答 16：14 / 2）、test 40
cases（可答 36：36 / 0；不可答 4：4 / 0）、overall 196 cases（可答 176：
168 / 8；不可答 20：18 / 2），`invalid=0`、`anomalies=[]`；人类模式 exit 0
并输出 `PASS: refusal report generated (gate thresholds not evaluated)`。
零分母不算无效输入：对应 rate 为 `null`、列入 `not_computable`，exit 0。

机器可读契约：每个 split 除兼容的平面计数字段外，还显式输出按固定顺序排列的
`splits[].cells` 数组，元素为 `{cell, count}`，顺序固定为
`answered_answerable`、`refused_answerable`、`answered_unanswerable`、
`refused_unanswerable`，调用方不必依赖 JSON 对象键顺序。切分只接受 `dev` 与
`test`，`overall` 由报告派生；其他切分名按结构性坏输入拒绝（exit 2）。

退出语义：exit 0 = 报告生成且无 invalid 行；exit 1 = 报告已输出但含
invalid 行/`anomalies`（不输出成功标记，stderr 给出 `FAIL: refusal report
contains N invalid row(s)`）；exit 2 = 用法错误或结构无效输入（snapshot/
报告构建失败，不输出报告，不输出成功标记；`-json` 下 stdout 为空）。

反例与诊断：

1. 结构无效输入（重复 `case_key`、缺字段、损坏 JSON、文件不存在、非 `dev`/`test`
   切分）→ exit 2，stderr 报错且不输出成功标记；`-json` 模式下 stdout 为空。复现：
   ```bash
   cd backend
   python3 - <<'PY'
   import json
   s = json.load(open('testdata/rag_pr_gate_snapshot.jsonl'))
   s['cases'].append(s['cases'][0])
   open('/tmp/rag_gate_duplicate.json', 'w').write(json.dumps(s))
   PY
   go run ./cmd/rag-gate -refusal-report -snapshot /tmp/rag_gate_duplicate.json
   # stderr: rag-gate: refusal report: duplicate case_key "be-0001"；exit 2，无 PASS
   ```
2. 未知终态（如 `answer_status=mystery`）与已知非终态（`degraded` /
   `provider_error`）都不进入成功格，而是记入 `invalid` 与 `anomalies`
   诊断，同时仍计入 cases 保持分母守恒；报告照常输出但 exit 1，且不输出
   成功标记（未知原始值脱敏为 `<redacted>`，不回显任意文本）：
   ```bash
   cd backend
   python3 - <<'PY'
   import json
   s = json.load(open('testdata/rag_pr_gate_snapshot.jsonl'))
   s['cases'][0]['answer_status'] = 'mystery'
   open('/tmp/rag_gate_unknown_status.json', 'w').write(json.dumps(s))
   PY
   go run ./cmd/rag-gate -refusal-report -snapshot /tmp/rag_gate_unknown_status.json
   # overall cases=196 invalid=1；anomalies (1) 给出 case_key/field/value=<redacted>/reason；
   # stderr: FAIL: refusal report contains 1 invalid row(s)；exit 1（无 PASS）
   ```
3. 零分母不静默报 0/1：对应 rate 为 `null` 并列入 `not_computable`
   （`TestRefusalReportZeroDenominatorsAreNotComputable` /
   `TestRunRefusalReportDiagnosticsAndZeroDenominators` 覆盖）。
4. 报告 JSON 仅含聚合计数、来源 label/checksum 与身份无关诊断，不含答案文本、
   原始对话或本地路径（`TestRefusalReportContainsOnlyAggregates` 与
   `TestRunRefusalReportJSONOutput` 覆盖）。

### 离线测试记录（2026-12-16）

环境：干净检出、无凭证/模型/数据库。工作目录 `backend/`。

```text
$ gofmt -l internal/service/rag_eval/refusal_cells.go internal/service/rag_eval/refusal_report.go internal/service/rag_eval/refusal_report_test.go internal/service/rag_eval/pr_gate.go cmd/rag-gate/main.go cmd/rag-gate/main_test.go cmd/rag-gate/report_output.go
（无输出，gofmt clean）

$ go vet ./internal/service/rag_eval/... ./cmd/rag-gate/...
（无输出）

$ go test ./internal/service/rag_eval/... ./cmd/rag-gate/... -count=1 -run 'RefusalReport|PRGate|Run(Legacy|Refusal)'
ok  omnicraft/backend/internal/service/rag_eval
ok  omnicraft/backend/cmd/rag-gate

$ go test ./internal/service/rag_eval/... ./cmd/rag-gate/... -count=1
# 仅既有 TestGoldenSetFixtureExportConsistency 失败：本机无 PostgreSQL
# (dial tcp 127.0.0.1:5432: connect: connection refused)；其余离线用例通过

$ go build ./cmd/rag-gate

$ ./rag-gate -snapshot testdata/rag_pr_gate_snapshot.jsonl -thresholds ../evals/thresholds.yaml
# exit 0；PR eval gate — snapshot "sp22-e1-baseline-dev" (196 cases, sha256:e98c09112f87cec9f…)
# correct_answer_rate (answerable non-refusal) 0.9545 / hallucination_rate (unanswerable non-refusal) 0.9000
# PASS: all PR eval gate thresholds hold

$ ./rag-gate -refusal-report -snapshot testdata/rag_pr_gate_snapshot.jsonl
# exit 0；schema rag-refusal-report-v1；dev 156 / test 40 / overall 196 cases；invalid 0；anomalies (0): none
# PASS: refusal report generated (gate thresholds not evaluated)

$ ./rag-gate -refusal-report -verbose=false -snapshot testdata/rag_pr_gate_snapshot.jsonl
# exit 0；不输出人类表格，仅输出 PASS: refusal report generated (gate thresholds not evaluated)

$ ./rag-gate -refusal-report -json -snapshot testdata/rag_pr_gate_snapshot.jsonl
# exit 0；纯 JSON：schema_version="rag-refusal-report-v1"，
# source={source_label:"sp22-e1-baseline-dev", dataset_checksum:"sha256:e98c...", cases:196}，
# splits=[dev, test, overall]；每个 split 均含固定顺序的 cells=[answered_answerable, refused_answerable, answered_unanswerable, refused_unanswerable]

$ ./rag-gate -refusal-report -snapshot /tmp/rag_gate_duplicate.json
# exit 2；stderr: rag-gate: refusal report: duplicate case_key "be-0001"；无成功标记

$ ./rag-gate -refusal-report -snapshot /tmp/rag_gate_unknown_status.json
# exit 1；报告含 overall invalid=1 与 anomalies (1)，未知原始值脱敏为 <redacted>；
# stderr: FAIL: refusal report contains 1 invalid row(s)；无 PASS
```
