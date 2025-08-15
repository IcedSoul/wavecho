#!/bin/bash

echo "🚀 WaveEcho 项目启动脚本"
echo "================================"

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装，请先安装 Docker"
    exit 1
fi

# 检查 Docker Compose 是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose 未安装，请先安装 Docker Compose"
    exit 1
fi

echo "✅ Docker 环境检查通过"

# 创建必要的目录
echo "📁 创建项目目录..."
mkdir -p docker/mysql/init
mkdir -p docker/nginx/conf.d

# 检查配置文件是否存在
if [ ! -f "server/configs/config.yaml" ]; then
    echo "❌ 后端配置文件不存在"
    exit 1
fi

if [ ! -f "client/package.json" ]; then
    echo "❌ 前端配置文件不存在"
    exit 1
fi

echo "✅ 配置文件检查通过"

# 启动服务
echo "🐳 启动 Docker 服务..."
docker-compose up -d

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 10

# 检查服务状态
echo "🔍 检查服务状态..."
docker-compose ps

echo ""
echo "🎉 服务启动完成！"
echo ""
echo "📱 前端访问地址: http://localhost:3000"
echo "🔧 后端访问地址: http://localhost:8080"
echo "📚 API 文档地址: http://localhost:8080/swagger/"
echo "🗄️  MySQL 地址: localhost:3306"
echo "🔴  Redis 地址: localhost:6379"
echo ""
echo "📋 常用命令:"
echo "  查看日志: docker-compose logs -f"
echo "  停止服务: docker-compose down"
echo "  重启服务: docker-compose restart"
echo "  查看状态: docker-compose ps"
echo ""
echo "💡 提示: 首次启动可能需要几分钟时间来下载镜像和构建应用"
