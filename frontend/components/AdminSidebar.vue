<template>
  <div class="w-64 bg-[#2B1F15] h-screen flex flex-col text-bakery-cream shadow-xl z-20 hidden md:flex flex-shrink-0">
    
    <!-- Logo Area (Tanpa background putih) -->
    <div class="h-32 flex items-center justify-center border-b border-white/10 px-6 flex-shrink-0">
      <NuxtLink to="/" class="w-full flex justify-center hover:scale-105 transition-transform duration-300">
        <img 
          src="~/assets/img/ja-bakery.png" 
          alt="JA Bakery Logo" 
          class="h-20 md:h-24 w-auto max-w-full object-contain drop-shadow-md"
        />
      </NuxtLink>
    </div>

    <!-- Menu Navigasi -->
    <nav class="flex-1 overflow-y-auto py-6 px-4 space-y-2 flex flex-col">
      <p class="px-4 text-[10px] font-bold text-gray-400 uppercase tracking-wider mb-2">Menu Utama</p>
      
      <NuxtLink to="/admin" exact-active-class="bg-bakery-caramel text-white shadow-md" class="flex items-center gap-3 px-4 py-3 rounded-xl hover:bg-white/5 hover:text-white transition-colors font-medium text-sm">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"></path></svg>
        Dashboard
      </NuxtLink>

      <NuxtLink to="/admin/product" active-class="bg-bakery-caramel text-white shadow-md" class="flex items-center gap-3 px-4 py-3 rounded-xl hover:bg-white/5 hover:text-white transition-colors font-medium text-sm">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"></path></svg>
        Produk Roti
      </NuxtLink>

      <NuxtLink to="/admin/kategori" active-class="bg-bakery-caramel text-white shadow-md" class="flex items-center gap-3 px-4 py-3 rounded-xl hover:bg-white/5 hover:text-white transition-colors font-medium text-sm">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"></path></svg>
        Kategori
      </NuxtLink>

      <p class="px-4 text-[10px] font-bold text-gray-400 uppercase tracking-wider mt-6 mb-2">Transaksi</p>

      <NuxtLink to="/admin/transaksi" active-class="bg-bakery-caramel text-white shadow-md" class="flex items-center gap-3 px-4 py-3 rounded-xl hover:bg-white/5 hover:text-white transition-colors font-medium text-sm">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 3h2l.4 2M7 13h10l4-8H5.4M7 13L5.4 5M7 13l-2.293 2.293c-.63.63-.184 1.707.707 1.707H17m0 0a2 2 0 100 4 2 2 0 000-4zm-8 2a2 2 0 11-4 0 2 2 0 014 0z"></path></svg>
        Pesanan
      </NuxtLink>

      <NuxtLink to="/admin/user" active-class="bg-bakery-caramel text-white shadow-md" class="flex items-center gap-3 px-4 py-3 rounded-xl hover:bg-white/5 hover:text-white transition-colors font-medium text-sm">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z"></path></svg>
        Pengguna
      </NuxtLink>

      <p class="px-4 text-[10px] font-bold text-gray-400 uppercase tracking-wider mt-6 mb-2">Konten</p>

      <NuxtLink to="/admin/slides" active-class="bg-bakery-caramel text-white shadow-md" class="flex items-center gap-3 px-4 py-3 rounded-xl hover:bg-white/5 hover:text-white transition-colors font-medium text-sm">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
        Banner Slide
      </NuxtLink>
    </nav>

    <div class="p-4 border-t border-white/10 flex-shrink-0 bg-[#2B1F15]">
      <NuxtLink to="/" class="flex items-center justify-center gap-2 w-full bg-white/10 hover:bg-white/20 text-white py-3 rounded-lg text-xs font-bold transition">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18"></path></svg>
        Kembali ke Toko
      </NuxtLink>
    </div>
  </div>
</template>