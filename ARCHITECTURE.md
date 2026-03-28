# GeeCache 架构图解

本文档使用 Mermaid 图表详细说明 GeeCache 分布式缓存系统的架构设计和工作原理。

## 目录

- [1. 整体架构演进图](#1-整体架构演进图)
- [2. LRU 缓存工作流程](#2-lru-缓存工作流程)
- [3. LRU 数据结构](#3-lru-数据结构)
- [4. 单机缓存查询流程](#4-单机缓存查询流程)
- [5. HTTP 服务架构](#5-http-服务架构)
- [6. 一致性哈希原理](#6-一致性哈希原理)
- [7. 分布式节点查询流程](#7-分布式节点查询流程)
- [8. SingleFlight 防缓存击穿](#8-singleflight-防缓存击穿)
- [9. 缓存击穿问题对比](#9-缓存击穿问题对比)
- [10. Protobuf vs JSON 对比](#10-protobuf-vs-json-对比)
- [11. 完整查询流程](#11-完整查询流程)
- [12. 核心组件关系图](#12-核心组件关系图)
- [13. 分层架构图](#13-分层架构图)
- [14. 数据流向图](#14-数据流向图)

---

## 1. 整体架构演进图

展示 GeeCache 从 Day 1 到 Day 7 的功能演进过程。

```mermaid
graph LR
    A1[Day 1<br/>LRU基础<br/>双向链表+HashMap] --> A2[Day 2<br/>单机缓存<br/>Group+并发控制]
    A2 --> A3[Day 3<br/>HTTP服务<br/>RESTful API]
    A3 --> A4[Day 4<br/>一致性哈希<br/>虚拟节点]
    A4 --> A5[Day 5<br/>分布式节点<br/>多节点协作]
    A5 --> A6[Day 6<br/>防缓存击穿<br/>SingleFlight]
    A6 --> A7[Day 7<br/>Protobuf<br/>二进制通信]

    style A1 fill:#e1f5ff
    style A2 fill:#b3e5fc
    style A3 fill:#81d4fa
    style A4 fill:#4fc3f7
    style A5 fill:#29b6f6
    style A6 fill:#03a9f4
    style A7 fill:#0288d1
```

---

## 2. LRU 缓存工作流程

描述 LRU (Least Recently Used) 缓存算法的完整工作流程。

```mermaid
flowchart TD
    Start([访问 key]) --> Check{key 在缓存中?}

    Check -->|存在| Move[将节点移到队尾]
    Move --> Return1[返回 value]

    Check -->|不存在| Add[新增节点到队尾]
    Add --> UpdateMap[更新 HashMap]
    UpdateMap --> CheckMem{超过内存限制?}

    CheckMem -->|是| Evict[删除队首节点<br/>最近最少使用]
    CheckMem -->|否| Return2[返回 value]
    Evict --> DeleteMap[从 HashMap 删除]
    DeleteMap --> Callback{有回调函数?}
    Callback -->|是| CallFunc[执行 OnEvicted]
    Callback -->|否| Return2
    CallFunc --> Return2

    Return1 --> End([结束])
    Return2 --> End

    style Start fill:#4caf50
    style End fill:#f44336
    style Evict fill:#ff9800
```

---

## 3. LRU 数据结构

展示 LRU 缓存的核心数据结构：HashMap + 双向链表。

```mermaid
graph LR
    subgraph HashMap["HashMap (快速查找)"]
        H1["key1 → *Node1"]
        H2["key2 → *Node2"]
        H3["key3 → *Node3"]
    end

    subgraph LinkedList["双向链表 (LRU队列)"]
        direction LR
        Head[队首<br/>最久未用] <--> N1[Node3<br/>key3:value3]
        N1 <--> N2[Node2<br/>key2:value2]
        N2 <--> N3[Node1<br/>key1:value1]
        N3 <--> Tail[队尾<br/>最近使用]
    end

    H3 -.指向.-> N1
    H2 -.指向.-> N2
    H1 -.指向.-> N3

    style Head fill:#f44336
    style Tail fill:#4caf50
    style HashMap fill:#e3f2fd
    style LinkedList fill:#fff3e0
```

---

## 4. 单机缓存查询流程

Day 2 实现的单机并发缓存查询序列图。

```mermaid
sequenceDiagram
    participant User as 用户
    participant Group as Group
    participant Cache as cache
    participant LRU as LRU Cache
    participant Getter as Getter

    User->>Group: Get(key)
    Group->>Cache: get(key)

    alt 缓存命中
        Cache->>LRU: Get(key)
        LRU-->>Cache: value, true
        Cache-->>Group: ByteView, true
        Group-->>User: value (缓存命中)
    else 缓存未命中
        Cache->>LRU: Get(key)
        LRU-->>Cache: nil, false
        Cache-->>Group: ByteView, false
        Group->>Group: load(key)
        Group->>Getter: Get(key)
        Note over Getter: 从数据库/文件获取数据
        Getter-->>Group: bytes, nil
        Group->>Cache: add(key, value)
        Cache->>LRU: Add(key, value)
        LRU->>LRU: 可能触发淘汰
        Group-->>User: value (加载成功)
    end

    Note over Cache: 所有操作都有 Mutex 保护
```

---

## 5. HTTP 服务架构

Day 3 实现的 HTTP 服务端架构。

```mermaid
flowchart TD
    C1[客户端发起请求] -->|GET /_geecache/group/key| H1[HTTPPool.ServeHTTP]

    H1 --> H2[解析 URL 路径]
    H2 --> H3{路径合法?}

    H3 -->|否| E1[返回 400 错误]
    H3 -->|是| H4[提取 groupName 和 key]

    H4 --> G1[GetGroup by groupName]
    G1 --> G2{Group 存在?}

    G2 -->|否| E2[返回 404 错误]
    G2 -->|是| G3[Group.Get by key]

    G3 --> G4[查询缓存]
    G4 --> R1[返回 ByteView]
    R1 --> H5[序列化为 bytes]
    H5 --> H6[返回 200 OK + data]

    style H1 fill:#81d4fa
    style G3 fill:#4fc3f7
    style E1 fill:#f44336
    style E2 fill:#f44336
    style H6 fill:#4caf50
```

---

## 6. 一致性哈希原理

Day 4 实现的一致性哈希算法原理图。

```mermaid
graph TB
    subgraph HashRing["哈希环 (0 - 2^32-1)"]
        direction TB

        R0[0]
        R1[Node A<br/>hash=100]
        R2[Node A-1<br/>hash=200<br/>虚拟节点]
        R3[Node B<br/>hash=500]
        R4[Node B-1<br/>hash=600]
        R5[Node C<br/>hash=900]
        R6[Key1<br/>hash=150]
        R7[Key2<br/>hash=550]
        R8[2^32-1]

        R0 -.顺时针.-> R1
        R1 --> R2
        R2 --> R6
        R6 -.找到最近节点.-> R3
        R3 --> R4
        R4 --> R7
        R7 -.找到最近节点.-> R5
        R5 --> R8
        R8 -.环形.-> R0
    end

    Key1[Key1] -.hash key1=150.-> R6
    Key2[Key2] -.hash key2=550.-> R7

    R6 -.路由到.-> R3
    R7 -.路由到.-> R5

    style R1 fill:#4caf50
    style R2 fill:#81c784
    style R3 fill:#2196f3
    style R4 fill:#64b5f6
    style R5 fill:#ff9800
    style R6 fill:#ffeb3b
    style R7 fill:#ffeb3b
```

---

## 7. 分布式节点查询流程

Day 5 实现的分布式多节点协作查询流程。

```mermaid
sequenceDiagram
    participant User as 用户
    participant NodeA as Node A
    participant Picker as PeerPicker
    participant NodeB as Node B
    participant DB as 数据库

    User->>NodeA: Get("key123")
    NodeA->>NodeA: 检查本地缓存

    alt 本地缓存命中
        NodeA-->>User: 返回数据 (本地)
    else 本地缓存未命中
        NodeA->>Picker: PickPeer("key123")
        Picker->>Picker: hash("key123") = 550
        Picker->>Picker: 在哈希环找最近节点

        alt 应该由其他节点处理
            Picker-->>NodeA: NodeB, true
            NodeA->>NodeB: HTTP GET<br/>/_geecache/group/key123

            alt NodeB 有缓存
                NodeB-->>NodeA: 200 OK, data
                NodeA->>NodeA: 写入本地缓存
                NodeA-->>User: 返回数据 (远程)
            else NodeB 也没缓存
                NodeB->>DB: 从数据源加载
                DB-->>NodeB: data
                NodeB->>NodeB: 写入缓存
                NodeB-->>NodeA: 200 OK, data
                NodeA->>NodeA: 写入本地缓存
                NodeA-->>User: 返回数据
            end

        else 应该由本节点处理
            Picker-->>NodeA: nil, false
            NodeA->>DB: 从数据源加载
            DB-->>NodeA: data
            NodeA->>NodeA: 写入缓存
            NodeA-->>User: 返回数据 (本地加载)
        end
    end
```

---

## 8. SingleFlight 防缓存击穿

Day 6 实现的 SingleFlight 机制，防止缓存击穿。

```mermaid
sequenceDiagram
    participant R1 as 请求1
    participant R2 as 请求2
    participant R3 as 请求3
    participant SF as SingleFlight
    participant Getter as Getter慢操作

    Note over R1,R3: 3个请求同时访问 hot_key

    R1->>SF: Get(hot_key)
    R2->>SF: Get(hot_key)
    R3->>SF: Get(hot_key)

    SF->>SF: 检查是否有进行中的请求
    Note over SF: 发现是首次请求

    SF->>Getter: 执行 Get(hot_key)
    Note over R2,R3: 请求2和3进入等待状态
    Note over Getter: 执行慢操作(查数据库)
    Getter-->>SF: 返回 value

    SF->>SF: 存储结果并广播

    SF-->>R1: value (执行者)
    SF-->>R2: value (等待者)
    SF-->>R3: value (等待者)

    Note over R1,R3: 3个请求获得相同结果<br/>但只执行了1次数据库查询
```

---

## 9. 缓存击穿问题对比

对比使用和不使用 SingleFlight 的区别。

```mermaid
graph TB
    subgraph Without["❌ 没有 SingleFlight"]
        W1[请求1] -->|查询 hot_key| WDB1[数据库]
        W2[请求2] -->|查询 hot_key| WDB2[数据库]
        W3[请求3] -->|查询 hot_key| WDB3[数据库]
        W4[请求4] -->|查询 hot_key| WDB4[数据库]

        WDB1 --> WR1[结果1]
        WDB2 --> WR2[结果2]
        WDB3 --> WR3[结果3]
        WDB4 --> WR4[结果4]
    end

    subgraph With["✅ 使用 SingleFlight"]
        S1[请求1] -->|第一个到达| SF[SingleFlight]
        S2[请求2] -->|等待| SF
        S3[请求3] -->|等待| SF
        S4[请求4] -->|等待| SF

        SF -->|只查询一次| SDB[数据库]
        SDB --> SR[结果]
        SR -.广播.-> S1
        SR -.广播.-> S2
        SR -.广播.-> S3
        SR -.广播.-> S4
    end

    style Without fill:#ffebee
    style With fill:#e8f5e9
    style WDB1 fill:#f44336
    style WDB2 fill:#f44336
    style WDB3 fill:#f44336
    style WDB4 fill:#f44336
    style SDB fill:#4caf50
```

---

## 10. Protobuf vs JSON 对比

Day 7 使用 Protobuf 优化通信性能。

```mermaid
graph LR
    subgraph JSON["JSON 序列化 (Day 3-6)"]
        J1["{ 'key': 'user123', 'value': 'data' }"]
        J2[体积大<br/>约200 bytes]
        J3[解析慢<br/>文本解析]
    end

    subgraph Protobuf["Protobuf 序列化 (Day 7)"]
        P1["二进制数据<br/>0x08 0x01 0x12..."]
        P2[体积小<br/>约50 bytes]
        P3[解析快<br/>二进制解析]
    end

    JSON --> Arrow[性能提升 4x] --> Protobuf

    style JSON fill:#ffccbc
    style Protobuf fill:#c8e6c9
    style Arrow fill:#fff9c4
```

---

## 11. 完整查询流程

Day 7 最终版本的完整数据查询流程。

```mermaid
flowchart TD
    Start([用户请求 key]) --> Local{本地缓存?}

    Local -->|命中| Return1[返回数据]
    Local -->|未命中| SF{SingleFlight<br/>检查}

    SF -->|有进行中请求| Wait[等待结果]
    SF -->|首次请求| Picker{PeerPicker<br/>选择节点}

    Picker -->|远程节点| Remote[HTTP + Protobuf<br/>请求远程节点]
    Picker -->|本地节点| GetLocal[调用 Getter]

    Remote --> RemoteCache{远程缓存?}
    RemoteCache -->|命中| GetRemote[获取远程数据]
    RemoteCache -->|未命中| RemoteLoad[远程节点加载]

    GetRemote --> LocalStore1[写入本地缓存]
    RemoteLoad --> RemoteStore[远程写入缓存]
    RemoteStore --> LocalStore1

    GetLocal --> DB[(数据库/<br/>文件系统)]
    DB --> LocalStore2[写入本地缓存]

    LocalStore1 --> Broadcast[SingleFlight<br/>广播结果]
    LocalStore2 --> Broadcast
    Wait --> Broadcast

    Broadcast --> Return2[返回数据]
    Return1 --> End([结束])
    Return2 --> End

    style Start fill:#4caf50
    style End fill:#f44336
    style SF fill:#2196f3
    style Picker fill:#ff9800
    style DB fill:#9c27b0
```

---

## 12. 核心组件关系图

展示 GeeCache 各个核心组件之间的关系。

```mermaid
classDiagram
    class Group {
        -string name
        -Getter getter
        -cache mainCache
        -PeerPicker peers
        +Get(key) ByteView
        +load(key) ByteView
        +getLocally(key) ByteView
        +RegisterPeers(peers)
    }

    class cache {
        -Mutex mu
        -LRU lru
        -int64 cacheBytes
        +add(key, value)
        +get(key) ByteView
    }

    class LRU {
        -map cache
        -list ll
        -int64 maxBytes
        +Add(key, value)
        +Get(key) Value
        +RemoveOldest()
    }

    class HTTPPool {
        -string self
        -string basePath
        -ConsistentHash peers
        +ServeHTTP(w, r)
        +Set(peers)
        +PickPeer(key) PeerGetter
    }

    class ConsistentHash {
        -int replicas
        -slice keys
        -map hashMap
        +Add(keys)
        +Get(key) string
    }

    class SingleFlight {
        -map calls
        +Do(key, fn) interface
    }

    class Getter {
        <<interface>>
        +Get(key) bytes
    }

    class PeerPicker {
        <<interface>>
        +PickPeer(key) PeerGetter
    }

    class PeerGetter {
        <<interface>>
        +Get(group, key) bytes
    }

    Group --> cache
    cache --> LRU
    Group --> Getter
    Group --> PeerPicker
    Group ..> SingleFlight
    HTTPPool ..|> PeerPicker
    HTTPPool ..|> PeerGetter
    HTTPPool --> ConsistentHash
```

---

## 13. 分层架构图

GeeCache 的完整分层架构设计。

```mermaid
flowchart TB
    subgraph Layer1[表示层]
        HTTP[HTTP Server<br/>RESTful API]
        PB[Protobuf<br/>二进制序列化]
    end

    subgraph Layer2[分布式层]
        PP[PeerPicker<br/>节点选择器]
        CH[ConsistentHash<br/>一致性哈希]
        PG[PeerGetter<br/>远程调用]
    end

    subgraph Layer3[缓存控制层]
        G[Group<br/>缓存命名空间]
        SF[SingleFlight<br/>防击穿]
        GT[Getter<br/>数据加载器]
    end

    subgraph Layer4[存储层]
        C[cache<br/>并发安全封装]
        LRU[LRU Cache<br/>内存淘汰]
    end

    subgraph Layer5[数据源]
        DB[(Database)]
        FS[(FileSystem)]
        API[(External API)]
    end

    HTTP --> G
    PB --> G
    G --> PP
    G --> SF
    PP --> CH
    PP --> PG
    SF --> GT
    G --> C
    C --> LRU
    GT --> DB
    GT --> FS
    GT --> API

    style Layer1 fill:#e3f2fd
    style Layer2 fill:#fff3e0
    style Layer3 fill:#e8f5e9
    style Layer4 fill:#fce4ec
    style Layer5 fill:#f3e5f5
```

---

## 14. 数据流向图

简化版的完整数据流向图。

```mermaid
flowchart LR
    U[用户请求] --> H[HTTP层]
    H --> G[Group层]
    G --> SF{SingleFlight}
    SF --> C{缓存检查}

    C -->|命中| R1[返回数据]
    C -->|未命中| P{节点选择}

    P -->|本地| L[本地加载]
    P -->|远程| RM[远程节点]

    L --> DB[(数据源)]
    RM --> RC[远程缓存]

    DB --> W1[写入缓存]
    RC --> W2[写入本地]

    W1 --> R2[返回数据]
    W2 --> R2

    R1 --> U
    R2 --> U

    style U fill:#4caf50
    style SF fill:#2196f3
    style C fill:#ff9800
    style DB fill:#9c27b0
```

---

## 使用说明

这些图表可以在支持 Mermaid 的 Markdown 渲染器中查看，例如：

- GitHub
- GitLab
- Typora
- VS Code (需要安装 Mermaid 插件)
- 在线工具: https://mermaid.live/

## 学习建议

建议按照以下顺序学习这些图表：

1. **图 1**: 了解整体演进路径
2. **图 2-3**: 理解 LRU 基础（Day 1）
3. **图 4**: 理解单机缓存（Day 2）
4. **图 5**: 理解 HTTP 服务（Day 3）
5. **图 6**: 理解一致性哈希（Day 4）
6. **图 7**: 理解分布式架构（Day 5）
7. **图 8-9**: 理解缓存击穿防护（Day 6）
8. **图 10-11**: 理解性能优化（Day 7）
9. **图 12-14**: 理解整体架构

配合源代码和 `doc/` 目录下的详细文档一起学习效果最佳！
