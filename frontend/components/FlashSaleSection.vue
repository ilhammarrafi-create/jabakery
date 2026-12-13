<template>
  <div class="bg-white p-6 rounded-3xl shadow-sm border border-gray-100">
    <div class="flex justify-between items-center mb-6">
      <h2 class="text-2xl font-serif font-bold text-[#4A3525]">Promo Spesial</h2>
      <NuxtLink to="/products" class="text-[#C87E1E] text-sm font-bold hover:underline">Lihat Semua</NuxtLink>
    </div>
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
      <ProductCard v-for="p in flashProducts" :key="p.id" :product="p" />
    </div>
  </div>
</template>

<script setup lang="ts">
const config = useRuntimeConfig()
const baseUrl = config.public.apiBase || 'http://localhost:8080/api'
const { data: productsRes } = await useFetch(`${baseUrl}/products`)
const flashProducts = computed(() => {
  const all = productsRes.value?.data || productsRes.value || []
  return all.filter(p => p.is_flash_sale == 1).slice(0, 4)
})
</script>