<template>
  <div class="group bg-white rounded-2xl p-3 border border-gray-100 hover:border-bakery-wheat shadow-sm hover:shadow-xl transition-all duration-300 flex flex-col h-full relative">
    <NuxtLink :to="`/products/${product.id || product.ID}`" class="relative overflow-hidden rounded-xl aspect-square bg-gray-50 mb-4 block">
      <img :src="product.image_url || 'https://images.unsplash.com/photo-1509440159596-0249088772ff?q=80&w=400&auto=format&fit=crop'" :alt="product.name" class="object-cover w-full h-full group-hover:scale-105 transition-transform duration-500" />
      <div class="absolute top-2 left-2 bg-white/90 backdrop-blur-sm px-2 py-1 rounded-md text-[10px] font-bold text-bakery-crust uppercase tracking-wider">{{ product.category?.name || 'Roti' }}</div>
      <div v-if="product.discount_price" class="absolute top-2 right-2 bg-red-500 text-white px-2 py-1 rounded-md text-[10px] font-bold shadow-sm">PROMO</div>
    </NuxtLink>

    <div class="flex-1 flex flex-col">
      <NuxtLink :to="`/products/${product.id || product.ID}`">
        <h3 class="font-serif font-bold text-lg text-bakery-crust leading-tight mb-1 hover:text-bakery-caramel transition line-clamp-2">{{ product.name }}</h3>
      </NuxtLink>
      <p class="text-xs text-gray-500 line-clamp-2 mb-4">{{ product.description || 'Roti artisan berkualitas tinggi.' }}</p>
      
      <div class="mt-auto flex items-center justify-between">
        <div>
          <span v-if="product.discount_price" class="block text-xs text-gray-400 line-through">Rp {{ formatRupiah(product.price) }}</span>
          <span class="font-bold text-bakery-caramel text-lg">Rp {{ formatRupiah(product.discount_price || product.price) }}</span>
        </div>
        
        <button @click.prevent="addToCart" :disabled="loading" class="bg-bakery-cream hover:bg-bakery-caramel text-bakery-crust hover:text-white p-2.5 rounded-full transition-colors shadow-sm disabled:opacity-50">
          <svg v-if="!loading" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path></svg>
          <svg v-else class="w-5 h-5 animate-spin" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { toast } = useToast()
import { useAuthStore } from '~/stores/auth'
const props = defineProps({ product: { type: Object, required: true } })
const authStore = useAuthStore()
const { post } = useApi()
const loading = ref(false)

const formatRupiah = (angka: number) => new Intl.NumberFormat('id-ID').format(angka || 0)

const addToCart = async () => {
  if (!authStore.token) {
    toast.info('Silakan login terlebih dahulu untuk berbelanja.')
    return navigateTo('/login')
  }

  loading.value = true
  try {
    await post('/cart', { product_id: props.product.id || props.product.ID, quantity: 1 })
    toast.success(`Berhasil menambahkan ${props.product.name} ke keranjang!`)
    setTimeout(() => window.location.reload(), 1000)
  } catch (e: any) {
    toast.error('Gagal: ' + (e.data?.error || e.message || 'Terjadi kesalahan sistem'))
  } finally {
    loading.value = false
  }
}
</script>