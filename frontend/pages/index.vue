<template>
  <div class="bg-[#FDFBF7] min-h-screen pb-12">
    <section class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-12 pb-8 lg:pt-20 lg:pb-12 flex flex-col md:flex-row items-center gap-10">
      <div class="w-full md:w-1/2 space-y-6">
        <h1 class="font-serif text-5xl lg:text-6xl font-bold leading-tight text-[#4A3525]">Roti Artisan,<br/><span class="text-[#C87E1E] italic">Dibuat dengan Cinta.</span></h1>
        <p class="text-gray-600 max-w-md text-sm leading-relaxed">Nikmati kehangatan roti dan pastry artisan yang dibuat fresh setiap pagi. Dibuat dengan bahan alami pilihan untuk keluarga Anda.</p>
        <div class="pt-2">
          <NuxtLink to="/products" class="inline-block bg-[#C87E1E] hover:bg-[#a86516] text-white px-8 py-3.5 rounded-full font-semibold transition-all shadow-lg hover:-translate-y-0.5">Pesan Sekarang</NuxtLink>
        </div>
      </div>
      <div class="w-full md:w-1/2 relative">
        <div class="relative rounded-[2rem] overflow-hidden shadow-xl aspect-[4/3]">
          <img src="https://images.unsplash.com/photo-1509440159596-0249088772ff?q=80&w=1000&auto=format&fit=crop" class="object-cover w-full h-full" />
        </div>
      </div>
    </section>

    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-12 mt-8">
      <SlideCarousel />
      <CategoryGrid />
      <FlashSaleSection />
    </div>

    <section class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
      <div class="flex justify-between items-end mb-8 border-b border-gray-200 pb-4">
        <div>
          <h2 class="font-serif text-3xl font-bold text-[#4A3525]">Menu Roti Kami</h2>
          <p class="text-gray-500 mt-2 text-sm">Pilihan roti dan pastry terbaik yang siap dipesan.</p>
        </div>
        <NuxtLink to="/products" class="hidden md:block text-[#C87E1E] font-bold hover:underline">Lihat Semua Menu</NuxtLink>
      </div>
      <div v-if="pending" class="text-center py-10">Memuat produk...</div>
      <div v-else class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
        <ProductCard v-for="product in products" :key="product.ID || product.id" :product="product" />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
const config = useRuntimeConfig()
const baseUrl = config.public.apiBase || 'http://localhost:8080/api'
const { data: productsRes, pending } = await useFetch(`${baseUrl}/products`)
const products = computed(() => productsRes.value?.data || productsRes.value || [])
</script>