export default defineNuxtConfig({
  css: ['vue-sonner/style.css'],
  modules: [
    '@nuxtjs/tailwindcss',
    '@pinia/nuxt'
  ],
  app: {
    head: {
      title: 'JA Bakery - Freshly Baked Every Day',
      meta: [
        { name: 'description', content: 'Nikmati kehangatan roti artisan yang dibuat fresh setiap pagi.' }
      ],
      link: [
        { rel: 'icon', type: 'image/png', href: '/favicon.png' },
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' },
        { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=Inter:wght@300;400;600&family=Playfair+Display:wght@400;700&display=swap' }
      ]
    }
  }
})