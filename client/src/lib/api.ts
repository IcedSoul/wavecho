import axios, { AxiosResponse } from 'axios'
import { toast } from 'sonner'

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'

const apiClient = axios.create({
  baseURL: `${API_BASE_URL}/api`,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('auth-token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

apiClient.interceptors.response.use(
  (response) => {
    return response
  },
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('auth-token')
      localStorage.removeItem('auth-user')
      window.location.href = '/auth/login'
    }
    return Promise.reject(error)
  }
)

export interface User {
  id: string
  username: string
  email: string
  created_at: string
  updated_at: string
}

export interface AuthResponse {
  user: User
  token: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface RegisterRequest {
  username: string
  email: string
  password: string
}

export const authApi = {
  login: (data: LoginRequest): Promise<AxiosResponse<AuthResponse>> => {
    return apiClient.post('/auth/login', data)
  },

  register: (data: RegisterRequest): Promise<AxiosResponse<AuthResponse>> => {
    return apiClient.post('/auth/register', data)
  },

  getProfile: (): Promise<AxiosResponse<User>> => {
    return apiClient.get('/auth/profile')
  },

  logout: (): Promise<AxiosResponse<void>> => {
    return apiClient.post('/auth/logout')
  },
}

export const healthApi = {
  check: (): Promise<AxiosResponse<{ status: string; timestamp: string }>> => {
    return apiClient.get('/health')
  },
}

export default apiClient