#!/bin/bash

echo "🔧 WaveEcho 开发环境启动脚本"
echo "================================"

# 检查必要的工具是否安装
check_command() {
    if ! command -v $1 &> /dev/null; then
        echo "❌ $1 未安装，请先安装 $1"
        exit 1
    fi
}

echo "🔍 检查开发环境..."
check_command "go"
check_command "node"
check_command "pnpm"
check_command "docker"

echo "✅ 开发环境检查通过"

# 启动数据库服务
echo "🗄️  启动数据库服务..."
docker-compose up -d mysql redis

# 等待数据库启动
echo "⏳ 等待数据库启动..."
sleep 15

# 检查数据库连接
echo "🔍 检查数据库连接..."
if ! docker-compose exec mysql mysqladmin ping -h localhost -u root -proot --silent; then
    echo "❌ MySQL 连接失败，请检查配置"
    exit 1
fi

echo "✅ 数据库连接成功"

# 启动后端服务
echo "🔧 启动后端服务..."
cd server

# 安装依赖
echo "📦 安装 Go 依赖..."
go mod download

# 启动后端（后台运行）
echo "🚀 启动后端服务..."
go run cmd/main.go &
BACKEND_PID=$!

cd ..

# 启动前端服务
echo "🎨 启动前端服务..."
cd client

# 安装依赖
echo "📦 安装前端依赖..."
pnpm install

# 启动前端（后台运行）
echo "🚀 启动前端服务..."
pnpm dev &
FRONTEND_PID=$!

cd ..

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 10

echo ""
echo "🎉 开发环境启动完成！"
echo ""
echo "📱 前端访问地址: http://localhost:3000"
echo "🔧 后端访问地址: http://localhost:8080"
echo "📚 API 文档地址: http://localhost:8080/swagger/"
echo "🗄️  MySQL 地址: localhost:3306"
echo "🔴  Redis 地址: localhost:6379"
echo ""
echo "📋 进程信息:"
echo "  后端进程 ID: $BACKEND_PID"
echo "  前端进程 ID: $FRONTEND_PID"
echo ""
echo "💡 提示:"
echo "  - 按 Ctrl+C 停止所有服务"
echo "  - 后端日志会显示在终端中"
echo "  - 前端支持热重载，修改代码会自动刷新"
echo "  - 数据库数据会持久化保存"
echo ""

# 等待用户中断
trap 'echo ""; echo "🛑 正在停止服务..."; kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; docker-compose down; echo "✅ 服务已停止"; exit 0' INT

# 保持脚本运行
wait
