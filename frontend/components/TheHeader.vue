<template>
  <header class="bg-white border-b border-bakery-wheat sticky top-0 z-50 shadow-sm">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex justify-between items-center h-20">
      
      <!-- Logo JA Bakery -->
      <NuxtLink to="/" class="flex items-center gap-3 group">
        <img 
          src="~/assets/img/ja-bakery.png" 
          alt="JA Bakery Logo" 
          class="h-10 md:h-12 w-auto object-contain group-hover:scale-105 transition-transform"
        />
        <span class="font-serif text-2xl font-bold tracking-tight text-bakery-crust group-hover:text-bakery-caramel transition-colors hidden sm:block">
          JA Bakery
        </span>
      </NuxtLink>

      <!-- Menu Navigasi Tengah -->
      <nav class="hidden md:flex gap-8 text-sm font-semibold text-gray-700">
        <NuxtLink to="/" class="hover:text-bakery-caramel transition-colors">Beranda</NuxtLink>
        <NuxtLink to="/products" class="hover:text-bakery-caramel transition-colors">Menu Roti</NuxtLink>
        <NuxtLink v-if="isLoggedIn" to="/orders" class="hover:text-bakery-caramel transition-colors">Pesanan Saya</NuxtLink>
        <NuxtLink v-if="isAdmin" to="/admin" class="text-bakery-caramel hover:text-bakery-crust transition-colors">Dashboard Admin</NuxtLink>
      </nav>

      <!-- Tombol Kanan (Cart & User) -->
      <div class="flex items-center gap-6">
        <!-- Keranjang -->
        <NuxtLink to="/cart" class="text-bakery-crust hover:text-bakery-caramel transition-colors relative">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z"></path></svg>
          <span v-if="cartCount > 0" class="absolute -top-2 -right-2 bg-bakery-caramel text-white text-[10px] font-bold w-5 h-5 flex items-center justify-center rounded-full border-2 border-white shadow-sm">
            {{ cartCount }}
          </span>
        </NuxtLink>

        <!-- Status Login -->
        <div v-if="isLoggedIn" class="flex items-center gap-4">
          <span class="hidden md:block text-sm font-bold text-bakery-crust">Halo, {{ userName.split(' ')[0] }}</span>
          <button @click="handleLogout" class="text-xs bg-red-50 text-red-600 hover:bg-red-100 px-4 py-2 rounded-full font-bold transition">
            Keluar
          </button>
        </div>
        <NuxtLink v-else to="/login" class="hidden md:inline-block bg-bakery-caramel hover:bg-[#a86516] text-white px-6 py-2 rounded-full text-sm font-semibold transition-colors shadow-sm">
          Masuk
        </NuxtLink>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
const authStore = useAuthStore()
const { get } = useApi()

const isLoggedIn = computed(() => authStore.isAuthenticated)
const isAdmin = computed(() => authStore.isAdmin)
const userName = computed(() => authStore.user?.name || 'User')

const cartCount = ref(0)

// Fungsi mengambil jumlah barang di keranjang
const fetchCartCount = async () => {
  if (isLoggedIn.value) {
    try {
      const res: any = await get('/cart')
      cartCount.value = res.count || 0
    } catch (e) {
      console.error('Gagal memuat jumlah keranjang', e)
    }
  }
}

const handleLogout = () => {
  authStore.logout()
  cartCount.value = 0
}

// Pantau perubahan rute untuk update jumlah keranjang
const route = useRoute()
watch(() => route.path, () => {
  fetchCartCount()
})

onMounted(() => {
  fetchCartCount()
})
</script>