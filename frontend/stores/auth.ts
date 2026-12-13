import { defineStore } from 'pinia'

export interface User {
  id: number
  name: string
  email: string
  phone: string
  address: string
  role: 'admin' | 'user'
}

export const useAuthStore = defineStore('auth', () => {
  const { apiFetch } = useApi()
  
  const tokenCookie = useCookie<string | null>('duka_token', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax'
  })
  const userCookie = useCookie<User | null>('duka_user', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax'
  })

  const token = ref<string | null>(tokenCookie.value || null)
  const user = ref<User | null>(userCookie.value || null)
  const loading = ref<boolean>(false)

  const isAuthenticated = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  const setAuth = (newToken: string, newUser: User) => {
    token.value = newToken
    user.value = newUser
    tokenCookie.value = newToken
    userCookie.value = newUser
  }

  const login = async (credentials: { email: string; password: string }) => {
    loading.value = true
    try {
      const res: any = await apiFetch('/auth/login', {
        method: 'POST',
        body: credentials
      })
      
      // Mendeteksi format respons backend (bisa res.token atau res.data.token)
      const resToken = res.token || res.data?.token
      const resUser = res.user || res.data?.user

      if (resToken && resUser) {
        setAuth(resToken, resUser)
        return { success: true, user: resUser }
      } else {
        return { success: false, message: 'Format respons login tidak valid.' }
      }
    } catch (e: any) {
      return { success: false, message: e.data?.error || 'Email atau password salah.' }
    } finally {
      loading.value = false
    }
  }

  const logout = () => {
    token.value = null
    user.value = null
    tokenCookie.value = null
    userCookie.value = null
    navigateTo('/login')
  }

  return {
    token,
    user,
    loading,
    isAuthenticated,
    isAdmin,
    login,
    logout,
    setAuth
  }
})