<template>
  <div class="bg-bakery-cream min-h-screen py-8">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex items-center gap-2 text-sm text-gray-500 mb-8">
        <NuxtLink to="/" class="hover:text-bakery-caramel">Beranda</NuxtLink>
        <span>/</span>
        <NuxtLink to="/products" class="hover:text-bakery-caramel">Menu Kami</NuxtLink>
        <span>/</span>
        <span class="font-bold text-bakery-crust">{{ product?.name }}</span>
      </div>

      <div v-if="pending" class="text-center py-20">Memuat detail produk...</div>

      <div v-else-if="product" class="bg-white rounded-3xl shadow-sm border border-bakery-wheat/50 p-6 md:p-10 mb-8 flex flex-col md:flex-row gap-10">
        <div class="w-full md:w-1/2">
          <div class="aspect-square rounded-2xl overflow-hidden bg-gray-50 border border-gray-100">
            <img :src="product.image_url" :alt="product.name" class="w-full h-full object-cover" />
          </div>
        </div>

        <div class="w-full md:w-1/2 flex flex-col justify-center">
          <h1 class="font-serif text-3xl md:text-4xl font-bold text-bakery-crust mb-4">{{ product.name }}</h1>
          <div class="flex items-center gap-4 mb-6">
            <div class="flex text-bakery-caramel text-lg">★★★★★</div>
            <span class="text-sm text-gray-500">({{ product.sold_count || 0 }} Terjual)</span>
          </div>

          <div class="mb-6">
            <span class="text-3xl font-black text-bakery-caramel">Rp {{ formatRupiah(product.discount_price || product.price) }}</span>
            <span v-if="product.discount_price" class="text-sm text-gray-400 line-through ml-3">Rp {{ formatRupiah(product.price) }}</span>
          </div>

          <p class="text-gray-600 text-sm leading-relaxed mb-8">{{ product.description }}</p>

          <div class="flex items-center gap-4 mb-8">
            <span class="text-sm font-bold text-gray-700">Jumlah:</span>
            <div class="flex items-center border border-gray-300 rounded-lg">
              <button @click="qty > 1 ? qty-- : null" class="px-3 py-1 hover:bg-gray-100">-</button>
              <input type="number" v-model="qty" class="w-12 text-center focus:outline-none text-sm font-bold" readonly />
              <button @click="qty++" class="px-3 py-1 hover:bg-gray-100">+</button>
            </div>
            <span class="text-xs text-gray-500">Stok: {{ product.stock }}</span>
          </div>

          <button @click="addToCart" :disabled="loading" class="w-full bg-bakery-caramel hover:bg-[#a86516] text-white py-3.5 rounded-xl font-bold text-sm shadow-md transition disabled:opacity-50">
            {{ loading ? 'Menambahkan...' : 'Tambah ke Keranjang' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { toast } = useToast()
import { useAuthStore } from '~/stores/auth'
const route = useRoute()
const authStore = useAuthStore()
const { apiFetch } = useApi()

const { data: productRes, pending } = await useFetch(`http://localhost:8080/api/products/${route.params.id}`)
const product = computed(() => productRes.value?.data || productRes.value || null)

const qty = ref(1)
const loading = ref(false)
const formatRupiah = (angka: number) => new Intl.NumberFormat('id-ID').format(angka)

const addToCart = async () => {
  if (!authStore.token) {
    toast.info('Silakan login terlebih dahulu.')
    return navigateTo('/login')
  }
  
  loading.value = true
  try {
    await apiFetch('/cart', { 
      method: 'POST', 
      body: { product_id: product.value.id, quantity: qty.value } 
    })
    toast.success('Berhasil ditambahkan ke keranjang!')
  } catch (e: any) {
    toast.error('Gagal: ' + JSON.stringify(e.data?.error || e.message))
  } finally {
    loading.value = false
  }
}
</script>