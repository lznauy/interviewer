# Redis 核心知识点解析

## 1. 数据结构与编码

### 底层编码

Redis 的 5 种数据类型在底层有多种编码实现：

| 类型 | 小数据编码 | 大数据编码 |
|------|-----------|-----------|
| String | int / embstr (≤44字节) | raw |
| Hash | listpack (ziplist) | hashtable |
| List | listpack | quicklist |
| Set | listpack / intset | hashtable |
| ZSet | listpack | skiplist + hashtable |

**listpack/ziplist 的优势：** 连续内存，无指针开销，CPU cache 友好。但修改可能触发连锁更新（cascade update），所以超过阈值会转换为大数据编码。

### 转换阈值配置

```conf
hash-max-listpack-entries 128    # Hash 字段数超过 128 转 hashtable
hash-max-listpack-value 64       # 字段值超过 64 字节转 hashtable
zset-max-listpack-entries 128
zset-max-listpack-value 64
```

---

## 2. 分布式锁

### 基本实现

```bash
# 加锁：NX 互斥，EX 防死锁，value 是唯一标识
SET lock_key <unique_id> NX EX 30

# 释放：Lua 脚本保证原子性
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
else
    return 0
end
```

### 锁续期（看门狗机制）

业务执行时间可能超过锁的过期时间，导致锁提前释放。

**解决方案：** 后台协程每隔一段时间（如过期时间的 1/3）检查锁是否还持有，如果是则延长过期时间。

```
锁过期 30s → 每 10s 检查一次 → 续期到 30s
```

### RedLock

单个 Redis 节点可能宕机导致锁丢失。

**流程：**
1. 向 N 个独立 Redis 节点（通常 5 个）发起加锁
2. 多数（N/2 + 1）加锁成功才算拿到锁
3. 锁的有效时间 = 过期时间 - 获取锁的耗时

**争议：** Martin Kleppmann 指出 RedLock 依赖时钟同步，不安全。实践中单节点 + 看门狗 够用的场景居多。

---

## 3. 内存优化

### 大 Key 问题

**危害：** 读写阻塞、主从同步延迟、内存不均。

**排查：**
```bash
redis-cli --bigkeys                    # 扫描大 key
redis-cli --memkeys                    # 按内存排序
MEMORY USAGE key                       # 单个 key 内存占用
```

**优化策略：**
- Hash 替代多个 String key（减少元数据开销）
- 合理设置 listpack 阈值
- 大 Hash/Set 拆分（按前缀 hash 分桶）
- 设置合理的 TTL，避免永久 key 堆积

### 淘汰策略

`maxmemory` 满时的淘汰策略：

| 策略 | 说明 |
|------|------|
| `noeviction` | 不淘汰，写入报错（默认） |
| `allkeys-lru` | 所有 key 中淘汰最近最少使用的 |
| `volatile-lru` | 有过期时间的 key 中淘汰 LRU |
| `allkeys-lfu` | 所有 key 中淘汰最不常用的 |
| `volatile-ttl` | 淘汰 TTL 最小的 key |

**推荐：** 缓存场景用 `allkeys-lru` 或 `allkeys-lfu`。

---

## 4. 持久化

### RDB（快照）

- fork 子进程，copy-on-write 生成数据快照
- 优点：恢复快、文件紧凑
- 缺点：可能丢失最后一次快照后的数据

### AOF（追加日志）

- 每次写操作追加到日志文件
- 三种同步策略：`always`（每次写）/ `everysec`（每秒）/ `no`
- 优点：数据更安全
- 缺点：文件大、恢复慢

### 混合持久化（Redis 4.0+）

AOF rewrite 时，先写 RDB 格式，再追加 AOF 日志。兼具两者优点。

---

## 5. 常见面试题

**Q：缓存穿透怎么办？**
A：布隆过滤器拦截不存在的 key；缓存空值设短 TTL。

**Q：缓存击穿怎么办？**
A：热点 key 过期时，用 singleflight 或分布式锁保证只有一个请求查 DB。

**Q：缓存雪崩怎么办？**
A：过期时间加随机值打散；集群部署保高可用；本地缓存兜底。

**Q：Redis 为什么快？**
A：纯内存操作、单线程避免上下文切换和锁、IO 多路复用、高效数据结构。
