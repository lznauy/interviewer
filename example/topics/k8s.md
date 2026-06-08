# K8S 面试题

## Q5. Pod 生命周期与健康检查

### 问题

Kubernetes 中，一个 Pod 从创建到运行，会经历哪些状态（Phase）？`livenessProbe` 和 `readinessProbe` 分别是做什么的？如果 liveness 探针失败会怎样？

### 答案

知道存活探针，对容器生命周期有概念，但混淆了 Pod Phase 和容器状态。

#### 评估
⚠️

#### 详细解析

Pod Phase：

| Phase | 含义 |
|-------|------|
| Pending | 已创建但未就绪（镜像拉取、调度中） |
| Running | 至少一个容器在运行 |
| Succeeded | 所有容器正常退出 |
| Failed | 至少一个容器异常退出 |
| Unknown | 状态获取失败 |

两个探针：
- livenessProbe（存活探针）— 失败 → kubelet 重启容器
- readinessProbe（就绪探针）— 失败 → 从 Service Endpoints 移除，不转发流量
