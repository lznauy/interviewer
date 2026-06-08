# Go 面试题

## Q1. channel 底层实现与有/无缓冲区别

### 问题

Go 的 channel 底层是怎么实现的？`make(chan int)` 和 `make(chan int, 10)` 在内存布局上有什么区别？

### 答案

无缓冲 vs 有缓冲，缓冲区是环形队列。

#### 评估
⚠️ 说到了核心行为，缺少底层结构体细节

#### 详细解析

channel 底层由 `hchan` 结构体表示：
- `buf` — 环形队列指针
- `sendx` / `recvx` — 收发索引
- `sendq` / `recvq` — 等待队列，存放被 park 的 goroutine（用 `sudog` 链表）
- `lock` — 互斥锁保护并发访问

内存布局区别：
- `make(chan int)` → 只分配 `hchan` 结构体，`buf` 为 nil
- `make(chan int, 10)` → 分配 `hchan` + 额外的环形缓冲区内存（`10 * sizeof(int)`）

**Handoff 机制：** 当接收方到来时，channel 直接从 `sendq` 队头取出 `sudog`，把数据从发送方栈上直接拷贝到接收方栈上，然后调用 `goready()` 唤醒被 park 的 goroutine。

---

## Q2. sync.Map 读写分离原理

### 问题

`sync.Map` 和普通的 `map + sync.RWMutex` 有什么区别？`sync.Map` 的读写分离是怎么实现的？什么场景下用 `sync.Map` 更合适？

### 答案

未答出

#### 评估
❌

#### 详细解析

`sync.Map` 内部维护两个 map：
- `read`（只读 map，`atomic` 访问）— 无锁读
- `dirty`（写入 map，需要加锁）— 新增/更新先写这里

晋升机制：当 `dirty` 中的 key 数量超过 `read` 时，触发 `dirty → read` 切换（`misses` 计数达到阈值）。

适用场景：读多写少、不同 goroutine 操作不同 key。不适用：频繁增删 key、需要遍历。

---

## Q6. GMP 调度模型与 work-stealing

### 问题

Go 的 GMP 调度模型里，G、M、P 分别代表什么？当一个 goroutine 执行系统调用被阻塞时，调度器会怎么处理？

### 答案

未答出

#### 评估
❌

#### 详细解析

| 角色 | 含义 |
|------|------|
| G (Goroutine) | 用户态协程，包含栈、状态、PC |
| M (Machine) | 操作系统线程，真正执行代码 |
| P (Processor) | 逻辑处理器，持有本地运行队列，数量默认 = CPU 核数 |

阻塞处理：G 阻塞 → M 与 P 解绑 → P 找空闲 M 继续执行其他 G → 阻塞的 M 系统调用返回后尝试获取 P，没有则 G 放入全局队列，M 休眠。

work-stealing：P 本地队列空了，从其他 P 偷一半 G 过来执行。

---

## Q10. goroutine 泄漏排查与 channel 死锁

### 问题

Go 程序运行一段时间后内存持续增长，怀疑有 goroutine 泄漏。你会怎么排查？常见的 goroutine 泄漏场景有哪些？channel 使用时容易出现什么死锁情况？

### 答案

pprof 排查，channel 一方还在阻塞收，另一方已经退出。

#### 评估
⚠️ 知道 pprof 和一种泄漏场景

#### 详细解析

排查方法：
- `runtime.NumGoroutine()` 监控数量趋势
- `/debug/pprof/goroutine?debug=1` 查看栈
- `go tool pprof` 分析火焰图

常见泄漏场景：
- channel 只发不收 / 只收不收
- for-range channel 没 close
- HTTP 请求没设 timeout
- 忘记监听 context 取消信号

常见死锁：无缓冲 channel 发送和接收必须同时就绪，否则两边都阻塞。
