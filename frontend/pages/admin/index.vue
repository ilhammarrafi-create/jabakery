<template>
  <div class="max-w-7xl mx-auto">
    <!-- Header Dashboard -->
    <div class="mb-8 flex justify-between items-end">
      <div>
        <h1 class="text-3xl font-serif font-bold text-bakery-crust">Ikhtisar Toko</h1>
        <p class="text-sm text-gray-500 mt-1">Ringkasan performa JA Bakery hari ini.</p>
      </div>
      <div class="text-sm font-semibold text-gray-500 bg-white px-4 py-2 rounded-lg border border-gray-200">
        {{ new Date().toLocaleDateString('id-ID', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }) }}
      </div>
    </div>

    <!-- Kartu Statistik -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <div class="bg-white rounded-2xl p-6 shadow-sm border border-bakery-wheat/50 flex items-center gap-4">
        <div class="w-14 h-14 rounded-full bg-green-50 text-green-600 flex items-center justify-center text-2xl">
          💰
        </div>
        <div>
          <p class="text-xs font-bold text-gray-400 uppercase tracking-wider mb-1">Total Pendapatan</p>
          <h3 class="text-2xl font-black text-bakery-crust">Rp {{ formatRupiah(stats.total_revenue || 0) }}</h3>
        </div>
      </div>
      
      <div class="bg-white rounded-2xl p-6 shadow-sm border border-bakery-wheat/50 flex items-center gap-4">
        <div class="w-14 h-14 rounded-full bg-orange-50 text-bakery-caramel flex items-center justify-center text-2xl">
          🛒
        </div>
        <div>
          <p class="text-xs font-bold text-gray-400 uppercase tracking-wider mb-1">Total Transaksi</p>
          <h3 class="text-2xl font-black text-bakery-crust">{{ stats.total_transactions || 0 }}</h3>
        </div>
      </div>

      <div class="bg-white rounded-2xl p-6 shadow-sm border border-bakery-wheat/50 flex items-center gap-4">
        <div class="w-14 h-14 rounded-full bg-blue-50 text-blue-600 flex items-center justify-center text-2xl">
          🥐
        </div>
        <div>
          <p class="text-xs font-bold text-gray-400 uppercase tracking-wider mb-1">Total Produk</p>
          <h3 class="text-2xl font-black text-bakery-crust">{{ stats.total_products || 0 }}</h3>
        </div>
      </div>
    </div>

    <!-- Menu Cepat -->
    <h2 class="text-lg font-bold text-bakery-crust mb-4">Aksi Cepat</h2>
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
      <NuxtLink to="/admin/product" class="bg-white p-5 rounded-2xl border border-gray-100 hover:border-bakery-caramel hover:shadow-md transition flex flex-col items-center justify-center text-center gap-3 group">
        <div class="w-12 h-12 rounded-full bg-bakery-cream group-hover:bg-bakery-caramel group-hover:text-white transition-colors flex items-center justify-center text-xl">📦</div>
        <span class="text-sm font-bold text-gray-700 group-hover:text-bakery-caramel">Tambah Produk</span>
      </NuxtLink>
      <NuxtLink to="/admin/transaksi" class="bg-white p-5 rounded-2xl border border-gray-100 hover:border-bakery-caramel hover:shadow-md transition flex flex-col items-center justify-center text-center gap-3 group">
        <div class="w-12 h-12 rounded-full bg-bakery-cream group-hover:bg-bakery-caramel group-hover:text-white transition-colors flex items-center justify-center text-xl">🧾</div>
        <span class="text-sm font-bold text-gray-700 group-hover:text-bakery-caramel">Lihat Pesanan</span>
      </NuxtLink>
      <NuxtLink to="/admin/user" class="bg-white p-5 rounded-2xl border border-gray-100 hover:border-bakery-caramel hover:shadow-md transition flex flex-col items-center justify-center text-center gap-3 group">
        <div class="w-12 h-12 rounded-full bg-bakery-cream group-hover:bg-bakery-caramel group-hover:text-white transition-colors flex items-center justify-center text-xl">👥</div>
        <span class="text-sm font-bold text-gray-700 group-hover:text-bakery-caramel">Data Pelanggan</span>
      </NuxtLink>
      <NuxtLink to="/admin/slides" class="bg-white p-5 rounded-2xl border border-gray-100 hover:border-bakery-caramel hover:shadow-md transition flex flex-col items-center justify-center text-center gap-3 group">
        <div class="w-12 h-12 rounded-full bg-bakery-cream group-hover:bg-bakery-caramel group-hover:text-white transition-colors flex items-center justify-center text-xl">🖼️</div>
        <span class="text-sm font-bold text-gray-700 group-hover:text-bakery-caramel">Ubah Banner</span>
      </NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
// Memastikan halaman ini menggunakan layout admin (FIX untuk audit)
definePageMeta({
  layout: 'admin'
})

const config = useRuntimeConfig()
const baseUrl = config.public.apiBase || 'http://localhost:8080/api'

const { data: statsRes } = await useFetch(`${baseUrl}/admin/stats`)
const stats = computed(() => statsRes.value?.data || statsRes.value || {})

const formatRupiah = (angka: number) => {
  return new Intl.NumberFormat('id-ID').format(angka)
}
</script>