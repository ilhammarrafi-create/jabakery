<template>
  <div class="bg-bakery-cream min-h-screen py-12">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
      <h1 class="font-serif text-3xl font-bold text-bakery-crust mb-8">Keranjang Belanja</h1>

      <div v-if="pending" class="text-center py-10">Memuat keranjang...</div>
      <div v-else-if="!cartItems.length" class="text-center py-20 bg-white rounded-3xl shadow-sm border border-gray-100">
        <h2 class="text-xl font-bold text-gray-700 mb-4">Keranjang Anda Kosong</h2>
        <NuxtLink to="/products" class="bg-bakery-caramel text-white px-6 py-2 rounded-lg font-bold">Mulai Belanja</NuxtLink>
      </div>

      <div v-else class="flex flex-col lg:flex-row gap-8">
        <div class="w-full lg:w-2/3 space-y-4">
          <div v-for="item in cartItems" :key="item.id" class="bg-white p-4 rounded-2xl shadow-sm border border-gray-100 flex items-center gap-4">
            <img :src="item.product?.image_url" class="w-20 h-20 object-cover rounded-xl" />
            <div class="flex-1">
              <h3 class="font-bold text-bakery-crust">{{ item.product?.name }}</h3>
              <p class="text-bakery-caramel font-bold text-sm mt-1">Rp {{ formatRupiah(item.product?.discount_price || item.product?.price) }}</p>
            </div>
            <div class="flex items-center border border-gray-200 rounded-lg">
              <button @click="updateQty(item, item.quantity - 1)" class="px-2 py-1">-</button>
              <span class="px-3 text-sm font-bold">{{ item.quantity }}</span>
              <button @click="updateQty(item, item.quantity + 1)" class="px-2 py-1">+</button>
            </div>
            <button @click="removeItem(item.id)" class="text-red-500 hover:text-red-700 text-sm font-bold">Hapus</button>
          </div>
        </div>

        <div class="w-full lg:w-1/3">
          <div class="bg-white p-6 rounded-3xl shadow-sm border border-gray-100 sticky top-24">
            <h2 class="font-bold text-lg text-bakery-crust mb-4 border-b pb-4">Ringkasan Pesanan</h2>
            <div class="flex justify-between mb-4">
              <span class="text-gray-500">Total Harga</span>
              <span class="font-black text-bakery-caramel text-xl">Rp {{ formatRupiah(subtotal) }}</span>
            </div>
            <NuxtLink to="/checkout" class="block text-center w-full bg-bakery-caramel text-white py-3.5 rounded-xl font-bold hover:bg-[#a86516] transition">Lanjut ke Pembayaran</NuxtLink>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { getHeaders, apiFetch } = useApi()

// useFetch akan otomatis membawa token di server-side rendering
const { data: cartRes, pending, refresh } = await useFetch('http://localhost:8080/api/cart', {
  headers: getHeaders()
})

const cartItems = computed(() => cartRes.value?.data || [])
const subtotal = computed(() => cartRes.value?.subtotal || 0)
const formatRupiah = (angka: number) => new Intl.NumberFormat('id-ID').format(angka)

const updateQty = async (item: any, newQty: number) => {
  if (newQty < 1) return
  await apiFetch(`/cart/${item.id}`, { method: 'PUT', body: { quantity: newQty } })
  refresh()
}

const removeItem = async (id: number) => {
  await apiFetch(`/cart/${id}`, { method: 'DELETE' })
  refresh()
}
</script>