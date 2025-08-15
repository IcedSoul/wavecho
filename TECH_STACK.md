# WaveEcho 技术架构说明

## 技术栈概览

### 后端技术栈 (Go + Fiber)

#### 核心框架
- **Go 1.22+**: 主要编程语言，支持泛型和性能优化
- **Fiber**: 现代化 Web 框架，基于 Express.js 风格，性能优异
- **GORM v2**: 最新版本 ORM 框架，支持泛型和更好的性能

#### 数据库
- **MySQL 8.0+**: 主数据库，支持 JSON、全文搜索、地理信息等高级特性
- **Redis 7+**: 缓存和会话存储，支持 Streams 和模块化架构

#### 认证与安全
- **JWT**: 无状态身份验证
- **Argon2id**: 现代密码哈希算法，替代 bcrypt
- **CORS**: 跨域资源共享
- **Rate Limiting**: API 限流保护
- **Helmet**: 安全头设置

#### 配置与日志
- **Viper**: 配置管理，支持环境变量和配置文件
- **Zap**: 高性能结构化日志，替代 Logrus
- **Validator**: 数据验证
- **Air**: 热重载开发工具

#### API 文档
- **Swagger/OpenAPI 3.0**: 最新版本 API 文档
- **fiber-swagger**: Fiber 集成

#### 测试
- **Testify**: 测试框架和断言库
- **GoMock**: Mock 生成工具
- **Testcontainers**: 集成测试容器

### 前端技术栈 (Next.js 15 + TypeScript)

#### 核心框架
- **Next.js 15**: 全栈 React 框架，支持 App Router
- **React 19**: 最新版本用户界面库
- **TypeScript 5.3+**: 类型安全的 JavaScript
- **Turbopack**: 下一代打包工具，替代 Webpack

#### UI 组件
- **Tailwind CSS 3.4+**: 原子化 CSS 框架
- **shadcn/ui**: 现代化组件库，基于 Radix UI
- **Lucide React**: 图标库
- **Framer Motion**: 动画库
- **React Hook Form**: 表单处理库

#### 状态管理
- **Zustand**: 轻量级状态管理
- **TanStack Query (React Query)**: 服务端状态管理
- **Jotai**: 原子化状态管理

#### 路由与导航
- **Next.js App Router**: 文件系统路由
- **Next.js Middleware**: 中间件支持

#### HTTP 客户端
- **TanStack Query**: 数据获取和缓存
- **Axios**: HTTP 请求库

#### 包管理
- **pnpm**: 快速包管理工具，替代 npm/yarn
- **Turborepo**: 单体仓库管理

#### 开发工具
- **ESLint**: 代码质量检查
- **Prettier**: 代码格式化
- **Husky**: Git hooks
- **lint-staged**: 暂存文件检查

## 项目结构

### 后端结构 (server/)
```
server/
├── cmd/
│   ├── main.go                 # 应用入口
│   └── migrate.go              # 数据库迁移
├── internal/
│   ├── handlers/               # HTTP 处理器
│   │   ├── auth.go
│   │   ├── user.go
│   │   ├── health.go
│   │   └── middleware.go
│   ├── models/                 # 数据模型
│   │   ├── user.go
│   │   ├── base.go
│   │   └── migrations/
│   ├── services/               # 业务逻辑
│   │   ├── auth.go
│   │   ├── user.go
│   │   └── cache.go
│   ├── middleware/             # 中间件
│   │   ├── auth.go
│   │   ├── cors.go
│   │   ├── logger.go
│   │   ├── rate_limit.go
│   │   └── recovery.go
│   ├── database/               # 数据库配置
│   │   ├── connection.go
│   │   └── migrations.go
│   ├── config/                 # 配置管理
│   │   └── config.go
│   └── utils/                  # 工具函数
│       ├── jwt.go
│       ├── password.go
│       └── response.go
├── pkg/                        # 公共包
│   ├── logger/
│   ├── validator/
│   └── constants/
├── configs/                    # 配置文件
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
├── docs/                       # API 文档
├── scripts/                    # 脚本文件
│   ├── build.sh
│   └── deploy.sh
├── tests/                      # 测试文件
│   ├── integration/
│   └── unit/
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

### 前端结构 (client/)
```
client/
├── src/
│   ├── app/                    # Next.js App Router
│   │   ├── (auth)/            # 路由组
│   │   │   ├── login/
│   │   │   └── register/
│   │   ├── (dashboard)/       # 仪表板路由组
│   │   │   ├── profile/
│   │   │   └── settings/
│   │   ├── api/               # API 路由
│   │   ├── globals.css
│   │   ├── layout.tsx
│   │   └── page.tsx
│   ├── components/             # 可复用组件
│   │   ├── ui/                 # 基础 UI 组件
│   │   │   ├── button.tsx
│   │   │   ├── input.tsx
│   │   │   └── card.tsx
│   │   ├── layout/             # 布局组件
│   │   │   ├── header.tsx
│   │   │   ├── sidebar.tsx
│   │   │   └── footer.tsx
│   │   └── common/             # 通用组件
│   │       ├── loading.tsx
│   │       └── error.tsx
│   ├── hooks/                  # 自定义 Hooks
│   │   ├── useAuth.ts
│   │   ├── useApi.ts
│   │   └── useLocalStorage.ts
│   ├── services/               # API 服务
│   │   ├── api.ts
│   │   ├── auth.ts
│   │   └── user.ts
│   ├── stores/                 # 状态管理
│   │   ├── authStore.ts
│   │   └── userStore.ts
│   ├── utils/                  # 工具函数
│   │   ├── helpers.ts
│   │   ├── constants.ts
│   │   └── validation.ts
│   ├── types/                  # TypeScript 类型定义
│   │   ├── api.ts
│   │   ├── user.ts
│   │   └── common.ts
│   ├── styles/                 # 样式文件
│   │   ├── globals.css
│   │   └── components.css
│   └── lib/                    # 库文件
│       ├── utils.ts
│       └── constants.ts
├── public/                     # 静态资源
├── .env.local                  # 环境变量
├── .env.example
├── package.json
├── next.config.js
├── tailwind.config.js
├── tsconfig.json
├── Dockerfile
└── docker-compose.yml
```

## 开发流程

### 1. 环境准备
- Go 1.22+ 安装
- Node.js 20+ 安装
- MySQL 8.0+ 安装
- Redis 7+ 安装
- Docker & Docker Compose 安装

### 2. 开发模式
- 后端：`air` (热重载) 或 `go run cmd/main.go`
- 前端：`pnpm dev` (Next.js 开发服务器)
- 数据库迁移：`go run cmd/migrate.go`

### 3. 构建部署
- 后端：`go build -o app cmd/main.go`
- 前端：`pnpm build`
- Docker 构建：`docker-compose build`

### 4. 部署
- 使用 Docker Compose 部署完整环境
- 支持 Kubernetes 部署
- CI/CD 流水线集成

## API 设计规范

### RESTful API 结构
```
GET    /api/v1/health           # 健康检查
POST   /api/v1/auth/login       # 用户登录
POST   /api/v1/auth/register    # 用户注册
POST   /api/v1/auth/refresh     # 刷新令牌
POST   /api/v1/auth/logout      # 用户登出
GET    /api/v1/users/profile    # 获取用户信息
PUT    /api/v1/users/profile    # 更新用户信息
DELETE /api/v1/users/profile    # 删除用户账户
```

### 响应格式
```json
{
  "success": true,
  "code": 200,
  "message": "操作成功",
  "data": {},
  "timestamp": "2024-01-01T00:00:00Z",
  "requestId": "uuid-v4"
}
```

### 错误响应格式
```json
{
  "success": false,
  "code": 400,
  "message": "请求参数错误",
  "errors": [
    {
      "field": "email",
      "message": "邮箱格式不正确"
    }
  ],
  "timestamp": "2024-01-01T00:00:00Z",
  "requestId": "uuid-v4"
}
```

## 数据库设计

### 用户表 (users)
```sql
CREATE TABLE users (
    id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(50),
    last_name VARCHAR(50),
    avatar_url TEXT,
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false,
    last_login_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 索引
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_created_at ON users(created_at);
```

### 会话表 (sessions)
```sql
CREATE TABLE sessions (
    id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
    user_id CHAR(36) NOT NULL,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
```

## 安全考虑

1. **身份验证**: JWT + Refresh Token 机制
2. **密码安全**: Argon2id 加密存储
3. **CORS 配置**: 严格限制跨域访问
4. **输入验证**: 服务端数据验证 + 类型安全
5. **SQL 注入防护**: GORM 参数化查询
6. **XSS 防护**: 内容安全策略 (CSP)
7. **CSRF 防护**: 令牌验证
8. **API 限流**: 基于 IP 和用户的限流
9. **安全头**: Helmet 中间件
10. **日志审计**: 安全事件记录

## 性能优化

1. **数据库优化**:
   - 连接池配置
   - 查询优化和索引
   - 读写分离
   - 分页查询

2. **缓存策略**:
   - Redis 多层缓存
   - 内存缓存
   - CDN 静态资源

3. **前端优化**:
   - Next.js 自动代码分割
   - 图片优化
   - 预加载和预取
   - 服务端渲染 (SSR)

4. **API 优化**:
   - 响应压缩
   - 请求去重
   - 批量操作
   - 异步处理

## 监控与日志

1. **结构化日志**: Zap 高性能日志
2. **错误追踪**: Sentry 集成
3. **性能监控**: Prometheus + Grafana
4. **健康检查**: 多层级健康检查
5. **链路追踪**: OpenTelemetry
6. **告警系统**: 自动告警通知

## 开发工具

1. **代码质量**:
   - Go: golangci-lint, gofmt
   - TypeScript: ESLint, Prettier
   - Git hooks: Husky, lint-staged

2. **测试工具**:
   - 单元测试: Go testing, Jest
   - 集成测试: Testcontainers
   - E2E 测试: Playwright

3. **文档工具**:
   - API 文档: Swagger UI
   - 代码文档: GoDoc, TypeDoc
   - 架构图: Mermaid, PlantUML

## 部署架构

### 开发环境
```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Frontend  │    │   Backend   │    │  Database   │
│  (Next.js)  │◄──►│   (Fiber)   │◄──►│   (MySQL)   │
│   :3000     │    │   :8080     │    │   :3306     │
└─────────────┘    └─────────────┘    └─────────────┘
```

### 生产环境
```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   CDN       │    │   Load      │    │  Database   │
│  (Static)   │◄──►│  Balancer   │◄──►│   (MySQL)   │
└─────────────┘    └─────────────┘    └─────────────┘
                          │
                   ┌──────┴──────┐
                   │   Backend   │
                   │  (Fiber)    │
                   │   :8080     │
                   └─────────────┘
                          │
                   ┌──────┴──────┐
                   │    Redis    │
                   │   (Cache)   │
                   │    :6379    │
                   └─────────────┘
```

这个优化后的技术架构使用了更加现代化和成熟的框架组件，提供了更好的性能、安全性和开发体验。
