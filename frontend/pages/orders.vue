<template>
  <div class="bg-bakery-cream min-h-screen py-12">
    <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8">
      <h1 class="font-serif text-3xl font-bold text-bakery-crust mb-8">Riwayat Pesanan</h1>

      <div v-if="pending" class="text-center py-10">Memuat pesanan...</div>
      <div v-else-if="!orders.length" class="text-center py-20 bg-white rounded-3xl shadow-sm border border-gray-100">
        <h2 class="text-xl font-bold text-gray-700 mb-4">Belum Ada Pesanan</h2>
        <NuxtLink to="/products" class="bg-bakery-caramel text-white px-6 py-2 rounded-lg font-bold hover:bg-[#a86516] transition">Mulai Belanja</NuxtLink>
      </div>

      <div v-else class="space-y-4">
        <div v-for="order in orders" :key="order.id" class="bg-white p-6 rounded-2xl shadow-sm border border-gray-100 hover:border-bakery-wheat transition-colors">
          <div class="flex flex-col md:flex-row justify-between md:items-center border-b border-gray-100 pb-4 mb-4 gap-4">
            <div>
              <p class="text-xs text-gray-500">Invoice: <span class="font-bold text-gray-700">{{ order.invoice_number }}</span></p>
              <p class="font-bold text-bakery-crust mt-1">{{ new Date(order.created_at).toLocaleDateString('id-ID', { year: 'numeric', month: 'long', day: 'numeric' }) }}</p>
            </div>
            <div class="text-left md:text-right flex md:flex-col items-center md:items-end gap-3 md:gap-1">
              <span class="inline-block px-3 py-1 rounded-full text-xs font-bold" :class="statusColor(order.status)">
                {{ order.status.toUpperCase() }}
              </span>
              <p class="font-black text-bakery-caramel text-lg">Rp {{ formatRupiah(order.grand_total) }}</p>
            </div>
          </div>
          <div class="flex flex-col md:flex-row justify-between md:items-end gap-4">
            <div class="flex-1">
              <p class="text-sm text-gray-600 line-clamp-1"><span class="font-bold">Penerima:</span> {{ order.customer_name }} ({{ order.customer_phone }})</p>
              <p class="text-sm text-gray-600 mt-1 line-clamp-1"><span class="font-bold">Alamat:</span> {{ order.shipping_address }}</p>
            </div>
            <button @click="openModal(order.id)" class="whitespace-nowrap bg-bakery-cream text-bakery-caramel hover:bg-bakery-caramel hover:text-white border border-bakery-wheat px-5 py-2 rounded-lg text-sm font-bold transition-colors">
              Lihat Detail
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- MODAL POPUP DETAIL PESANAN -->
    <Teleport to="body">
      <div v-if="isModalOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4 sm:p-6">
        <!-- Backdrop Gelap -->
        <div class="absolute inset-0 bg-black/60 backdrop-blur-sm transition-opacity" @click="closeModal"></div>
        
        <!-- Konten Modal -->
        <div class="relative bg-white rounded-3xl shadow-2xl w-full max-w-2xl max-h-[90vh] flex flex-col overflow-hidden">
          
          <!-- Header Modal -->
          <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
            <div>
              <h3 class="font-serif font-bold text-lg text-bakery-crust">Detail Pesanan</h3>
              <p v-if="selectedOrder" class="text-xs text-gray-500">Invoice: {{ selectedOrder.invoice_number }}</p>
            </div>
            <button @click="closeModal" class="text-gray-400 hover:text-red-500 transition-colors p-2 rounded-full hover:bg-red-50">
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
            </button>
          </div>

          <!-- Body Modal -->
          <div class="p-6 overflow-y-auto">
            <!-- Loading State -->
            <div v-if="loadingDetail" class="text-center py-12 text-gray-500 flex flex-col items-center justify-center">
              <svg class="animate-spin h-8 w-8 text-bakery-caramel mb-3" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
              Memuat detail pesanan...
            </div>
            
            <!-- Data Pesanan -->
            <div v-else-if="selectedOrder" class="space-y-6">
              
              <!-- Info Pengiriman -->
              <div class="bg-bakery-cream p-4 rounded-xl border border-bakery-wheat/50">
                <h4 class="font-bold text-sm text-bakery-crust mb-2">Informasi Pengiriman</h4>
                <p class="text-sm text-gray-700"><span class="font-semibold">Penerima:</span> {{ selectedOrder.customer_name }} ({{ selectedOrder.customer_phone }})</p>
                <p class="text-sm text-gray-700 mt-1"><span class="font-semibold">Alamat:</span> {{ selectedOrder.shipping_address }}</p>
                <p class="text-sm text-gray-700 mt-1"><span class="font-semibold">Metode:</span> {{ selectedOrder.shipping_method }}</p>
                <p v-if="selectedOrder.notes" class="text-sm text-gray-700 mt-1"><span class="font-semibold">Catatan:</span> {{ selectedOrder.notes }}</p>
              </div>

              <!-- Daftar Produk -->
              <div>
                <h4 class="font-bold text-sm text-bakery-crust mb-3 border-b border-gray-100 pb-2">Daftar Produk</h4>
                <div class="space-y-3">
                  <div v-for="item in selectedOrder.items" :key="item.id" class="flex gap-3 items-center bg-white border border-gray-100 p-3 rounded-xl shadow-sm">
                    <img :src="item.product?.image_url || 'https://images.unsplash.com/photo-1509440159596-0249088772ff?q=80&w=100'" class="w-14 h-14 rounded-lg object-cover" />
                    <div class="flex-1">
                      <h5 class="text-sm font-bold text-gray-800 line-clamp-1">{{ item.product_name }}</h5>
                      <p class="text-xs text-gray-500 mt-0.5">{{ item.quantity }} x Rp {{ formatRupiah(item.product_price) }}</p>
                    </div>
                    <span class="text-sm font-bold text-bakery-crust">Rp {{ formatRupiah(item.subtotal) }}</span>
                  </div>
                </div>
              </div>

              <!-- Ringkasan Pembayaran -->
              <div class="border-t border-gray-100 pt-4">
                <div class="flex justify-between text-sm mb-2">
                  <span class="text-gray-600">Total Harga Produk</span>
                  <span class="font-semibold text-gray-800">Rp {{ formatRupiah(selectedOrder.total_product_price) }}</span>
                </div>
                <div class="flex justify-between text-sm mb-2">
                  <span class="text-gray-600">Ongkos Kirim</span>
                  <span class="font-semibold text-gray-800">Rp {{ formatRupiah(selectedOrder.shipping_cost) }}</span>
                </div>
                <div class="flex justify-between text-sm mb-4">
                  <span class="text-gray-600">Metode Pembayaran</span>
                  <span class="font-semibold text-gray-800">{{ selectedOrder.payment_method }}</span>
                </div>
                <div class="flex justify-between border-t border-gray-200 pt-3 items-center">
                  <span class="font-bold text-gray-800">Total Bayar</span>
                  <span class="font-black text-bakery-caramel text-xl">Rp {{ formatRupiah(selectedOrder.grand_total) }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
const { toast } = useToast()
const { getHeaders, apiFetch } = useApi()

const { data: ordersRes, pending } = await useFetch('http://localhost:8080/api/orders', {
  headers: getHeaders()
})

const orders = computed(() => ordersRes.value?.data || ordersRes.value || [])
const formatRupiah = (angka: number) => new Intl.NumberFormat('id-ID').format(angka)

const isModalOpen = ref(false)
const loadingDetail = ref(false)
const selectedOrder = ref<any>(null)

const openModal = async (id: number) => {
  isModalOpen.value = true
  loadingDetail.value = true
  selectedOrder.value = null
  try {
    const res: any = await apiFetch(`/orders/${id}`, { method: 'GET' })
    selectedOrder.value = res.data || res
  } catch (e) {
    toast.error('Gagal memuat detail pesanan.')
    closeModal()
  } finally {
    loadingDetail.value = false
  }
}

const closeModal = () => {
  isModalOpen.value = false
  setTimeout(() => { selectedOrder.value = null }, 300)
}

const statusColor = (status: string) => {
  switch(status.toLowerCase()) {
    case 'pending': return 'bg-yellow-100 text-yellow-700'
    case 'processing': return 'bg-blue-100 text-blue-700'
    case 'shipped': return 'bg-indigo-100 text-indigo-700'
    case 'success':
    case 'completed': return 'bg-green-100 text-green-700'
    case 'cancelled': return 'bg-red-100 text-red-700'
    default: return 'bg-gray-100 text-gray-700'
  }
}
</script>