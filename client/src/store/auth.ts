import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import { User } from '@/lib/api'

interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  setUser: (user: User) => void
  setToken: (token: string) => void
  logout: () => void
  initialize: () => void
}

export const useAuthStore = create<AuthState>()()
  persist(
    (set, get) => ({
      user: null,
      token: null,
      isAuthenticated: false,

      setUser: (user: User) => {
        set({ user, isAuthenticated: true })
      },

      setToken: (token: string) => {
        set({ token })
        if (typeof window !== 'undefined') {
          localStorage.setItem('auth-token', token)
        }
      },

      logout: () => {
        set({ user: null, token: null, isAuthenticated: false })
        if (typeof window !== 'undefined') {
          localStorage.removeItem('auth-token')
          localStorage.removeItem('auth-user')
        }
      },

      initialize: () => {
        if (typeof window !== 'undefined') {
          const token = localStorage.getItem('auth-token')
          const userStr = localStorage.getItem('auth-user')
          
          if (token && userStr) {
            try {
              const user = JSON.parse(userStr)
              set({ user, token, isAuthenticated: true })
            } catch (error) {
              console.error('Failed to parse stored user data:', error)
              get().logout()
            }
          }
        }
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        user: state.user,
        token: state.token,
        isAuthenticated: state.isAuthenticated,
      }),
    }
  )