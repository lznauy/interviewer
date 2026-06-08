# Redis 面试题

## Q4. 分布式锁实现与续约机制

### 问题

用 Redis 实现分布式锁，`SET key value NX EX` 的基本流程是怎样的？如果业务执行时间超过了锁的过期时间，会出现什么问题？怎么解决？

### 答案

未答出

#### 评估
❌

#### 详细解析

基本流程：`SET lock_key unique_value NX EX 30`（NX 互斥，EX 防死锁，unique_value 防误删）。释放用 Lua 脚本先比对 value 再 DEL。

超时问题：锁过期 → 其他客户端拿到锁 → 两个客户端同时持有锁。

解决方案：锁续期（看门狗机制）、RedLock（多数节点加锁成功）、fencing token（单调递增 token 校验）。

---

## Q9. 内存优化与数据结构选择

### 问题

Redis 存储 100 万个用户信息（每个有 id、name、age），你会选择什么数据结构？Hash 和 String 存储同一份数据，内存占用有什么区别？Redis 有什么省内存的配置？

### 答案

未答出

#### 评估
❌

#### 详细解析

用 Hash，一个 key 存一个用户的所有字段。

Hash vs String 内存区别：
- String：每个字段独立 key，100万用户 × 3字段 = 300万个 key，每个都有 dictEntry/SDS/RedisObject 开销
- Hash：100万个 Hash key，小 Hash 用 ziplist/listpack 编码，连续内存无指针开销

省内存配置：
- `hash-max-ziplist-entries 128`
- `hash-max-ziplist-value 64`

核心原则：小对象用紧凑编码，避免独立分配。
