<template>
  <header class="text-white sticky top-0 z-50 shadow-md">
    <!-- 1. Top Utility Bar -->
    <div class="bg-[#1e3282] text-[12px] py-1.5 border-b border-white/10 font-normal">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex flex-wrap justify-between items-center gap-2">
        <!-- Left: Language, Currency, Phone -->
        <div class="flex items-center space-x-4 text-white/80">
          <div class="flex items-center gap-1 cursor-pointer hover:text-white transition">
            <span>Language: <strong>English</strong></span>
            <svg class="w-3 h-3 opacity-70" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
            </svg>
          </div>
          <span class="text-white/20">|</span>
          <div class="flex items-center gap-1 cursor-pointer hover:text-white transition">
            <span>Currency: <strong>IDR (Rp)</strong></span>
            <svg class="w-3 h-3 opacity-70" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
            </svg>
          </div>
          <span class="text-white/20">|</span>
          <div class="flex items-center gap-1.5 hover:text-white transition">
            <svg class="w-3.5 h-3.5 text-[#fcbe00]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path>
            </svg>
            <span>Need Help? <strong class="text-white">+001 123 456 789</strong></span>
          </div>
        </div>

        <!-- Right: Links & Admin -->
        <div class="flex items-center space-x-4 text-white/80">
          <NuxtLink to="/" class="hover:text-white transition">About Us</NuxtLink>
          <span class="text-white/20">|</span>
          <NuxtLink to="/orders" class="hover:text-white transition">Order Tracking</NuxtLink>
          <span class="text-white/20">|</span>
          <NuxtLink to="/" class="hover:text-white transition">Contact Us</NuxtLink>
          <span class="text-white/20">|</span>
          <NuxtLink to="/" class="hover:text-white transition">FAQs</NuxtLink>

          <!-- Admin Portal Link (if admin) -->
          <template v-if="authStore.isAdmin">
            <span class="text-white/20">|</span>
            <NuxtLink
              to="/admin"
              class="bg-[#fcbe00] text-gray-950 font-bold px-2 py-0.5 rounded text-[11px] hover:bg-yellow-400 transition flex items-center gap-1"
            >
              <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"></path>
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"></path>
              </svg>
              Admin Panel
            </NuxtLink>
          </template>
        </div>
      </div>
    </div>

    <!-- 2. Main Header: Logo, Search, Actions -->
    <div class="bg-[#233a95] py-4">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex items-center justify-between gap-6">
        <!-- Logo Dukamarket -->
        <NuxtLink to="/" class="flex items-center gap-1.5 flex-shrink-0 group">
          <span class="text-2xl sm:text-3xl font-extrabold tracking-tight text-white font-sans lowercase">
            duka<span class="text-[#fcbe00]">market</span>
          </span>
          <div class="w-2 h-2 rounded-full bg-[#fcbe00] mb-3"></div>
        </NuxtLink>

        <!-- Center Search Bar with Category Select -->
        <div class="flex-1 max-w-3xl xl:max-w-4xl hidden md:block">
          <form @submit.prevent="handleSearch" class="bg-white rounded overflow-hidden flex items-center shadow-sm">
            <!-- Category Dropdown Select -->
            <div class="relative flex-shrink-0">
              <select
                v-model="selectedCategory"
                class="bg-transparent text-gray-700 text-xs py-2.5 pl-3 pr-7 font-medium border-r border-gray-200 focus:outline-none cursor-pointer appearance-none"
              >
                <option value="">All Category</option>
                <option v-for="cat in categories" :key="cat.id" :value="cat.id">
                  {{ cat.name }}
                </option>
              </select>
              <div class="pointer-events-none absolute inset-y-0 right-0 flex items-center px-2 text-gray-500">
                <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
                </svg>
              </div>
            </div>

            <!-- Text Input -->
            <input
              v-model="searchQuery"
              type="text"
              placeholder="I'm shopping for..."
              class="flex-1 px-4 py-2.5 text-xs text-gray-800 placeholder-gray-400 focus:outline-none"
            />

            <!-- Search Button -->
            <button
              type="submit"
              class="bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 px-5 py-2.5 transition flex items-center justify-center font-bold"
              title="Search"
            >
              <svg class="w-4 h-4 text-gray-900" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"></path>
              </svg>
            </button>
          </form>
        </div>

        <!-- Right Side Utility Actions -->
        <div class="flex items-center space-x-6 text-white flex-shrink-0">
          <!-- 1. User / My Account -->
          <div class="relative group cursor-pointer py-1">
            <div class="flex items-center gap-2.5 hover:opacity-90 transition">
              <div class="w-9 h-9 rounded-full border border-white/20 flex items-center justify-center text-white/90">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"></path>
                </svg>
              </div>
              <div class="text-left leading-tight hidden lg:block">
                <span class="text-[11px] text-white/70 block">
                  {{ authStore.isAuthenticated ? 'Hello,' : 'Login' }}
                </span>
                <span class="text-xs font-bold text-white block max-w-[100px] truncate">
                  {{ authStore.isAuthenticated ? authStore.user?.name : 'My Account' }}
                </span>
              </div>
            </div>

            <!-- Dropdown Menu -->
            <div class="absolute right-0 mt-2 w-48 bg-white text-gray-800 rounded-md shadow-xl py-2 hidden group-hover:block z-50 text-xs border border-gray-100">
              <template v-if="authStore.isAuthenticated">
                <div class="px-4 py-2 border-b border-gray-100 text-gray-500">
                  Logged in as <br />
                  <strong class="text-gray-900 font-semibold">{{ authStore.user?.email }}</strong>
                </div>
                <NuxtLink to="/orders" class="block px-4 py-2 hover:bg-gray-50 hover:text-[#233a95] font-medium transition">
                  My Orders & Tracking
                </NuxtLink>
                <NuxtLink v-if="authStore.isAdmin" to="/admin" class="block px-4 py-2 hover:bg-gray-50 hover:text-[#233a95] font-medium transition text-blue-600">
                  Admin Control Panel
                </NuxtLink>
                <button
                  @click="authStore.logout"
                  class="w-full text-left px-4 py-2 hover:bg-red-50 text-red-600 font-semibold transition"
                >
                  Logout
                </button>
              </template>
              <template v-else>
                <NuxtLink to="/login" class="block px-4 py-2 hover:bg-gray-50 hover:text-[#233a95] font-semibold transition">
                  Sign In
                </NuxtLink>
                <NuxtLink to="/register" class="block px-4 py-2 hover:bg-gray-50 hover:text-[#233a95] font-medium transition">
                  Create an Account
                </NuxtLink>
              </template>
            </div>
          </div>

          <!-- 2. Wishlist / Favorites -->
          <NuxtLink to="/wishlist" class="flex items-center gap-2.5 hover:opacity-90 transition group cursor-pointer" title="Wishlist">
            <div class="relative">
              <svg class="w-6 h-6 text-white group-hover:text-[#fcbe00] transition" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z"></path>
              </svg>
              <span class="absolute -top-1.5 -right-2 bg-[#fcbe00] text-gray-950 text-[10px] font-black w-4 h-4 rounded-full flex items-center justify-center">
                {{ wishlistStore.totalCount }}
              </span>
            </div>
            <div class="text-left leading-tight hidden xl:block">
              <span class="text-[11px] text-white/70 block">Favorite</span>
              <span class="text-xs font-bold text-white block">My Wishlist</span>
            </div>
          </NuxtLink>

          <!-- 3. Your Cart -->
          <NuxtLink to="/cart" class="flex items-center gap-2.5 hover:opacity-90 transition group cursor-pointer" title="View Cart">
            <div class="relative">
              <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
              </svg>
              <span
                class="absolute -top-1.5 -right-2 bg-[#fcbe00] text-gray-950 text-[10px] font-black w-4 h-4 rounded-full flex items-center justify-center"
              >
                {{ cartStore.totalCount }}
              </span>
            </div>
            <div class="text-left leading-tight hidden lg:block">
              <span class="text-[11px] text-white/70 block">Your Cart:</span>
              <span class="text-xs font-bold text-[#fcbe00] block">
                {{ formatRupiah(cartStore.totalPrice) }}
              </span>
            </div>
          </NuxtLink>
        </div>
      </div>
    </div>

    <!-- 3. Secondary Navigation Bar: Department & Links -->
    <div class="bg-[#1d317e] border-t border-white/10 text-xs font-medium">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex items-center justify-between">
        <!-- Left: SHOP BY DEPARTMENT Dropdown -->
        <div class="relative group">
          <button class="bg-[#172554] text-white font-bold py-3 px-5 flex items-center gap-3 hover:bg-[#152048] transition">
            <svg class="w-4 h-4 text-[#fcbe00]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M4 6h16M4 12h16M4 18h16"></path>
            </svg>
            <span class="tracking-wider uppercase font-bold text-[11px]">SHOP BY DEPARTMENT</span>
            <svg class="w-3.5 h-3.5 opacity-70 ml-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path>
            </svg>
          </button>

          <!-- Department Menu Dropdown -->
          <div class="absolute left-0 top-full w-60 bg-white text-gray-800 shadow-xl border border-gray-100 hidden group-hover:block z-50 py-1">
            <NuxtLink
              v-for="cat in categories"
              :key="cat.id"
              :to="`/products?category_id=${cat.id}`"
              class="px-4 py-2 hover:bg-blue-50 hover:text-[#233a95] flex items-center justify-between transition border-b border-gray-50 last:border-none"
            >
              <span>{{ cat.name }}</span>
              <svg class="w-3 h-3 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"></path>
              </svg>
            </NuxtLink>
            <NuxtLink to="/products" class="px-4 py-2.5 bg-gray-50 text-[#233a95] font-bold block text-center hover:bg-gray-100 transition">
              View All Categories &rarr;
            </NuxtLink>
          </div>
        </div>

        <!-- Middle: Nav Links -->
        <nav class="hidden md:flex items-center space-x-6 text-white/90 uppercase text-[11px] font-bold tracking-wider">
          <NuxtLink to="/" class="hover:text-[#fcbe00] transition py-3 flex items-center gap-1">
            <span>HOME</span>
            <svg class="w-2.5 h-2.5 opacity-60" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path></svg>
          </NuxtLink>
          <NuxtLink to="/" class="hover:text-[#fcbe00] transition py-3">ABOUT US</NuxtLink>
          <NuxtLink to="/products" class="hover:text-[#fcbe00] transition py-3 flex items-center gap-1">
            <span>SHOP</span>
            <svg class="w-2.5 h-2.5 opacity-60" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"></path></svg>
          </NuxtLink>
          <NuxtLink to="/products?flash_sale=true" class="hover:text-[#fcbe00] transition py-3 text-[#fcbe00]">
            DEALS OF THE DAY
          </NuxtLink>
          <NuxtLink to="/orders" class="hover:text-[#fcbe00] transition py-3">MY ORDERS</NuxtLink>
        </nav>

        <!-- Right: Promo Text -->
        <div class="text-[11px] text-white/80 hidden lg:flex items-center gap-1.5">
          <svg class="w-3.5 h-3.5 text-[#fcbe00]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path>
          </svg>
          <span>Spend <strong class="text-white">Rp 500.000</strong> more and get free shipping!</span>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useCartStore } from '~/stores/cart'
import { useWishlistStore } from '~/stores/wishlist'
import { useFormat } from '~/composables/useFormat'
import { useApi } from '~/composables/useApi'

const authStore = useAuthStore()
const cartStore = useCartStore()
const wishlistStore = useWishlistStore()
const { formatRupiah } = useFormat()
const api = useApi()

const searchQuery = ref('')
const selectedCategory = ref('')
const categories = ref<any[]>([])
const route = useRoute()

onMounted(async () => {
  if (route.query.q) {
    searchQuery.value = String(route.query.q)
  }
  if (route.query.category_id) {
    selectedCategory.value = String(route.query.category_id)
  }
  if (authStore.isAuthenticated) {
    cartStore.fetchCart()
  }

  // Fetch categories for search selector & department menu
  try {
    const res: any = await api.get('/categories')
    if (res && res.data) {
      categories.value = res.data
    }
  } catch (err) {
    console.error('Failed to load header categories', err)
  }
})

const handleSearch = () => {
  const query: Record<string, string> = {}
  if (searchQuery.value.trim()) {
    query.q = searchQuery.value.trim()
  }
  if (selectedCategory.value) {
    query.category_id = selectedCategory.value
  }

  navigateTo({
    path: '/products',
    query
  })
}
</script>
