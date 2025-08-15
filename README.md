# WaveEcho

一个现代化的全栈 Web 应用，使用 Go + Fiber 后端和 Next.js 前端。

## 🚀 技术栈

### 后端
- **Go 1.22+** + **Fiber** - 高性能 Web 框架
- **GORM v2** - ORM 框架
- **MySQL 8.0+** - 主数据库
- **Redis 7+** - 缓存和会话存储
- **JWT** - 身份验证
- **Argon2id** - 密码加密

### 前端
- **Next.js 15** - React 全栈框架
- **TypeScript 5.3+** - 类型安全
- **Tailwind CSS** - 原子化 CSS
- **shadcn/ui** - 现代化组件库
- **Zustand** - 状态管理

## 📁 项目结构

```
wavecho/
├── server/          # Go 后端
├── client/          # Next.js 前端
├── docs/            # 项目文档
├── docker/          # Docker 配置
└── scripts/         # 部署脚本
```

## 🚀 快速开始

### 环境要求

- Go 1.22+
- Node.js 20+
- MySQL 8.0+
- Redis 7+
- Docker & Docker Compose

### 使用 Docker Compose 启动

```bash
# 克隆项目
git clone <repository-url>
cd wavecho

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps
```

### 手动启动

#### 1. 启动数据库
```bash
# MySQL
docker run -d --name mysql \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=wavecho \
  -p 3306:3306 \
  mysql:8.0

# Redis
docker run -d --name redis \
  -p 6379:6379 \
  redis:7-alpine
```

#### 2. 启动后端
```bash
cd server
go mod download
go run cmd/main.go
```

#### 3. 启动前端
```bash
cd client
pnpm install
pnpm dev
```

## 🔧 开发指南

### 后端开发

```bash
cd server

# 安装依赖
go mod download

# 运行测试
go test ./...

# 热重载开发
air

# 构建
go build -o app cmd/main.go
```

### 前端开发

```bash
cd client

# 安装依赖
pnpm install

# 开发模式
pnpm dev

# 构建
pnpm build

# 代码检查
pnpm lint
```

## 📚 API 文档

启动后端服务后，访问 [http://localhost:8080/swagger/](http://localhost:8080/swagger/) 查看 API 文档。

## 🐳 Docker 部署

```bash
# 构建镜像
docker-compose build

# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 📝 环境变量

### 后端 (.env)
```env
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=root
DB_NAME=wavecho

# Redis 配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# JWT 配置
JWT_SECRET=your-secret-key
JWT_EXPIRE_HOURS=24

# 服务器配置
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
```

### 前端 (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_APP_NAME=WaveEcho
```

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 联系方式

- 项目主页: [GitHub Repository](https://github.com/yourusername/wavecho)
- 问题反馈: [Issues](https://github.com/yourusername/wavecho/issues)
- 讨论区: [Discussions](https://github.com/yourusername/wavecho/discussions)
