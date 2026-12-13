<template>
  <!-- h-screen akan benar-benar pas 100% layar karena Header/Footer dimatikan -->
  <div class="h-screen w-full flex bg-white font-sans text-bakery-crust overflow-hidden">
    
    <!-- ================= SISI KIRI: FORM LOGIN ================= -->
    <div class="w-full lg:w-1/2 h-full flex flex-col justify-center items-center p-6 sm:p-10 md:p-14 lg:p-20 xl:p-24 relative overflow-y-auto bg-bakery-cream">
      
      <!-- Tombol Kembali untuk Mobile & Tablet -->
      <NuxtLink to="/" class="lg:hidden absolute top-6 left-6 text-gray-500 hover:text-bakery-caramel flex items-center gap-2 text-sm font-semibold transition-colors">
        &larr; Kembali ke Beranda
      </NuxtLink>

      <!-- Container Form -->
      <div class="w-full max-w-md lg:max-w-lg mt-8 lg:mt-0">
        
        <!-- LOGO JA BAKERY -->
        <div class="mb-8 md:mb-10 flex justify-center lg:justify-start">
          <img 
            src="~/assets/img/ja-bakery.png" 
            alt="Logo JA Bakery" 
            class="h-16 sm:h-20 md:h-24 w-auto object-contain"
          />
        </div>

        <h1 class="text-2xl md:text-3xl font-serif font-bold text-gray-900 mb-2 text-center lg:text-left">Selamat Datang Kembali</h1>
        <p class="text-sm text-gray-500 mb-8 text-center lg:text-left">Masukkan email dan kata sandi untuk mengakses akun Anda</p>

        <!-- Pesan Error -->
        <div v-if="errorMessage" class="mb-6 p-3 bg-red-50 text-red-600 border border-red-100 rounded-lg text-xs">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleLogin" class="space-y-5">
          <!-- Input Email -->
          <div>
            <label class="block text-xs font-bold text-gray-700 mb-1.5">Email</label>
            <input
              v-model="email"
              type="email"
              required
              placeholder="Masukkan email Anda"
              class="w-full px-4 py-3 rounded-lg border border-gray-200 focus:outline-none focus:border-bakery-caramel focus:ring-1 focus:ring-bakery-caramel text-sm transition-colors"
            />
          </div>

          <!-- Input Password -->
          <div>
            <label class="block text-xs font-bold text-gray-700 mb-1.5">Kata Sandi</label>
            <input
              v-model="password"
              type="password"
              required
              placeholder="Masukkan kata sandi Anda"
              class="w-full px-4 py-3 rounded-lg border border-gray-200 focus:outline-none focus:border-bakery-caramel focus:ring-1 focus:ring-bakery-caramel text-sm transition-colors"
            />
          </div>

          <!-- Ingat Saya & Lupa Sandi -->
          <div class="flex items-center justify-between text-xs pt-1">
            <label class="flex items-center gap-2 cursor-pointer">
              <input type="checkbox" class="rounded border-gray-300 text-bakery-caramel focus:ring-bakery-caramel">
              <span class="text-gray-600 font-medium">Ingat saya</span>
            </label>
            <a href="#" class="font-bold text-gray-800 hover:text-bakery-caramel transition-colors">Lupa Kata Sandi?</a>
          </div>

          <!-- Tombol Masuk -->
          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-bakery-caramel hover:bg-[#a86516] text-white py-3.5 rounded-lg font-bold text-sm shadow-md transition disabled:opacity-50 mt-4"
          >
            <span v-if="loading">Memproses...</span>
            <span v-else>Masuk</span>
          </button>
        </form>

        <!-- Link Daftar (Jarak dirapatkan) -->
        <p class="mt-6 text-center text-xs text-gray-500">
          Belum punya akun? 
          <NuxtLink to="/register" class="font-bold text-bakery-caramel hover:underline">Daftar sekarang</NuxtLink>
        </p>
      </div>
    </div>

    <!-- ================= SISI KANAN: GAMBAR FULL (Hanya Desktop) ================= -->
    <div class="hidden lg:block lg:w-1/2 h-full relative bg-gray-900">
      <img 
        src="https://images.unsplash.com/photo-1555507036-ab1f4038808a?q=80&w=1500&auto=format&fit=crop" 
        alt="Croissant Cokelat Almond" 
        class="absolute inset-0 w-full h-full object-cover opacity-90"
      />
      
      <!-- Gradient Overlay -->
      <div class="absolute inset-0 bg-gradient-to-t from-black/80 via-black/30 to-transparent"></div>

      <!-- Tag di Kiri Atas -->
      <div class="absolute top-0 left-0 bg-white text-bakery-crust px-8 py-4 rounded-br-3xl font-bold tracking-[0.2em] text-xs shadow-sm">
        SAPAAN PAGI
      </div>

      <!-- Konten Teks Overlay -->
      <div class="absolute bottom-12 left-12 right-12 text-white">
        <h2 class="font-serif text-4xl xl:text-5xl font-bold leading-tight mb-4">
          Coba Croissant Cokelat<br/>Almond Baru Kami!
        </h2>
        <p class="text-sm xl:text-base text-gray-200 leading-relaxed mb-10 max-w-lg">
          Nikmati perpaduan sempurna antara cokelat kaya dan almond panggang, dibalut dalam croissant mentega kami yang renyah. Camilan yang tak akan Anda lupakan!
        </p>
        
        <div class="flex items-center justify-between">
          <!-- Pagination Dots -->
          <div class="flex gap-2">
            <div class="w-8 h-1 bg-white rounded-full"></div>
            <div class="w-2 h-1 bg-white/40 rounded-full"></div>
            <div class="w-2 h-1 bg-white/40 rounded-full"></div>
          </div>
          
          <!-- Tombol Kembali -->
          <NuxtLink to="/" class="bg-white/20 hover:bg-white/30 backdrop-blur-md text-white px-6 py-3 rounded-full text-sm font-semibold transition flex items-center gap-2">
            Kembali ke Beranda &rarr;
          </NuxtLink>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

// Mematikan layout default (Header & Footer) khusus untuk halaman login ini
definePageMeta({
  layout: false
})

const authStore = useAuthStore()

const email = ref('')
const password = ref('')
const loading = ref(false)
const errorMessage = ref('')

const handleLogin = async () => {
  loading.value = true
  errorMessage.value = ''

  const res = await authStore.login({
    email: email.value,
    password: password.value
  })

  loading.value = false

  if (res.success) {
    if (res.user?.role === 'admin') {
      navigateTo('/admin')
    } else {
      navigateTo('/')
    }
  } else {
    errorMessage.value = res.message
  }
}
</script>