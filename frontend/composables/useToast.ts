export const useToast = () => {
  const toasts = useState<any[]>('app_toasts', () => [])

  const addToast = (message: string, type: 'success' | 'error' | 'info' = 'success') => {
    const id = Date.now() + Math.random()
    toasts.value.push({ id, message, type })
    setTimeout(() => {
      toasts.value = toasts.value.filter((t: any) => t.id !== id)
    }, 3500)
  }

  // Meniru API vue-sonner agar kode lama tetap jalan
  const toast = {
    success: (msg: string) => addToast(msg, 'success'),
    error: (msg: string) => addToast(msg, 'error'),
    info: (msg: string) => addToast(msg, 'info')
  }

  return { toasts, toast, showToast: addToast }
}