<template>
  <footer class="bg-[#2B1F15] text-bakery-cream py-16 mt-auto border-t border-[#4A3525]">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 grid grid-cols-1 md:grid-cols-4 gap-12">
      
      <!-- Brand -->
      <div class="md:col-span-2">
        <div class="flex items-center gap-4 mb-6">
          <img 
            src="~/assets/img/ja-bakery.png" 
            alt="JA Bakery Logo" 
            class="h-16 w-auto object-contain drop-shadow-md" 
          />
          <h2 class="font-serif text-3xl font-bold text-white">JA Bakery.</h2>
        </div>
        <p class="text-bakery-wheat/70 max-w-sm text-sm leading-relaxed mb-6">
          Menghadirkan kehangatan roti artisan yang dibuat dengan tangan dan cinta setiap hari. Bahan alami, rasa premium untuk keluarga Indonesia.
        </p>
        <p class="text-bakery-wheat/50 text-xs">
          &copy; 2026 JA Bakery. All Rights Reserved. Baked with Love.
        </p>
      </div>
      
      <!-- Kategori Dinamis dari API -->
      <div>
        <h4 class="font-bold mb-4 text-white uppercase tracking-wider text-sm">Kategori Kami</h4>
        <ul class="space-y-3 text-sm text-bakery-wheat/70 font-medium">
          <li v-for="cat in categories" :key="cat.id">
            <NuxtLink :to="`/products?category=${cat.id}`" class="hover:text-bakery-caramel transition-colors">
              {{ cat.name }}
            </NuxtLink>
          </li>
          <li v-if="categories.length === 0" class="text-gray-500 italic">Memuat kategori...</li>
        </ul>
      </div>
      
      <!-- Hubungi Kami -->
      <div>
        <h4 class="font-bold mb-4 text-white uppercase tracking-wider text-sm">Hubungi Kami</h4>
        <ul class="space-y-3 text-sm text-bakery-wheat/70 font-medium">
          <li class="flex items-center gap-2"><span>✉️</span> hello@jabakery.com</li>
          <li class="flex items-center gap-2"><span>📞</span> +62 812 3456 7890</li>
          <li class="flex items-center gap-2"><span>📍</span> Jakarta, Indonesia</li>
        </ul>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
const { get } = useApi()
const categories = ref<any[]>([])

onMounted(async () => {
  try {
    const res: any = await get('/categories')
    categories.value = res.data || res || []
  } catch (e) {
    console.error('Gagal memuat kategori footer', e)
  }
})
</script>