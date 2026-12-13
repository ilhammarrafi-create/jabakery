<template>
  <div class="p-10 font-sans bg-gray-50 min-h-screen">
    <div class="max-w-3xl mx-auto bg-white p-8 rounded-2xl shadow-lg border border-gray-200">
      <h1 class="text-2xl font-bold mb-6 text-gray-800">🛠️ Halaman Test API JA Bakery</h1>
      
      <div class="mb-6 p-4 bg-blue-50 border border-blue-200 rounded-lg">
        <p><strong>Status Login:</strong> <span :class="authStore.token ? 'text-green-600 font-bold' : 'text-red-600 font-bold'">{{ authStore.token ? 'SUDAH LOGIN' : 'BELUM LOGIN' }}</span></p>
        <p class="text-xs text-gray-500 mt-2 break-all"><strong>Token:</strong> {{ authStore.token || 'Tidak ada token' }}</p>
      </div>

      <div class="flex flex-wrap gap-3 mb-6">
        <button @click="testLogin" class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg font-bold shadow-sm transition">1. Login (User)</button>
        <button @click="testAddToCart" class="bg-green-600 hover:bg-green-700 text-white px-4 py-2 rounded-lg font-bold shadow-sm transition">2. Tambah ke Keranjang (ID 1)</button>
        <button @click="testGetCart" class="bg-yellow-500 hover:bg-yellow-600 text-white px-4 py-2 rounded-lg font-bold shadow-sm transition">3. Lihat Keranjang</button>
        <button @click="checkCookie" class="bg-purple-600 hover:bg-purple-700 text-white px-4 py-2 rounded-lg font-bold shadow-sm transition">4. Cek Cookie</button>
      </div>

      <div class="bg-gray-900 text-green-400 p-4 rounded-lg min-h-[250px] overflow-auto">
        <h3 class="font-bold mb-2 text-white">Output Log:</h3>
        <pre class="text-sm whitespace-pre-wrap font-mono">{{ logOutput }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
const authStore = useAuthStore()
const { get, post } = useApi()

const logOutput = ref('Silakan klik tombol di atas untuk memulai tes.\n')

const log = (msg: string) => {
  const time = new Date().toLocaleTimeString('id-ID')
  logOutput.value = `[${time}] ${msg}\n` + logOutput.value
}

const testLogin = async () => {
  log('Mencoba login sebagai user@dukamarket.test...')
  try {
    const res = await authStore.login({ email: 'user@dukamarket.test', password: 'password123' })
    log('✅ Login Berhasil! Respon: ' + JSON.stringify(res, null, 2))
    log('Token sekarang tersimpan di sistem.')
  } catch (e: any) {
    log('❌ Login Gagal: ' + JSON.stringify(e.data || e.message, null, 2))
  }
}

const testAddToCart = async () => {
  log('Mencoba POST /cart (Product ID: 1, Qty: 2)...')
  try {
    const res = await post('/cart', { product_id: 1, quantity: 2 })
    log('✅ Tambah Keranjang Berhasil! Respon: ' + JSON.stringify(res, null, 2))
  } catch (e: any) {
    log('❌ Tambah Keranjang Gagal: ' + JSON.stringify(e.data || e.message, null, 2))
  }
}

const testGetCart = async () => {
  log('Mencoba GET /cart...')
  try {
    const res = await get('/cart')
    log('✅ Lihat Keranjang Berhasil! Respon: ' + JSON.stringify(res, null, 2))
  } catch (e: any) {
    log('❌ Lihat Keranjang Gagal: ' + JSON.stringify(e.data || e.message, null, 2))
  }
}

const checkCookie = () => {
  const cookie = useCookie('duka_token')
  log('Isi Cookie duka_token di browser: ' + cookie.value)
}
</script>