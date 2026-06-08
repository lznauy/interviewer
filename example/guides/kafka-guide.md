# Kafka 核心知识点解析

## 1. 架构概念

### 核心组件

```
Producer → Broker Cluster → Consumer Group
              ↕
         ZooKeeper / KRaft
```

| 组件 | 作用 |
|------|------|
| Broker | Kafka 服务节点，存储和转发消息 |
| Topic | 逻辑消息分类，由多个 Partition 组成 |
| Partition | 物理分区，有序、不可变的消息队列 |
| Consumer Group | 消费者组，组内每个 consumer 独占一个 partition |
| Offset | 消费者在 partition 中的消费位置 |

---

## 2. 分区机制

### 为什么要分区

1. **并行消费** — 一个 partition 只能被组内一个 consumer 消费，N 个 partition = 最多 N 个并行消费者
2. **水平扩展** — 分散到多个 broker，突破单机存储和带宽限制
3. **顺序保证** — 单个 partition 内消息有序（全局不保证）

### 分区分配策略

| 策略 | 原理 | 特点 |
|------|------|------|
| Range | 按分区号连续分配 | 简单，但可能不均 |
| RoundRobin | 所有分区轮询分配 | 更均匀，要求同组消费相同 topic |
| Sticky | 尽量保持上次分配 | 减少 rebalance 迁移开销 |
| CooperativeSticky | 增量式 rebalance | 不停止消费，渐进式重分配 |

### 消费者数量 vs 分区数

```
消费者 < 分区数：部分消费者消费多个分区
消费者 = 分区数：每个消费者恰好一个分区（最佳）
消费者 > 分区数：多出的消费者空闲（浪费）
```

**结论：** 分区数是消费并行度的**上限**。

---

## 3. Rebalance

### 触发条件

1. 消费者加入/离开组
2. 消费者心跳超时（`session.timeout.ms`）
3. 消费者 poll 超时（`max.poll.interval.ms`）
4. Topic 分区数变化

### Rebalance 过程

1. 消费者向 Coordinator 发送 JoinGroup 请求
2. Leader 消费者收到所有成员信息，执行分配策略
3. Leader 发送 SyncGroup，将分配结果同步给所有成员
4. 所有成员开始消费各自分配到的分区

**问题：** Rebalance 期间所有消费者**停止消费**，耗时可能几十秒到几分钟。

### 减少 Rebalance

```properties
# 心跳间隔（建议 session.timeout 的 1/3）
heartbeat.interval.ms=3000

# 会话超时
session.timeout.ms=10000

# 单次 poll 最大处理时间
max.poll.interval.ms=300000

# 单次 poll 最大消息数
max.poll.records=500
```

---

## 4. 消息可靠性

### Producer 端

```properties
# 所有 ISR 副本确认（最安全）
acks=all

# 重试次数
retries=2147483647

# 幂等（防重复消息）
enable.idempotence=true
```

### Broker 端

```
replication.factor=3           # 副本数
min.insync.replicas=2          # 最少 ISR 副本数
unclean.leader.election.enable=false  # 禁止非 ISR 成为 leader
```

### Consumer 端

```properties
# 手动提交 offset（更可靠）
enable.auto.commit=false

# 处理完消息后再提交
consumer.commitSync()
```

---

## 5. 高效原因

1. **顺序写磁盘** — 追加写 partition，比随机写快 1000 倍+
2. **零拷贝** — `sendfile()` 直接从 page cache 发送到网卡，不经过用户态
3. **批量处理** — producer/consumer 都可以批量发送/拉取
4. **分区并行** — 多个 partition 可以并行读写
5. **页缓存** — 消息写入 page cache，读取可能直接命中缓存

---

## 6. 常见面试题

**Q：如何保证消息顺序？**
A：同一个 partition 内有序。将需要顺序的消息用相同 key 发送到同一 partition。

**Q：如何保证消息不丢？**
A：Producer `acks=all` + 重试；Broker 设置 `min.insync.replicas`；Consumer 手动提交 offset。

**Q：如何保证消息不重复？**
A：Producer 端幂等（`enable.idempotence=true`）；Consumer 端做业务去重（幂等写入 / 唯一 ID 去重表）。

**Q：Kafka 和 RabbitMQ 的区别？**
A：Kafka 是分布式日志系统，高吞吐、适合大数据流；RabbitMQ 是传统消息队列，支持复杂路由、适合业务消息。
