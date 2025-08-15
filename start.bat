@echo off
chcp 65001 >nul
echo 🚀 WaveEcho 项目启动脚本
echo ================================

REM 检查 Docker 是否安装
docker --version >nul 2>&1
if errorlevel 1 (
    echo ❌ Docker 未安装，请先安装 Docker
    pause
    exit /b 1
)

REM 检查 Docker Compose 是否安装
docker-compose --version >nul 2>&1
if errorlevel 1 (
    echo ❌ Docker Compose 未安装，请先安装 Docker Compose
    pause
    exit /b 1
)

echo ✅ Docker 环境检查通过

REM 创建必要的目录
echo 📁 创建项目目录...
if not exist "docker\mysql\init" mkdir "docker\mysql\init"
if not exist "docker\nginx\conf.d" mkdir "docker\nginx\conf.d"

REM 检查配置文件是否存在
if not exist "server\configs\config.yaml" (
    echo ❌ 后端配置文件不存在
    pause
    exit /b 1
)

if not exist "client\package.json" (
    echo ❌ 前端配置文件不存在
    pause
    exit /b 1
)

echo ✅ 配置文件检查通过

REM 启动服务
echo 🐳 启动 Docker 服务...
docker-compose up -d

REM 等待服务启动
echo ⏳ 等待服务启动...
timeout /t 10 /nobreak >nul

REM 检查服务状态
echo 🔍 检查服务状态...
docker-compose ps

echo.
echo 🎉 服务启动完成！
echo.
echo 📱 前端访问地址: http://localhost:3000
echo 🔧 后端访问地址: http://localhost:8080
echo 📚 API 文档地址: http://localhost:8080/swagger/
echo 🗄️  MySQL 地址: localhost:3306
echo 🔴  Redis 地址: localhost:6379
echo.
echo 📋 常用命令:
echo   查看日志: docker-compose logs -f
echo   停止服务: docker-compose down
echo   重启服务: docker-compose restart
echo   查看状态: docker-compose ps
echo.
echo 💡 提示: 首次启动可能需要几分钟时间来下载镜像和构建应用
echo.
pause
