<template>
  <div class="relative w-full h-[300px] md:h-[400px] rounded-3xl overflow-hidden shadow-lg bg-[#4A3525]">
    <img src="https://images.unsplash.com/photo-1509440159596-0249088772ff?q=80&w=1200&auto=format&fit=crop" class="absolute inset-0 w-full h-full object-cover opacity-60" />
    <div class="absolute inset-0 flex flex-col justify-center px-8 md:px-16">
      <span class="bg-[#C87E1E] text-white text-xs font-bold px-3 py-1 rounded-full w-max mb-4">PROMO HARI INI</span>
      <h2 class="text-white font-serif text-3xl md:text-5xl font-bold leading-tight mb-4">Diskon 30%<br>Roti Spesial Pagi</h2>
      <p class="text-gray-200 text-sm md:text-base max-w-md mb-6">Nikmati roti hangat yang baru dipanggang setiap pagi dengan potongan harga spesial.</p>
      <NuxtLink to="/products" class="bg-white text-[#4A3525] px-6 py-2.5 rounded-full font-bold text-sm w-max hover:bg-gray-100 transition">Pesan Sekarang</NuxtLink>
    </div>
  </div>
</template>