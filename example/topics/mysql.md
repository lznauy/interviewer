# MySQL 面试题

## Q3. MVCC 与 InnoDB 事务隔离级别

### 问题

MySQL InnoDB 的 MVCC 是怎么实现的？隐藏列 `trx_id` 和 `roll_pointer` 分别起什么作用？在 `REPEATABLE READ` 隔离级别下，ReadView 是在什么时候创建的？

### 答案

未答出

#### 评估
❌

#### 详细解析

隐藏列：
- `trx_id` — 最后修改该行的事务 ID
- `roll_pointer` — 指向 undo log 中该行的上一个版本（版本链）

ReadView（REPEATABLE READ 下）：
- 创建时机：事务中第一次 SELECT 时创建，之后复用
- 核心字段：`creator_trx_id`、`m_ids`（活跃事务列表）、`min_trx_id`、`max_trx_id`
- 可见性判断：`trx_id < min_trx_id` → 可见；`trx_id ∈ m_ids` → 不可见；`trx_id > max_trx_id` → 不可见

RR 能实现"可重复读"的原因：每次读都用同一个快照。
