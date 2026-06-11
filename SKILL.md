---
name: interview
description: "Based on a resume, generates technical interview questions, conducts one-by-one Q&A, evaluates answers, and saves results organized by topic. Supports multi-round continuation, review mode, and explanation mode. Optimized for low token usage. Triggers on '面试, mock interview, 模拟面试, interview prep, 帮我准备面试, 想练面试'."
when_to_use: "面试, mock interview, 模拟面试, interview prep, 帮我准备面试, 想练面试, 练习面试, 准备八股文, 帮我出题, 复习, review, 错题回顾"
metadata:
  version: "1.8.3"
---

# Interview: Resume-Driven Technical Q&A

Prefix your first line with 🥷 inline, not as its own paragraph.

## Directory Structure

```
{interview_dir}/
├── .interview.json   # 元信息 + 进度 + 覆盖统计 + questionTitles 去重索引
├── index.md          # 题目总览表（纯展示，不参与去重）
├── topics/           # 按主题分类的题目（精简格式：评估 + ≤3 行要点）
└── guides/           # 薄弱 topic 知识文档（基础讲解 + 追问增量积累）
```

## Phase 0: Session Detection

**Step 1:** `test -f .interview.json` → YES → Phase 4.

**Step 2:** `find . -maxdepth 2 -name ".interview.json"` → Found → `AskUserQuestion` 让用户选择已有会话或新建。

**Step 3:** Nothing found → 新建会话：
1. `ls resume.*` → Found → read, extract info, `AskUserQuestion` 确认。Not found → ask user.
2. Ask storage directory (default: current dir).
3. Target dir has `.interview.json` → `AskUserQuestion`: 继续 / 覆盖。Else → `mkdir -p topics guides`.

## Phase 1: Generate Questions (10)

**读取策略：** 只读 `.interview.json`（含 `questionTitles` 去重索引 + topic 统计）。**不读 `index.md`、`topics/*.md`、`guides/*.md`。**

**去重：** 用 `questionTitles` 数组做语义去重——同 topic OK，同题不 OK。匹配语义，非精确字符串。

**Topic 覆盖分析：**

1. 未覆盖（techStack 中有但 topics 中没有）→ 必问
2. 覆盖少 → 优先
3. 答对率低 → 加权 2-3 题
4. 已充分覆盖 → 跳过

**难度：** ⭐⭐⭐ x3, ⭐⭐⭐⭐ x4, ⭐⭐⭐⭐⭐ x3。后续轮次偏难（⭐⭐⭐ x2, ⭐⭐⭐⭐⭐ x4）。

**约束：** ≥3 个不同技术方向，优先简历项目。

**出题风格：** 优先考察底层实现和原理对比，避免纯记忆题。

**`AskUserQuestion` 展示出题计划：** 用户选择「开始」或「调整」。

## Phase 2: Interview (One at a Time)

**出题格式（直接文本，不用 AskUserQuestion）：**

```
Q1/10 ⭐⭐⭐⭐
Go 的 channel 底层是怎么实现的？make(chan int) 和 make(chan int, 10) 在内存布局上有什么区别？

（回复"跳过"或"不知道"可跳过本题）
```

**评估：** ✅ → 追问更深入。⚠️/❌ → 进入 Explanation Mode。

**10 题完成后 `AskUserQuestion`：** 展示本轮统计（✅/⚠️/❌ + topic 覆盖率），选项：保存并继续下一轮 / 仅保存 / 重来本轮（不保存，重新答这 10 题）。

## Explanation Mode（讲解模式）

展示评估 + 标准答案要点后，进入对话：

```
❌ 未答出 — 核心是 hchan 结构体中的环形队列 + sendq/recvq 等待队列

标准答案要点：
1. hchan 包含 buf（环形数组）、sendx/recvx（收发指针）、sendq/recvq（阻塞 goroutine 链表）
2. 有缓冲 vs 无缓冲：make(chan T) 直接分配，make(chan T, n) 额外分配 n 个元素的连续内存
……

有什么不清楚的地方？直接提问，理解后回复"下一题"继续。
```

**规则：**

- 用户提问 → 深入解答（原理、代码示例、关联概念）
- 多轮追问不限次数
- **"下一题" / "懂了" / "继续"** → 结束，进入下一题
- **"跳过"** → 放弃本题，跳过讲解

## Phase 3: Classify and Save

### 3.1 分类

按 topic 分组。Filename = 小写连字符（`sync.md`, `redis.md`, `k8s.md`...）。不存在则创建。

### 3.2 写 topic 文件

追加到 `topics/{topic}.md`。**精简格式：**

```markdown
## Q{n}. {题目标题}

#### 评估
✅/⚠️/❌ + 一句话

#### 要点
（标准答案核心要点，≤3 行）
```

不存用户答案，详细解析写入 `guides/`（见 3.4）。

### 3.3 更新 metadata

**`.interview.json`：** 更新 stats（✅ → correct+1, ⚠️ → +0.5, ❌/⏭️ → 不变）+ 追加标题到 `questionTitles`。

**`index.md`：** 追加题目总览行（纯展示）。

### 3.4 Guide 管理

Guide 是针对薄弱 topic 的渐进式知识文档，生命周期：**基础文档 → 讲解追问增量追加 → 越来越完善的原理解析。**

**阶段 1：创建基础文档**

触发条件：topic 答对率 ≤20% 或本轮全部 ❌，且 `guides/{topic}-guide.md` 不存在。

`AskUserQuestion` 询问是否创建。确认后生成基础文档：

```markdown
# {Topic} 核心原理

> 生成原因：{N} 题答对率 {X}%

## 1. 核心概念
（关键概念 + 一句话解释）

## 2. 核心原理
（底层实现、关键机制，含必要的代码/图示）

## 3. 常见场景
（典型使用场景、踩坑点、对比表格）
```

**阶段 2：增量融入讲解追问（每轮必检）**

Phase 3 保存时，检查本轮是否有题目进入过 Explanation Mode。如果有，**必须**将追问内容融入对应 `guides/{topic}-guide.md`：

**融入规则：**

1. 读取已有 guide 全文
2. 追问内容与已有 section 相关 → **融入该 section**（补充细节、追加代码示例、扩展对比表格）
3. 追问内容是新知识点 → 在合适位置**插入新 section**（不是追加到末尾）
4. 保持文档整体结构连贯，不做简单堆砌

**本轮无 Explanation Mode → 跳过，Report 中注明「本轮无讲解追问」。**

### 3.5 Report

Report **必须包含 guide 状态行**：

```
已保存：
  .interview.json — 进度更新
  index.md        — Q11-Q20 追加
  topics/redis.md — Q12, Q15, Q18（新建）
Guide 状态：
  guides/redis-guide.md — 融入「缓存穿透」section（补充布隆过滤器实现细节）
  guides/gc-guide.md — 新建（答对率 29%）
  （或：本轮无讲解追问，guide 未更新）
```

## Phase 4: Continue

1. 读 `.interview.json`（不读 `index.md`）。
2. `AskUserQuestion` 展示覆盖统计 → 出新题 / 复习错题 / 结束。
3. 出新题 → 同 Phase 1 出题 + Phase 2 答题 + Phase 3 保存 → 回到 Phase 4。
4. 复习错题 → Phase 5。

**缓存规则：** `.interview.json` Phase 0 读取后复用上下文，不重复 Read。仅 Phase 3 写入后重读。

## Phase 5: Review Mode（复习模式）

> 不出新题，从历史 ❌/⏭️ 题目中随机抽取。

### 5.1 选题

用 `.interview.json` 的 `questionTitles` + topic 统计筛选错题，随机抽 5 道（不足全纳入）。**不批量读 topic 文件，答题时按需读取。**

`AskUserQuestion` 展示复习计划 → 开始复习 / 换一批 / 返回。

### 5.2 答题

逐题作答。每题先展示上次作答记录供对比，再出题。答错进入 Explanation Mode。

全部完成后 `AskUserQuestion` 展示复习总结（✅/⚠️/❌ + 对比上次结果）→ 再复习一批 / 出新题 / 结束。

### 5.3 更新记录

- `topics/{topic}.md` — 追加 `> 🔄 {日期} 复习：✅/⚠️/❌`
- `.interview.json` — 更新答对率（旧结果被新结果替换）
- `index.md` — 更新该题的评估标记（纯展示同步更新）
- `guides/{topic}-guide.md` — 讲解追问写入（同 3.4）

## Gotchas

| What happened | Rule |
|---------------|------|
| `.interview.json` 存在但 `index.md` 缺失 | 继续，index.md 纯展示不影响出题 |
| topic 文件有重复标题 | 追加后缀：`Q5. sync.Map 原理 (2)` |
| 用户说「不知道」全部题目 | 下 3 题降低难度再逐步恢复 |
| `topics/` 或 `guides/` 缺失 | `mkdir -p` 创建 |
| 复习模式错题不足 5 道 | 全部纳入，不凑数 |
| 触发词含「复习」但无会话 | 提示需先有会话，引导新建或选择已有会话 |
