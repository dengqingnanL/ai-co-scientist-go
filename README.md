# Co-Scientist 复刻系统（Go）

按论文 *Accelerating scientific discovery with Co-Scientist*（arXiv:2502.18864v1 / Nature 2026）架构复刻：输入研究关键词，输出按 Elo 排序的高价值研究问题 / 假设。

## 一、论文事实 vs 工程决策（严格分开）

下列"论文事实"均有原文出处，可在 https://arxiv.org/abs/2502.18864 核对；"工程决策"是论文未指定、本系统自选的实现，不得当作论文内容。

| 组件 | 论文事实（原文出处） | 本系统实现 |
|---|---|---|
| 四组件 | §3.1：自然语言接口 / 异步任务框架 / 专用 agent / 持久 context memory | 全部实现：CLI / goroutine worker 池 / 六 agent / JSON 状态文件 |
| 六 agent | §3.3：Generation, Reflection, Ranking, Evolution, Proximity, Meta-review | 六个独立函数，各自带角色 prompt |
| 默认标准 | §3：alignment, plausibility, novelty, testability, safety | 写入所有 agent 的 system prompt |
| 初始 Elo | §3.3.3："We set the initial Elo rating of 1200 for the newly added hypothesis." | 常量 `initialElo=1200` |
| 锦标赛 | §3.3.3：Elo-based tournament + pairwise comparison + simulated scientific debates | `tournament.go` 两两对比判胜 |
| 匹配优先级 | §3.3.3：(1) 更可能与相似假设比较（基于 Proximity 图）；(2) 新且高排名优先 | `pickMatches` 先按 Elo，再按相似度配对 |
| Reflection 六种 review | §3.3.2：initial / full / deep verification / observation / simulation / recurrent | `reflectAll` 对**每个假设逐个执行全部六种**，记录进 state |
| 多轮辩论 | §3.3.3：top-ranked 用 multi-turn scientific debates，低排名单轮 | `judge(multi)` + `multiDebate` 三轮（陈述→反驳→裁决） |
| Evolution 不修改原假设 | §3.3.5："generates new hypotheses; it doesn't modify or replace existing ones" | `evolve` 只 append 新假设 |
| Proximity 职责 | §3.3.4：算相似度建图、聚类去重、辅助 Ranking，**不生成假设** | `proximity.go` 建图 + `markDuplicates` 去重；不参与生成 |
| Meta-review 反馈 | §3：feedback append 到所有 agent prompt，无反向传播 / 微调 / RL | `metaTxt` 注入下一轮 prompt |
| Supervisor 编排 | §3.2：算统计、写 context memory、判断是否终止 | `supervisor.go` 每轮统计 + 落盘 + Gen/Evol 效果分析 |
| 科学家反馈 | §3.1：科学家可自然语言提供反馈、suggest new directions | `-feedback` 注入 generation prompt |
| 终止条件 | 论文只说"判断是否达到 terminal state"，**未给具体条件** | 工程决策：固定 `MaxRounds` |

**论文未指定、本系统自选（工程决策，非论文）：**

| 项 | 本系统选择 | 论文原文状态 |
|---|---|---|
| Elo 更新公式 / K 值 | 标准 Elo，`K=32` | 只说 "Elo-based"，未给公式 / K |
| judge 如何分配 | Ranking agent 自己调用 LLM 判 A/B | 未说 judges 如何分配 |
| review 分数→胜负转换 | LLM 直接判哪个假设更好 | 只说 "concludes each comparison with a decision" |
| 相似度算法 | token Jaccard | 只说 "calculates similarity"，未给算法 |
| 建图/去重阈值 | 0.3 / 0.85 | 未给阈值 |
| 多轮辩论轮次 | 陈述→反驳→裁决 3 轮 | 只说 "multi-turn debates"，未给轮次结构 |
| top 判定 | Elo 排名 top 50% 用 multi | 只说 "top-ranked"，未给比例 |
| LLM 后端 | OpenAI 兼容接口 | 论文用 Gemini 2.0 |
| 持久化格式 | JSON 文件 | 只说 "persistent context memory" |
| 并发模型 | goroutine worker 池 | 只说 "asynchronous task framework" |

## 二、技术架构

- 语言：Go 1.22+（本机验证用 go1.27.5 darwin/arm64）
- 依赖：**零第三方库**，仅标准库（net/http / encoding/json / sync / math）
- 并发：worker 池并发评审，符合论文异步任务框架
- 后端：OpenAI 兼容 `/chat/completions`，可接 OpenAI / DeepSeek / 通义 / 本地 vLLM 等
- 性能：本地计算（Elo / Jaccard / JSON）微秒级；端到端耗时取决于 LLM 网络延迟，非本地代码

## 三、如何使用

### 命令格式

```bash
go run . -keywords "研究关键词" [选项]
```

### 选项

| 参数 | 默认 | 说明 |
|---|---|---|
| `-keywords` | 空（必填） | 研究关键词 / 目标 |
| `-backend` | mock | `mock` 离线演示 / `openai` 真实推理 |
| `-api-base` | https://api.openai.com/v1 | OpenAI 兼容端点 |
| `-model` | gpt-4o-mini | 模型名 |
| `-rounds` | 3 | 迭代轮数 |
| `-hypotheses` | 6 | 初始假设数 |
| `-workers` | 4 | 并发评审 worker 数 |
| `-state` | state.json | context memory 文件路径 |

### 1. 离线演示（无需 API key，验证架构）

```bash
cd coscientist
go run . -keywords "蛋白质折叠预测" -backend mock -rounds 3
```

mock 输出是**演示占位文本，不是真实科学结论**；只用于验证流程跑通。

### 2. 真实推理（接 OpenAI 兼容端点）

```bash
export OPENAI_API_KEY="你的key"
go run . -keywords "蛋白质折叠预测" \
  -backend openai \
  -api-base "https://api.openai.com/v1" \
  -model "gpt-4o-mini" \
  -rounds 3 -hypotheses 6 -workers 4
```

接 DeepSeek 示例：把 `-api-base` 换成 `https://api.deepseek.com/v1`，`-model` 换成 `deepseek-chat`。

### 3. 换研究目标

不同目标用不同 `-state`，避免状态串台：

```bash
go run . -keywords "固态电池界面" -state battery.json -backend openai ...
```

删除 state 文件即从零开始；保留则接续上次进度（论文：context memory 支持失败重启）。

### 4. 输出

每轮打印假设数 / 对比数 / 平均 Elo；最终按 Elo 降序打印高价值研究问题。

## 四、文件结构

| 文件 | 职责 |
|---|---|
| `types.go` | 数据结构（Hypothesis / Review / ContextState / Config） |
| `llm.go` | LLM 接口 + OpenAI 客户端 + mock |
| `mock.go` | 离线演示文本生成 |
| `memory.go` | 持久 context memory 读 / 写 |
| `agents.go` | 六 agent 的 prompt 与调用 |
| `tournament.go` | Elo 更新 + 匹配选择 |
| `supervisor.go` | 编排循环 + worker 池 + 统计落盘 |
| `parse.go` | 输出解析 + 相似度 |
| `main.go` | CLI 入口 |

## 五、科学有效性的证据边界（必读）

运行后程序会打印"自改进评估"。对它能证明什么、不能证明什么，必须严格区分：

| 层次 | 能否证明 | 依据 |
|---|---|---|
| 架构等价性 | 能 | 本系统组件逐条对照 arXiv:2502.18864 §3 原文实现，见本文第一节对照表 |
| 算法正确性 | 能 | 单元测试覆盖 Elo 零和、Jaccard 对称、去重、持久化往返；`go test ./...` 全绿 |
| 系统稳定性 | 能 | `go build` / `go vet` 通过；重启恢复实测：假设 11→19、Elo 历史与 feedback 保留 |
| 自改进趋势 | 仅机制层面 | 每轮 Top Elo 单调上升（实测 1216→1276），但 mock 后端是占位生成，趋势不代表科学质量 |
| 科学有效性 | **不能靠本系统自证** | 论文 §4 用专家评审 + in vitro 实验验证（AML 药物重定位等）；本系统只产出"待验证假设"，其科学正确性必须由外部实验判定 |

结论：系统复刻了论文的**架构与机制**，能稳定产出结构化假设并排序；但"科学有用"不是软件自身能证明的属性——它需要真实 LLM 生成 + 领域专家/实验验证。任何声称"mock 输出有科学价值"的说法都是错误的，本系统明确拒绝这种表述。

## 六、验证记录

本机（macOS arm64 / go1.27.5）实测：
- `go build` / `go vet` / `go test ./...` 全通过
- mock 模式 3 轮：11 假设 / 8 场对比 / 48 条评审，耗时 0.52s
- 六种 review 全部记录（initial/full/deep verification/observation/simulation/recurrent）
- 持久化恢复：重跑同一 state，假设 11→19、Top Elo 历史 5 点保留、feedback 保留
- Top Elo 单调上升 1216→1276（机制验证，非科学结论）
