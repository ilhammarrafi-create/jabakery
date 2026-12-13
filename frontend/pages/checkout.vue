<template>
  <div class="bg-bakery-cream min-h-screen py-12">
    <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
      <h1 class="font-serif text-3xl font-bold text-bakery-crust mb-2">Pembayaran Pesanan</h1>
      <p class="text-gray-500 mb-8">Selesaikan detail pengiriman dan pembayaran Anda di bawah ini.</p>

      <div class="flex flex-col lg:flex-row gap-8">
        
        <!-- KOLOM KIRI: FORM CHECKOUT -->
        <div class="w-full lg:w-2/3 bg-white p-6 md:p-8 rounded-3xl shadow-sm border border-bakery-wheat/50">
          <form @submit.prevent="processCheckout" class="space-y-8">
            
            <!-- STEP 1: INFO PENERIMA -->
            <div>
              <div class="flex items-center gap-3 mb-5 border-b border-gray-100 pb-3">
                <span class="w-8 h-8 rounded-full bg-bakery-caramel text-white flex items-center justify-center font-bold text-sm shadow-sm">1</span>
                <h2 class="font-bold text-lg text-bakery-crust">Informasi Penerima</h2>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <!-- Nama Lengkap -->
                <div>
                  <label class="block text-sm font-bold text-gray-700 mb-1.5">Nama Lengkap <span class="text-red-500">*</span></label>
                  <input 
                    v-model="form.customer_name" 
                    type="text" 
                    required 
                    minlength="3"
                    placeholder="Contoh: Budi Santoso" 
                    class="w-full px-4 py-3 border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-bakery-caramel/20 focus:border-bakery-caramel text-sm transition-all"
                  >
                  <p class="text-[11px] text-gray-400 mt-1">Sesuaikan dengan nama penerima asli.</p>
                </div>

                <!-- No HP -->
                <div>
                  <label class="block text-sm font-bold text-gray-700 mb-1.5">Nomor Handphone (WhatsApp) <span class="text-red-500">*</span></label>
                  <input 
                    v-model="form.customer_phone" 
                    type="tel" 
                    required 
                    minlength="9"
                    maxlength="15"
                    placeholder="Contoh: 081234567890" 
                    class="w-full px-4 py-3 border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-bakery-caramel/20 focus:border-bakery-caramel text-sm transition-all"
                  >
                  <p class="text-[11px] text-gray-400 mt-1">Gunakan nomor aktif, kurir akan menghubungi Anda.</p>
                </div>
              </div>

              <!-- Alamat Lengkap -->
              <div class="mt-5">
                <label class="block text-sm font-bold text-gray-700 mb-1.5">Alamat Lengkap Pengiriman <span class="text-red-500">*</span></label>
                <textarea 
                  v-model="form.shipping_address" 
                  required 
                  rows="3" 
                  minlength="10"
                  placeholder="Contoh: Jl. Sudirman No. 123, RT 01/RW 02, Kel. Menteng, Kec. Menteng, Jakarta Pusat, 10310" 
                  class="w-full px-4 py-3 border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-bakery-caramel/20 focus:border-bakery-caramel text-sm transition-all resize-none"
                ></textarea>
                <p class="text-[11px] text-gray-400 mt-1">Tuliskan nama jalan, nomor rumah, RT/RW, kelurahan, dan kode pos secara jelas.</p>
              </div>

              <!-- Catatan Kurir -->
              <div class="mt-5">
                <label class="block text-sm font-bold text-gray-700 mb-1.5">Catatan untuk Kurir (Opsional)</label>
                <input 
                  v-model="form.notes" 
                  type="text" 
                  placeholder="Contoh: Titip ke satpam jika rumah kosong / Pagar warna hitam" 
                  class="w-full px-4 py-3 border border-gray-300 rounded-xl focus:outline-none focus:ring-2 focus:ring-bakery-caramel/20 focus:border-bakery-caramel text-sm transition-all"
                >
              </div>
            </div>

            <!-- STEP 2: METODE PENGIRIMAN -->
            <div>
              <div class="flex items-center gap-3 mb-5 border-b border-gray-100 pb-3">
                <span class="w-8 h-8 rounded-full bg-bakery-caramel text-white flex items-center justify-center font-bold text-sm shadow-sm">2</span>
                <h2 class="font-bold text-lg text-bakery-crust">Pilih Pengiriman</h2>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                <label class="relative flex flex-col p-4 border rounded-xl cursor-pointer hover:bg-gray-50 transition-all" :class="form.shipping_method === 'Reguler' ? 'border-bakery-caramel bg-bakery-cream ring-1 ring-bakery-caramel' : 'border-gray-200'">
                  <input type="radio" v-model="form.shipping_method" value="Reguler" class="absolute top-4 right-4 text-bakery-caramel focus:ring-bakery-caramel">
                  <span class="font-bold text-sm text-gray-800 mb-1">Reguler</span>
                  <span class="text-xs text-gray-500 mb-2">Estimasi 2 - 3 Hari</span>
                  <span class="font-black text-bakery-caramel mt-auto">Rp 15.000</span>
                </label>

                <label class="relative flex flex-col p-4 border rounded-xl cursor-pointer hover:bg-gray-50 transition-all" :class="form.shipping_method === 'Hemat' ? 'border-bakery-caramel bg-bakery-cream ring-1 ring-bakery-caramel' : 'border-gray-200'">
                  <input type="radio" v-model="form.shipping_method" value="Hemat" class="absolute top-4 right-4 text-bakery-caramel focus:ring-bakery-caramel">
                  <span class="font-bold text-sm text-gray-800 mb-1">Hemat</span>
                  <span class="text-xs text-gray-500 mb-2">Estimasi 3 - 5 Hari</span>
                  <span class="font-black text-bakery-caramel mt-auto">Rp 10.000</span>
                </label>

                <label class="relative flex flex-col p-4 border rounded-xl cursor-pointer hover:bg-gray-50 transition-all" :class="form.shipping_method === 'Kargo' ? 'border-bakery-caramel bg-bakery-cream ring-1 ring-bakery-caramel' : 'border-gray-200'">
                  <input type="radio" v-model="form.shipping_method" value="Kargo" class="absolute top-4 right-4 text-bakery-caramel focus:ring-bakery-caramel">
                  <span class="font-bold text-sm text-gray-800 mb-1">Kargo</span>
                  <span class="text-xs text-gray-500 mb-2">Estimasi 5 - 7 Hari</span>
                  <span class="font-black text-bakery-caramel mt-auto">Rp 25.000</span>
                </label>
              </div>
            </div>

            <!-- STEP 3: METODE PEMBAYARAN -->
            <div>
              <div class="flex items-center gap-3 mb-5 border-b border-gray-100 pb-3">
                <span class="w-8 h-8 rounded-full bg-bakery-caramel text-white flex items-center justify-center font-bold text-sm shadow-sm">3</span>
                <h2 class="font-bold text-lg text-bakery-crust">Pilih Pembayaran</h2>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                <label class="relative flex flex-col p-4 border rounded-xl cursor-pointer hover:bg-gray-50 transition-all" :class="form.payment_method === 'Transfer Bank' ? 'border-bakery-caramel bg-bakery-cream ring-1 ring-bakery-caramel' : 'border-gray-200'">
                  <input type="radio" v-model="form.payment_method" value="Transfer Bank" class="absolute top-4 right-4 text-bakery-caramel focus:ring-bakery-caramel">
                  <span class="font-bold text-sm text-gray-800 mb-1">Transfer Bank</span>
                  <span class="text-xs text-gray-500">BCA, Mandiri, BNI</span>
                </label>

                <label class="relative flex flex-col p-4 border rounded-xl cursor-pointer hover:bg-gray-50 transition-all" :class="form.payment_method === 'E-Wallet' ? 'border-bakery-caramel bg-bakery-cream ring-1 ring-bakery-caramel' : 'border-gray-200'">
                  <input type="radio" v-model="form.payment_method" value="E-Wallet" class="absolute top-4 right-4 text-bakery-caramel focus:ring-bakery-caramel">
                  <span class="font-bold text-sm text-gray-800 mb-1">E-Wallet</span>
                  <span class="text-xs text-gray-500">GoPay, OVO, Dana</span>
                </label>

                <label class="relative flex flex-col p-4 border rounded-xl cursor-pointer hover:bg-gray-50 transition-all" :class="form.payment_method === 'COD' ? 'border-bakery-caramel bg-bakery-cream ring-1 ring-bakery-caramel' : 'border-gray-200'">
                  <input type="radio" v-model="form.payment_method" value="COD" class="absolute top-4 right-4 text-bakery-caramel focus:ring-bakery-caramel">
                  <span class="font-bold text-sm text-gray-800 mb-1">COD</span>
                  <span class="text-xs text-gray-500">Bayar di Tempat (Tunai)</span>
                </label>
              </div>
            </div>

            <!-- TOMBOL SUBMIT -->
            <div class="border-t border-gray-100 pt-6 mt-6">
              <button 
                type="submit" 
                :disabled="loading" 
                class="w-full flex justify-center items-center gap-2 bg-bakery-caramel text-white py-4 rounded-xl font-bold hover:bg-[#a86516] transition-all disabled:opacity-50 text-lg shadow-lg hover:shadow-xl hover:-translate-y-0.5"
              >
                <span v-if="loading">Memproses Pesanan...</span>
                <template v-else>
                  <span>Buat Pesanan Sekarang</span>
                  <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14 5l7 7m0 0l-7 7m7-7H3"></path></svg>
                </template>
              </button>
              <p class="text-center text-[11px] text-gray-400 mt-3">Dengan menekan tombol ini, Anda menyetujui Syarat & Ketentuan JA Bakery.</p>
            </div>
          </form>
        </div>

        <!-- KOLOM KANAN: RINGKASAN PESANAN -->
        <div class="w-full lg:w-1/3">
          <div class="bg-white p-6 rounded-3xl shadow-sm border border-bakery-wheat/50 sticky top-24">
            <h2 class="font-bold text-lg text-bakery-crust mb-4 border-b border-gray-100 pb-4">Ringkasan Pesanan</h2>
            
            <div class="space-y-4 mb-4 max-h-64 overflow-y-auto pr-2 custom-scrollbar">
              <div v-for="item in cartItems" :key="item.id" class="flex gap-3 items-center">
                <img :src="item.product?.image_url" class="w-12 h-12 rounded-lg object-cover" />
                <div class="flex-1">
                  <h3 class="text-xs font-bold text-gray-800 line-clamp-1">{{ item.product?.name }}</h3>
                  <p class="text-[11px] text-gray-500">{{ item.quantity }} x Rp {{ formatRupiah(item.product?.discount_price || item.product?.price) }}</p>
                </div>
                <span class="text-xs font-bold text-bakery-crust">Rp {{ formatRupiah((item.product?.discount_price || item.product?.price) * item.quantity) }}</span>
              </div>
            </div>
            
            <div class="border-t border-gray-100 pt-4 space-y-3 mb-4 text-sm">
              <div class="flex justify-between text-gray-600">
                <span>Total Harga Produk</span>
                <span class="font-semibold text-gray-800">Rp {{ formatRupiah(subtotal) }}</span>
              </div>
              <div class="flex justify-between text-gray-600">
                <span>Ongkos Kirim</span>
                <span class="font-semibold text-gray-800">Rp {{ formatRupiah(shippingCost) }}</span>
              </div>
            </div>
            
            <div class="flex justify-between border-t border-gray-100 pt-4 mb-2 items-center">
              <span class="font-bold text-gray-800">Total Bayar</span>
              <span class="font-black text-bakery-caramel text-2xl">Rp {{ formatRupiah(grandTotal) }}</span>
            </div>
          </div>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { toast } = useToast()
const { getHeaders, apiFetch } = useApi()

const { data: cartRes } = await useFetch('http://localhost:8080/api/cart', {
  headers: getHeaders()
})
const cartItems = computed(() => cartRes.value?.data || [])
const subtotal = computed(() => cartRes.value?.subtotal || 0)

const form = ref({
  customer_name: '',
  customer_phone: '',
  shipping_address: '',
  shipping_method: 'Reguler',
  payment_method: 'Transfer Bank',
  notes: ''
})
const loading = ref(false)
const formatRupiah = (angka: number) => new Intl.NumberFormat('id-ID').format(angka)

const shippingCost = computed(() => {
  if (form.value.shipping_method === 'Hemat') return 10000
  if (form.value.shipping_method === 'Kargo') return 25000
  return 15000
})

const grandTotal = computed(() => subtotal.value + shippingCost.value)

const processCheckout = async () => {
  loading.value = true
  try {
    await apiFetch('/checkout', { method: 'POST', body: form.value })
    toast.success('Pesanan Berhasil Dibuat!')
    navigateTo('/orders')
  } catch (e: any) {
    toast.error('Gagal: ' + JSON.stringify(e.data?.error || e.message))
  } finally {
    loading.value = false
  }
}
</script>