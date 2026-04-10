# 🚀 Easy-Chat: 基于 Go-Zero 的高并发分布式即时通讯系统

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go)
![Go-Zero](https://img.shields.io/badge/Framework-Go--Zero-blue)
![Architecture](https://img.shields.io/badge/Architecture-Microservices-orange)
![License](https://img.shields.io/badge/License-MIT-green)

## 📖 项目简介
本项目是一个基于**微服务架构**构建的高可用即时通讯（IM）系统，支持海量用户的单聊、群聊、离线消息增量同步及实时已读回执。
项目深度聚焦于**瞬时高并发洪峰下的消息可靠传输、系统防雪崩与架构的横向拓展**，结合 Kafka 异步削峰与异构存储方案，实现了极端压力下的平滑落库与 100% 零丢包。

## 🛠️ 核心技术栈
* **后端框架：** Go, Go-Zero (gRPC + HTTP)
* **服务治理与网关：** Etcd (注册发现), APISIX (动态路由与鉴权)
* **长连接接入：** Gorilla WebSocket
* **异步与解耦：** Kafka
* **异构存储：** MySQL (核心元数据), MongoDB (海量聊天日志), Redis (状态与缓存)

## ✨ 核心架构与技术亮点

### 1. 微服务架构与 APISIX 智能网关
* 采用 Go-Zero 搭建微服务，基于 Etcd 实现 RPC 服务的动态注册与发现。
* 引入 APISIX 作为 API 统一网关，负责 HTTP 流量的负载均衡与无状态 JWT 鉴权。
* **压测表现：** 核心 API 在 Vegeta 基准测试中，在 `5000 QPS` 下达到 100% 成功率，平均响应延迟控制在 `12.5ms` 极速水平。

### 2. 高可靠 WebSocket 接入层 (im-ws)
* 自主设计长连接网关，基于 `idleTimer` 实现应用层心跳与死链自动清理。
* **ACK 机制：** 针对弱网环境设计了 ACK 机制。利用服务端内存“挂起”策略，将传统“先处理后确认”重构为“先确认再放行”，彻底杜绝网络重传导致的消息重复入库灾难。
* **极致延迟：** 在无中间件直连网络下，端到端聊天延迟最低探至 `3ms`。

### 3. Kafka 异步解耦与洪峰削峰
* **痛点解决：** 针对瞬时万人群发导致的 MongoDB I/O 阻塞与连接池雪崩风险，重构了核心发包链路。
* **流量平抑：** 接入层收到消息后零阻塞全异步投递至 Kafka，由后台 Task-MQ 集群匀速消费。
* **性能跃升：** 使长连接接入层瞬间吞吐量从 `2.3万 QPS` 狂飙至 `19万+ QPS`，前端发送感知耗时从 `2.1s` 骤降至 `0.24s`。

### 4. 异构存储与千万级状态维护
* **专业组件做专业事：** MySQL 保障社交关系强一致性；MongoDB 支撑“读扩散”模式下的海量日志高频存取；Redis Hash 极速判断千万级用户在线状态。
* **离线消息同步算法：** 通过比对 `公共会话总数` 与 `个人已读总数`，实现 O(1) 复杂度的未读红点计算；结合 MongoDB 时间戳游标实现增量消息拉取。
* **Bitmap 已读回执：** 采用位图结构映射群聊消息的已读状态，将数百人的回执空间开销压缩至数十字节。

## 📂 项目结构

```text
├── apps
│   ├── im       # IM 核心服务 (长连接接入、消息路由)
│   ├── social   # 社交服务 (好友关系、群组管理)
│   ├── task     # 异步消费服务 (Kafka 消费、数据落库)
│   └── user     # 用户服务 (登录鉴权、用户信息)
├── pkg          # 公共组件包 (常量、拦截器、鉴权中间件、统一错误码)
├── go.mod       # 依赖管理
└── README.md    # 项目文档