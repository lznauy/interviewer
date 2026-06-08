---
name: interview
description: "Based on a resume, generates technical interview questions, conducts one-by-one Q&A, evaluates answers, and saves results organized by topic. Supports multi-round continuation. Triggers on '面试, mock interview, 模拟面试, interview prep, 帮我准备面试, 想练面试'."
when_to_use: "面试, mock interview, 模拟面试, interview prep, 帮我准备面试, 想练面试, 练习面试, 准备八股文, 帮我出题"
metadata:
  version: "1.2.0"
---

# Interview: Resume-Driven Technical Q&A

Prefix your first line with 🥷 inline, not as its own paragraph.

## Directory Structure

```
{interview_dir}/
├── .interview.json          # 元信息（标识 + 简历 + 进度 + 覆盖统计）
├── index.md                 # 题目总览表 + 主题文件链接
├── topics/                  # 按主题分类的题目文件
│   ├── sync.md
│   ├── channel.md
│   ├── redis.md
│   └── ...
└── guides/                  # 薄弱知识点技术解析文档
    ├── gc-guide.md
    ├── network-guide.md
    └── ...
```

## Phase 0: Session Detection

### 0.1 Auto-detect

**Step 1:** `test -f .interview.json` → YES → continuation, skip to Phase 4.

**Step 2:** `find . -maxdepth 2 -name ".interview.json"` → Found → `AskUserQuestion`:

```json
{
  "questions": [{
    "question": "发现已有面试记录，选择哪个？",
    "header": "选择题库",
    "options": [
      {"label": "bytedance-backend/", "description": "35 题, 答对率 62%"},
      {"label": "Go_Interview/", "description": "20 题, 答对率 70%"},
      {"label": "新建面试", "description": "基于简历创建新题库"}
    ],
    "multiSelect": false
  }]
}
```

**Step 3:** Nothing found → proceed to 0.2.

### 0.2 New session

1. `ls resume.*` → Found → read, extract info, `AskUserQuestion` to confirm. Not found → ask user to provide.
2. Ask storage directory via direct text (default: current dir).
3. Target dir has `.interview.json` → `AskUserQuestion`: 继续 / 覆盖. Else → `mkdir -p topics guides`.

## Phase 1: Generate Questions (10)

**Reading strategy:**

| File | Action |
|------|--------|
| `.interview.json` | Full read — session state, tech stack, topic coverage |
| `index.md` | **Full read** — question titles + topics for dedup |
| `topics/*.md` | **Never read** unless user asks to review a specific question |
| `guides/*.md` | **Never read** during interview flow |

**Dedup:** Read full `index.md`. For each new question, check against all existing titles — same topic OK, same question not. Match by meaning, not exact string.

**Topic coverage analysis** from `.interview.json` → `topics`:

1. **未覆盖** (in techStack but not in topics) → must ask
2. **覆盖少** (lowest questions count) → prioritize
3. **答对率低** (lowest rate) → weight 2-3 questions
4. **已充分覆盖** (high count + high rate) → skip or minimize

**Difficulty:** ⭐⭐⭐ x3, ⭐⭐⭐⭐ x4, ⭐⭐⭐⭐⭐ x3. Later rounds skew harder (⭐⭐⭐ x2, ⭐⭐⭐⭐⭐ x4).

**Coverage:** ≥3 distinct tech areas per round. Prioritize resume projects over listed skills.

**Question types:** 底层实现 / 原理对比 / 设计决策 / 踩坑经验 / 调优实战.

**Present plan via `AskUserQuestion`:**

```json
{
  "questions": [{
    "question": "本轮 10 道题：\n1. ⭐⭐⭐   Go — channel 底层实现\n2. ⭐⭐⭐⭐  Go — sync.Map 读写分离原理\n...\n确认开始？",
    "header": "出题计划",
    "options": [
      {"label": "开始", "description": "按计划出题"},
      {"label": "调整", "description": "我想换几道题"}
    ],
    "multiSelect": false
  }]
}
```

## Phase 2: Interview (One at a Time)

**Direct text question** (not `AskUserQuestion`):

```
Q1/10 ⭐⭐⭐⭐
Go 的 channel 底层是怎么实现的？make(chan int) 和 make(chan int, 10) 在内存布局上有什么区别？

（回复"跳过"或"不知道"可跳过本题）
```

**Evaluate:**

```
✅ 正确 — 说到了 hchan 结构和环形队列，追问：晋升机制的触发条件？
⚠️ 部分正确 — 知道两个 map，但漏掉了 misses 计数和晋升时机
❌ 未答出 — 核心点是 xxx，关联到 yyy
```

**Follow-up:** ✅ → deeper question. ⚠️ → give hint. ❌ → record, move on.

**After 10 questions, `AskUserQuestion`:**

```json
{
  "questions": [{
    "question": "本轮：✅ 6 / ⚠️ 2 / ❌ 2\n\n累计覆盖：\nsync      5题 60%  ████████░░\nchannel   4题 25%  ███░░░░░░░\nnetwork   3题  0%  ░░░░░░░░░░  ← 薄弱\n\n未覆盖：K8s、Docker、gRPC\n\n下一步？",
    "header": "本轮完成",
    "options": [
      {"label": "落盘 + 继续", "description": "保存结果，再出 10 道新题"},
      {"label": "仅落盘", "description": "保存结果，本次结束"},
      {"label": "重来", "description": "不保存，重新答这轮"}
    ],
    "multiSelect": false
  }]
}
```

## Phase 3: Classify and Save

### 3.1 Determine categories

Group by topic. Filename = lowercase, hyphenated (`sync.md`, `redis.md`, `k8s.md`...). Create new file in `topics/` if topic doesn't exist.

### 3.2 Write topic files

Append to existing `topics/{topic}.md` or create new. Format:

```markdown
## Q{n}. {题目标题}

### 问题

### 答案

#### 评估
✅/⚠️/❌ + 一句话

#### 详细解析
（标准答案）
```

### 3.3 Update metadata

**`.interview.json`** — update stats. Per-topic update: ✅ → correct+1, ⚠️ → correct+0.5, ❌/⏭️ → no change.

**`index.md`** — append to question table, update topic file list.

### 3.4 Check weak topics → offer study guide

After updating stats, check if any topic meets these conditions:

- **本轮全部 ❌** (本轮回该 topic 的题全错)
- **累计答对率 ≤ 20%** (该 topic 有多题但几乎不会)

If so, `AskUserQuestion`:

```json
{
  "questions": [{
    "question": "你在 network 方向连续答错 3 题，需要生成一份技术解析文档帮你理解吗？",
    "header": "薄弱知识点",
    "options": [
      {"label": "生成", "description": "写一份 network-guide.md 到 guides/"},
      {"label": "不用", "description": "跳过，继续面试"}
    ],
    "multiSelect": false
  }]
}
```

If user confirms → generate `guides/{topic}-guide.md` with:
- 核心概念梳理
- 底层原理图解
- 常见面试题详解
- 与实际项目的关联

### 3.5 Report

```
已保存：
  .interview.json — 进度更新
  index.md        — Q11-Q20 追加
  topics/redis.md — Q12, Q15, Q18（新建）
  topics/gc.md    — Q14, Q19
  guides/gc-guide.md — 已生成（gc 答对率 0%）
```

## Phase 4: Continue

1. Read `.interview.json` + full `index.md`.
2. `AskUserQuestion` with coverage stats → 继续 / 换方向 / 结束.
3. Generate 10 new questions (no duplicates, follow Phase 1 rules).
4. Phase 2 → Phase 3 → Phase 4 loop.

## Gotchas

| What happened | Rule |
|---------------|------|
| `.interview.json` exists but `index.md` missing | Ask to rebuild or start fresh |
| Topic file has duplicate title | Append suffix: `Q5. sync.Map 原理 (2)` |
| User says "不知道" on all questions | Drop difficulty for next 3, then ramp back |
| User asks to review a specific question | Only then read that topic file |
| Multiple `.interview.json` in subdirs | List all, let user pick |
| `topics/` or `guides/` missing | Create with `mkdir -p` |
