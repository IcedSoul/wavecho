import type { Metadata } from 'next'
import { Inter } from 'next/font/google'
import './globals.css'

const inter = Inter({ subsets: ['latin'] })

export const metadata: Metadata = {
  title: 'WaveEcho - 现代化全栈应用开发框架',
  description: 'WaveEcho 是一个基于 Go + Fiber 后端和 Next.js 前端的全栈框架，提供高性能、可扩展的解决方案，让开发变得简单高效。',
  keywords: ['Go', 'Fiber', 'Next.js', 'React', 'TypeScript', '全栈', 'Web开发', 'API'],
  authors: [{ name: 'WaveEcho Team' }],
  creator: 'WaveEcho',
  publisher: 'WaveEcho',
  formatDetection: {
    email: false,
    address: false,
    telephone: false,
  },
  metadataBase: new URL('http://localhost:3000'),
  alternates: {
    canonical: '/',
  },
  openGraph: {
    title: 'WaveEcho - 现代化全栈应用开发框架',
    description: '基于 Go + Fiber 后端和 Next.js 前端的全栈框架，提供高性能、可扩展的解决方案。',
    url: 'http://localhost:3000',
    siteName: 'WaveEcho',
    images: [
      {
        url: '/og-image.jpg',
        width: 1200,
        height: 630,
        alt: 'WaveEcho - 现代化全栈应用开发框架',
      },
    ],
    locale: 'zh_CN',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'WaveEcho - 现代化全栈应用开发框架',
    description: '基于 Go + Fiber 后端和 Next.js 前端的全栈框架，提供高性能、可扩展的解决方案。',
    images: ['/og-image.jpg'],
  },
  robots: {
    index: true,
    follow: true,
    googleBot: {
      index: true,
      follow: true,
      'max-video-preview': -1,
      'max-image-preview': 'large',
      'max-snippet': -1,
    },
  },
  verification: {
    google: 'your-google-verification-code',
  },
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="zh-CN" className="h-full">
      <body className={`${inter.className} h-full antialiased`}>
        {children}
      </body>
    </html>
  )
}
