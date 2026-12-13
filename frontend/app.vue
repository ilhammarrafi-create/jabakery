<template>
  <div class="min-h-screen bg-bakery-cream text-bakery-crust font-sans">
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
    <ClientOnly>
      <AppToast />
    </ClientOnly>
  </div>
</template>