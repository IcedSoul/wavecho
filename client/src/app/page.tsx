import Link from 'next/link'
import { ArrowRight, Sparkles, Shield, Zap, Users } from 'lucide-react'

export default function HomePage() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-blue-50">
      {/* Header */}
      <header className="relative z-10 border-b border-slate-200 bg-white/80 backdrop-blur-sm">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="flex h-16 items-center justify-between">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <h1 className="text-2xl font-bold text-primary-600">WaveEcho</h1>
              </div>
            </div>
            <nav className="hidden md:block">
              <div className="ml-10 flex items-baseline space-x-4">
                <Link href="/features" className="text-slate-600 hover:text-primary-600 px-3 py-2 text-sm font-medium transition-colors">
                  功能特性
                </Link>
                <Link href="/docs" className="text-slate-600 hover:text-primary-600 px-3 py-2 text-sm font-medium transition-colors">
                  文档
                </Link>
                <Link href="/about" className="text-slate-600 hover:text-primary-600 px-3 py-2 text-sm font-medium transition-colors">
                  关于我们
                </Link>
              </div>
            </nav>
            <div className="flex items-center space-x-4">
              <Link href="/login" className="text-slate-600 hover:text-primary-600 px-3 py-2 text-sm font-medium transition-colors">
                登录
              </Link>
              <Link href="/register" className="bg-primary-600 hover:bg-primary-700 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors">
                开始使用
              </Link>
            </div>
          </div>
        </div>
      </header>

      {/* Hero Section */}
      <section className="relative overflow-hidden py-20 sm:py-32">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <div className="inline-flex items-center rounded-full bg-primary-50 px-4 py-2 text-sm font-medium text-primary-700 mb-8">
              <Sparkles className="mr-2 h-4 w-4" />
              全新发布
            </div>
            <h1 className="text-4xl font-bold tracking-tight text-slate-900 sm:text-6xl lg:text-7xl">
              构建现代化的
              <span className="block text-primary-600">全栈应用</span>
            </h1>
            <p className="mx-auto mt-6 max-w-2xl text-lg text-slate-600 sm:text-xl">
              WaveEcho 是一个基于 Go + Fiber 后端和 Next.js 前端的全栈框架，
              提供高性能、可扩展的解决方案，让开发变得简单高效。
            </p>
            <div className="mt-10 flex items-center justify-center gap-x-6">
              <Link href="/register" className="group relative rounded-lg bg-primary-600 px-8 py-4 text-lg font-semibold text-white shadow-lg hover:bg-primary-700 transition-all duration-200 hover:shadow-xl">
                立即开始
                <ArrowRight className="ml-2 inline-block h-5 w-5 transition-transform group-hover:translate-x-1" />
              </Link>
              <Link href="/docs" className="text-lg font-semibold text-slate-900 hover:text-primary-600 transition-colors">
                查看文档 <span aria-hidden="true">→</span>
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section className="py-20 sm:py-32">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <h2 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
              为什么选择 WaveEcho？
            </h2>
            <p className="mt-4 text-lg text-slate-600">
              我们提供了一套完整的解决方案，让您专注于业务逻辑而不是基础设施
            </p>
          </div>
          <div className="mt-20 grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-3">
            <div className="group relative rounded-2xl bg-white p-8 shadow-soft hover:shadow-medium transition-all duration-300">
              <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-primary-100 text-primary-600 group-hover:bg-primary-200 transition-colors">
                <Zap className="h-6 w-6" />
              </div>
              <h3 className="mt-6 text-lg font-semibold text-slate-900">高性能</h3>
              <p className="mt-2 text-slate-600">
                基于 Go 和 Fiber 框架，提供卓越的性能表现，支持高并发场景。
              </p>
            </div>

            <div className="group relative rounded-2xl bg-white p-8 shadow-soft hover:shadow-medium transition-all duration-300">
              <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-success-100 text-success-600 group-hover:bg-success-200 transition-colors">
                <Shield className="h-6 w-6" />
              </div>
              <h3 className="mt-6 text-lg font-semibold text-slate-900">安全可靠</h3>
              <p className="mt-2 text-slate-600">
                内置 JWT 认证、密码加密、CORS 保护等安全特性，确保应用安全。
              </p>
            </div>

            <div className="group relative rounded-2xl bg-white p-8 shadow-soft hover:shadow-medium transition-all duration-300">
              <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-warning-100 text-warning-600 group-hover:bg-warning-200 transition-colors">
                <Users className="h-6 w-6" />
              </div>
              <h3 className="mt-6 text-lg font-semibold text-slate-900">易于使用</h3>
              <p className="mt-2 text-slate-600">
                清晰的架构设计，丰富的文档和示例，让开发变得简单高效。
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Tech Stack Section */}
      <section className="py-20 sm:py-32 bg-white">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <h2 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl">
              技术栈
            </h2>
            <p className="mt-4 text-lg text-slate-600">
              使用最新的技术和最佳实践
            </p>
          </div>
          <div className="mt-16 grid grid-cols-1 gap-8 md:grid-cols-2">
            <div className="rounded-2xl bg-slate-50 p-8">
              <h3 className="text-xl font-semibold text-slate-900 mb-4">后端技术</h3>
              <ul className="space-y-3 text-slate-600">
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  Go 1.22+ - 高性能编程语言
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  Fiber - 现代化 Web 框架
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  GORM v2 - 数据库 ORM
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  MySQL 8.0+ - 主数据库
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  Redis 7+ - 缓存和会话
                </li>
              </ul>
            </div>
            <div className="rounded-2xl bg-slate-50 p-8">
              <h3 className="text-xl font-semibold text-slate-900 mb-4">前端技术</h3>
              <ul className="space-y-3 text-slate-600">
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  Next.js 15 - React 全栈框架
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  TypeScript 5.3+ - 类型安全
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  Tailwind CSS - 原子化 CSS
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  shadcn/ui - 现代化组件库
                </li>
                <li className="flex items-center">
                  <div className="h-2 w-2 rounded-full bg-primary-500 mr-3"></div>
                  Zustand - 状态管理
                </li>
              </ul>
            </div>
          </div>
        </div>
      </section>

      {/* CTA Section */}
      <section className="py-20 sm:py-32">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="rounded-3xl bg-gradient-to-r from-primary-600 to-primary-700 px-8 py-16 text-center">
            <h2 className="text-3xl font-bold tracking-tight text-white sm:text-4xl">
              准备开始构建您的应用？
            </h2>
            <p className="mt-4 text-lg text-primary-100">
              加入我们，体验现代化的开发体验
            </p>
            <div className="mt-8 flex items-center justify-center gap-x-6">
              <Link href="/register" className="rounded-lg bg-white px-8 py-4 text-lg font-semibold text-primary-600 shadow-lg hover:bg-slate-50 transition-colors">
                免费开始
              </Link>
              <Link href="/docs" className="text-lg font-semibold text-white hover:text-primary-100 transition-colors">
                查看文档
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-slate-200 bg-white">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-12">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
            <div>
              <h3 className="text-lg font-semibold text-slate-900 mb-4">WaveEcho</h3>
              <p className="text-slate-600 text-sm">
                现代化的全栈应用开发框架，让开发变得简单高效。
              </p>
            </div>
            <div>
              <h4 className="text-sm font-semibold text-slate-900 mb-4">产品</h4>
              <ul className="space-y-2 text-sm text-slate-600">
                <li><Link href="/features" className="hover:text-primary-600 transition-colors">功能特性</Link></li>
                <li><Link href="/pricing" className="hover:text-primary-600 transition-colors">价格</Link></li>
                <li><Link href="/docs" className="hover:text-primary-600 transition-colors">文档</Link></li>
              </ul>
            </div>
            <div>
              <h4 className="text-sm font-semibold text-slate-900 mb-4">支持</h4>
              <ul className="space-y-2 text-sm text-slate-600">
                <li><Link href="/help" className="hover:text-primary-600 transition-colors">帮助中心</Link></li>
                <li><Link href="/contact" className="hover:text-primary-600 transition-colors">联系我们</Link></li>
                <li><Link href="/status" className="hover:text-primary-600 transition-colors">服务状态</Link></li>
              </ul>
            </div>
            <div>
              <h4 className="text-sm font-semibold text-slate-900 mb-4">公司</h4>
              <ul className="space-y-2 text-sm text-slate-600">
                <li><Link href="/about" className="hover:text-primary-600 transition-colors">关于我们</Link></li>
                <li><Link href="/blog" className="hover:text-primary-600 transition-colors">博客</Link></li>
                <li><Link href="/careers" className="hover:text-primary-600 transition-colors">招聘</Link></li>
              </ul>
            </div>
          </div>
          <div className="mt-8 border-t border-slate-200 pt-8 text-center">
            <p className="text-sm text-slate-600">
              © 2024 WaveEcho. 保留所有权利。
            </p>
          </div>
        </div>
      </footer>
    </div>
  )
}
