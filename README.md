# GinScaffold

一个Gin框架后端模版
## 快速开始

### 依赖安装

```bash
go mod download
```

### 配置

1. 复制配置文件模板：

```bash
cp configs/config.example.yaml configs/config.yaml
```

2. 编辑 `configs/config.yaml`，配置数据库连接、Redis、Kafka 等信息

### 初始化数据库

在首次运行主程序前，需要先初始化数据库表结构：

```bash
go run cmd/initdb/main.go
```

### 生成Swagger文档

```bash
swag init -g cmd/server/main.go -o docs
```

### 运行

```bash
go run cmd/server/main.go
```

### 构建

```bash
go build -o salesaiagent cmd/server/main.go
```

## 项目结构

```
SalesAIAgent/
├── cmd/                          # 应用程序入口
│   ├── server/                   # API 服务器
│   ├── initdb/                   # 数据库初始化工具
│   ├── asr-worker/               # ASR Worker
│   ├── nlp-worker/               # NLP Worker
│   └── aggregation-worker/       # 聚合 Worker
│
├── internal/                     # 私有应用代码
│   ├── config/                   # 配置管理
│   ├── database/                 # 数据库连接管理
│   │   ├── mysql.go              # MySQL 连接初始化
│   │   └── redis.go              # Redis 连接初始化
│   ├── controller/               # HTTP 处理器
│   │   ├── response.go           # 统一响应结构
│   │   └── code.go               # 响应状态码定义
│   ├── service/                  # 业务逻辑层
│   ├── repository/               # 数据访问层
│   │   ├── mysql/                # MySQL CRUD 操作
│   │   └── redis/                # Redis 缓存操作
│   ├── model/                    # 数据模型
│   │   ├── entity/               # 数据库实体（按业务领域分文件）
│   │   ├── request/              # API 请求参数
│   │   ├── response/             # API 响应结构
│   │   ├── dto/                  # 数据传输对象
│   │   └── enum/                 # 枚举类型定义
│   ├── middleware/               # HTTP 中间件
│   ├── router/                   # 路由注册
│   ├── worker/                   # Worker 框架
│   │   ├── asr/                  # ASR 处理逻辑
│   │   ├── nlp/                  # NLP 处理逻辑
│   │   └── aggregation/          # Aggregation 处理逻辑
│   └── logger/                   # 日志工具
│
├── pkg/                          # 公共库（可被外部项目导入）
│   ├── jwt/                      # JWT 工具
│   ├── kafka/                    # Kafka 封装
│   └── circuitbreaker/           # 熔断器
│
├── configs/                      # 配置文件
│   ├── config.yaml               # 主配置文件
│   ├── config.example.yaml       # 配置模板
│   └── schema.sql                # 数据库表结构
│
├── go.mod                        # Go 模块定义
├── go.sum                        # 依赖版本锁定
├── Dockerfile                    # Docker 镜像构建
└── README.md                     # 项目说明
```

### 目录说明

- **cmd/**：应用程序入口，每个子目录对应一个可执行程序
- **internal/**：私有代码，遵循 Go 的 internal 包约定，不能被外部项目导入
- **pkg/**：公共库，可以被其他项目导入复用
- **configs/**：配置文件和数据库脚本

## 开发

### API 接口

项目提供 RESTful API 接口，主要端点包括：

> TODO

## 数据库

系统使用 MySQL 作为主数据库，包含 11 张核心表：

- **customer** - 客户信息
- **scene** - 销售场景
- **scoring_dimension** - 评分维度
- **sop_template** - SOP 模板
- **call_record** - 通话记录
- **asr_result** - ASR 转写结果
- **nlp_result** - NLP 分析结果
- **task** - 通话分析任务
- **aggregation_result** - 聚合分析结果
- **system_config** - 系统配置
- **call_score** - 通话评分