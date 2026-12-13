<template>
  <div class="bg-white p-6 rounded-3xl shadow-sm border border-gray-100">
    <h2 class="text-2xl font-serif font-bold text-[#4A3525] mb-6">Kategori Menu</h2>
    <div class="grid grid-cols-2 md:grid-cols-6 gap-4">
      <NuxtLink v-for="cat in categories" :key="cat.id" to="/products" class="flex flex-col items-center p-3 rounded-2xl hover:bg-[#FDFBF7] border border-transparent hover:border-[#C87E1E] transition group">
        <div class="w-16 h-16 rounded-full overflow-hidden mb-3 bg-gray-100">
          <img :src="cat.icon_url || 'https://images.unsplash.com/photo-1509440159596-0249088772ff?q=80&w=200'" class="w-full h-full object-cover group-hover:scale-110 transition" />
        </div>
        <span class="text-xs font-bold text-center text-[#4A3525] group-hover:text-[#C87E1E]">{{ cat.name }}</span>
      </NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
const config = useRuntimeConfig()
const baseUrl = config.public.apiBase || 'http://localhost:8080/api'
const { data: catRes } = await useFetch(`${baseUrl}/categories`)
const categories = computed(() => catRes.value?.data || catRes.value || [])
</script>