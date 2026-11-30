# EMMS — E-commerce Mall Management System

EMMS 是一套面向中大型电商场景的商城管理系统，涵盖 C 端商城、B 端管理后台和平台运营端。Phase 1 MVP 阶段实现了用户、商品、订单三大核心服务，采用 Go 语言 + Gin 框架构建。

---

## 项目背景

支撑日均 PV 100 万+、日均订单 5 万+的电商运营场景。系统目标：

| 维度 | 目标 |
|------|------|
| 业务 | 用户注册登录、商品浏览搜索、购物车、下单支付 |
| 技术 | 微服务架构、可独立部署、弹性扩缩容 |
| 体验 | 核心 API 响应 < 200ms |
| 安全 | JWT 认证 + RBAC 权限控制 |

完整架构文档见 [docs/architecture-and-tech-selection.md](docs/architecture-and-tech-selection.md)。

---

## 技术栈与依赖

| 类别 | 组件 | 用途 |
|------|------|------|
| **语言** | Go 1.26+ | — |
| **Web 框架** | Gin v1.12 | HTTP 路由、中间件、JSON 绑定 |
| **ORM** | GORM v1.31 | 数据库访问、自动迁移 |
| **数据库** | MySQL 8.0（生产） / SQLite（本地） | 数据持久化 |
| **缓存** | Redis 7.x（可选） | 会话缓存、热数据 |
| **认证** | golang-jwt v5 | JWT Token 签发与验证 |
| **密码** | golang.org/x/crypto | bcrypt 加密 |
| **配置** | Viper v1.21 | YAML 配置管理 |

**核心直接依赖**：`gin` / `gorm` / `golang-jwt` / `viper` / `bcrypt`

---

## 快速开始

### 方式一：零依赖本地运行（推荐）

无需安装 MySQL 和 Redis，纯 SQLite 数据库，一条命令启动：

```bash
# 1. 克隆仓库
git clone https://github.com/carlljiang/emms-server.git
cd emms-server

# 2. 编译
go build -o bin/emms-server ./cmd/server

# 3. 启动（自动使用 SQLite，数据库文件 data/emms.db）
./bin/emms-server
```

服务启动后输出：

```
[DB] SQLite connected successfully (driver: sqlite)
[DB] Auto migration completed
[Server] Starting EMMS server on port 8080 (mode: debug)
```

### 方式二：Docker Compose 完整环境

```bash
# 启动 MySQL + Redis + 应用
docker compose up -d

# 查看日志
docker compose logs -f app
```

### 方式三：本地开发（手动启动依赖）

```bash
# 1. 启动 MySQL 和 Redis（用 Docker）
make dev

# 2. 或者手动启动：
make run
```

---

## 访问测试

### 健康检查

```bash
curl http://localhost:8080/health
# {"status":"ok","service":"emms-server"}
```

### 完整业务流程测试

```bash
# === 1. 注册用户 ===
curl -X POST http://localhost:8080/api/v1/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456","nickname":"测试用户"}'

# === 2. 登录 ===
curl -X POST http://localhost:8080/api/v1/user/login \
  -H "Content-Type: application/json" \
  -d '{"username":"test","password":"123456"}'
# 返回 {"code":0,"data":{"token":"eyJ..."},"message":"success"}
# 将返回的 token 保存为 $TOKEN

# === 3. 查询商品列表（公开接口） ===
curl http://localhost:8080/api/v1/product/spu?page=1&page_size=10

# === 4. 加入购物车（需认证） ===
curl -X POST http://localhost:8080/api/v1/cart \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"sku_id":1,"quantity":2}'

# === 5. 查看购物车 ===
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/cart

# === 6. 下单 ===
curl -X POST http://localhost:8080/api/v1/order \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"items":[{"sku_id":1,"quantity":1}],"address_id":1,"remark":"请尽快发货"}'

# === 7. 查询订单 ===
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/order
```

---

## API 总览

### 公开接口（无需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/health` | 健康检查 |
| `POST` | `/api/v1/user/register` | 用户注册 |
| `POST` | `/api/v1/user/login` | 用户登录 |
| `GET` | `/api/v1/product/categories` | 类目列表 |
| `GET` | `/api/v1/product/brands` | 品牌列表 |
| `GET` | `/api/v1/product/spu` | 商品分页列表 |
| `GET` | `/api/v1/product/spu/:id` | 商品详情 |

### 需认证（Bearer Token）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/user/profile` | 个人资料 |
| `PUT` | `/api/v1/user/profile` | 更新资料 |
| `POST` | `/api/v1/cart` | 加入购物车 |
| `GET` | `/api/v1/cart` | 查看购物车 |
| `PUT` | `/api/v1/cart/:id` | 修改购物车项 |
| `DELETE` | `/api/v1/cart/:id` | 删除购物车项 |
| `POST` | `/api/v1/order` | 创建订单 |
| `GET` | `/api/v1/order` | 订单列表 |
| `GET` | `/api/v1/order/:id` | 订单详情 |
| `PUT` | `/api/v1/order/:id/cancel` | 取消订单 |

### 管理员接口（需 admin 角色）

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/v1/product/category` | 创建类目 |
| `PUT` | `/api/v1/product/category/:id` | 更新类目 |
| `DELETE` | `/api/v1/product/category/:id` | 删除类目 |
| `POST` | `/api/v1/product/brand` | 创建品牌 |
| `POST` | `/api/v1/product/spu` | 创建 SPU |
| `PUT` | `/api/v1/product/spu/:id` | 更新 SPU |
| `DELETE` | `/api/v1/product/spu/:id` | 删除 SPU |
| `PUT` | `/api/v1/product/spu/:id/status` | 上/下架 |
| `POST` | `/api/v1/product/sku` | 创建 SKU |
| `PUT` | `/api/v1/product/sku/:id` | 更新 SKU |
| `DELETE` | `/api/v1/product/sku/:id` | 删除 SKU |

---

## 项目结构

```
emms-server/
├── cmd/server/main.go          # 应用入口
├── internal/
│   ├── config/config.go        # 配置加载（Viper）
│   ├── database/
│   │   ├── mysql.go            # 数据库连接（MySQL/SQLite 自适应）
│   │   └── redis.go            # Redis 连接（可选）
│   ├── middleware/
│   │   ├── auth.go             # JWT 认证 + RBAC
│   │   └── cors.go             # 跨域 + 日志
│   ├── model/                  # 数据模型（User/Product/Order）
│   ├── handler/                # HTTP 处理器（Controller 层）
│   ├── service/                # 业务逻辑层
│   ├── repository/             # 数据访问层（Repository 模式）
│   └── router/router.go        # 路由注册
├── pkg/
│   ├── response/response.go    # 统一响应格式
│   └── jwt/jwt.go              # JWT 工具
├── configs/
│   ├── config.yaml             # 默认配置（MySQL + Redis）
│   └── config.local.yaml       # 本地开发配置（SQLite）
├── migrations/                 # SQL 迁移脚本
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── go.mod / go.sum
```

## 配置说明

应用启动时自动检测 `configs/config.local.yaml`，存在则优先加载（适合本地开发），否则使用 `configs/config.yaml`。

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `server.port` | 8080 | 服务端口 |
| `server.mode` | debug | Gin 运行模式 |
| `database.driver` | mysql | 数据库驱动（mysql / sqlite） |
| `database.dbfile` | data/emms.db | SQLite 数据库文件路径 |
| `redis.host` | 127.0.0.1 | Redis 地址（不可用时自动跳过） |
| `jwt.secret` | — | JWT 签名密钥（生产环境务必修改） |
| `jwt.expire_time` | 24h | Token 过期时间 |

---

## Makefile 常用命令

```bash
make build        # 编译
make run          # 直接运行（无需编译）
make dev          # 启动 Docker 依赖后运行
make test         # 运行测试
make docker-up    # 完整 Docker 环境启动
make docker-down  # 停止 Docker 环境
make clean        # 清理编译产物
```

## License

MIT
