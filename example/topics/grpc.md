# gRPC 面试题

## Q7. HTTP/2 与流式通信

### 问题

gRPC 底层基于什么协议？它有哪几种通信模式？你在 IM 项目中用 gRPC 主要是哪种模式，为什么选它而不是 HTTP REST？

### 答案

HTTP/2 协议，四种模式（unary、客户端流、服务端流、双向流），IM 用双向流。

#### 评估
✅

#### 详细解析

gRPC 基于 HTTP/2，四种通信模式：Unary / Client Streaming / Server Streaming / Bidirectional Streaming。

选 gRPC 而非 WebSocket 的原因：多语言互操作、Protobuf 序列化更紧凑高效、内置流控/超时/负载均衡。

HTTP/2 优势：多路复用（无队头阻塞）、头部压缩（HPACK）、服务端推送、二进制分帧。
