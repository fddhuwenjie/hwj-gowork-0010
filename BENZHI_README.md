# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0010`
- 项目名称：微缩胶片复制申请服务
- 项目说明：微缩胶片复制申请服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0010:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0010:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0010:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 微缩胶片复制申请服务

这是一个使用 Go 标准库实现的微缩胶片复制申请服务，提供胶片卷登记、页段管理、复制申请、审核、制作完成和领取记录等功能。

## 功能特性

- 胶片卷登记，支持受限标记和页段定义
- 复制申请创建，校验页段范围在胶片卷已有范围内
- 申请审核：批准或驳回，只有待审核状态可操作
- 受限胶片卷必须填写审核备注后才能批准
- 分批制作，累计制作数量不能超过批准数量
- 制作完成后可领取，且不能重复领取
- 按申请人查询未领取复制件
- 标准库 HTTP JSON API，内存存储，无外部依赖

## 项目结构

```
.
├── cmd/
│   └── microfilm-service/
│       └── main.go          # 服务入口
├── internal/
│   ├── domain/              # 领域模型
│   ├── store/               # 内存存储
│   ├── service/             # 业务逻辑
│   └── httpapi/             # HTTP 接口层
├── docs/                    # 中文文档
├── go.mod
└── README.md
```

## 快速开始

### 运行服务

```bash
go run ./cmd/microfilm-service
```

服务默认监听 `:8080`。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/film-rolls` | 登记胶片卷 |
| GET | `/api/v1/film-rolls/{id}` | 获取胶片卷 |
| POST | `/api/v1/copy-requests` | 创建复制申请 |
| GET | `/api/v1/copy-requests?applicant={name}&unpicked=true` | 查询申请 |
| POST | `/api/v1/copy-requests/{id}/approve` | 批准申请 |
| POST | `/api/v1/copy-requests/{id}/reject` | 驳回申请 |
| POST | `/api/v1/copy-requests/{id}/production` | 制作完成（可分批） |
| POST | `/api/v1/copy-requests/{id}/pickup` | 领取复制件 |

详细接口说明见 [docs/接口说明.md](docs/接口说明.md)。

## 调用示例

见 [docs/调用示例.md](docs/调用示例.md)。

## 容器部署

见 [docs/容器部署.md](docs/容器部署.md)。
