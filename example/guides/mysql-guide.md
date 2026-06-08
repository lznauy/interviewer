# MySQL 核心知识点解析

## 1. MVCC（多版本并发控制）

### 核心概念

MVCC 让读操作不加锁，通过版本链实现"快照读"，解决读写冲突。

### 底层原理

**隐藏列（每行都有）：**
- `DB_TRX_ID` — 最后修改该行的事务 ID
- `DB_ROLL_PTR` — 回滚指针，指向 undo log 中的上一个版本

**版本链：** 每次更新都会把旧版本写入 undo log，通过 roll_pointer 串成链表。

```
当前行 (trx_id=300) → undo log (trx_id=200) → undo log (trx_id=100)
```

### ReadView

读取数据时，需要判断版本链中哪个版本对当前事务可见。

**四个核心字段：**
| 字段 | 含义 |
|------|------|
| `creator_trx_id` | 创建该 ReadView 的事务 ID |
| `m_ids` | 创建时所有**活跃**（未提交）事务 ID 列表 |
| `min_trx_id` | m_ids 中的最小值 |
| `max_trx_id` | 系统下一个要分配的事务 ID（当前最大 ID + 1） |

**可见性判断流程：**
```
if trx_id < min_trx_id:
    可见（事务在 ReadView 创建前已提交）
elif trx_id >= max_trx_id:
    不可见（事务在 ReadView 创建后才开始）
elif trx_id in m_ids:
    不可见（事务在 ReadView 创建时还未提交）
else:
    可见（事务在 ReadView 创建前已提交，但不在 m_ids 中）
```

### 事务隔离级别对比

| 级别 | ReadView 创建时机 | 能否防幻读 |
|------|-------------------|-----------|
| READ COMMITTED | **每次** SELECT 都创建新的 | 不能 |
| REPEATABLE READ | **第一次** SELECT 创建，之后复用 | 能（快照读） |

**注意：** RR 下当前读（`SELECT ... FOR UPDATE`）仍然会读到最新数据，需要靠间隙锁防幻读。

---

## 2. 索引原理

### B+ 树结构

InnoDB 用 B+ 树做索引：
- **非叶子节点** — 只存 key，不存数据（一个页能放更多 key → 树更矮）
- **叶子节点** — 存数据，叶子之间用双向链表连接（支持范围查询）
- **聚簇索引** — 主键索引，叶子节点存完整行数据
- **二级索引** — 叶子节点存主键值，查到后需要**回表**

### 索引失效场景

| 场景 | 原因 |
|------|------|
| `WHERE age + 1 = 20` | 对列做运算 |
| `WHERE name LIKE '%张'` | 左模糊 |
| `WHERE phone = 13800138000` | 隐式类型转换（phone 是 varchar） |
| `WHERE a = 1 AND b = 2` | 联合索引不满足最左前缀（索引是 (b, a)） |

---

## 3. 事务与锁

### InnoDB 锁类型

- **行锁** — 锁住索引记录（不是锁住行！没走索引会退化为表锁）
- **间隙锁 (Gap Lock)** — 锁住索引记录之间的间隙，防幻读
- **临键锁 (Next-Key Lock)** — 行锁 + 间隙锁，左开右闭区间

### 死锁

```sql
-- 事务 A
UPDATE t SET name = 'a' WHERE id = 1; -- 锁住 id=1
UPDATE t SET name = 'a' WHERE id = 2; -- 等待 id=2

-- 事务 B
UPDATE t SET name = 'b' WHERE id = 2; -- 锁住 id=2
UPDATE t SET name = 'b' WHERE id = 1; -- 等待 id=1 → 死锁
```

排查：`SHOW ENGINE INNODB STATUS` 查看死锁日志。
