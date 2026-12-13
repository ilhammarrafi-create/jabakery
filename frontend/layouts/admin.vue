<template>
  <div class="flex h-screen bg-bakery-cream font-sans text-bakery-crust overflow-hidden">
    <AdminSidebar />
    <div class="flex-1 flex flex-col overflow-hidden">
      <header class="bg-white border-b border-bakery-wheat/50 h-16 flex items-center justify-between px-8 shadow-sm z-10">
        <h2 class="text-lg font-bold text-bakery-crust">Panel Admin</h2>
        <div class="flex items-center gap-4">
          <span class="text-sm font-semibold text-gray-500">Halo, Admin</span>
          <div class="w-8 h-8 rounded-full bg-bakery-caramel text-white flex items-center justify-center font-bold">A</div>
        </div>
      </header>
      <main class="flex-1 overflow-x-hidden overflow-y-auto bg-bakery-cream p-6 md:p-8">
        <slot />
      </main>
    </div>
    <Toaster position="top-right" richColors />
  </div>
</template>

<script setup>
import { Toaster } from 'vue-sonner'
</script>