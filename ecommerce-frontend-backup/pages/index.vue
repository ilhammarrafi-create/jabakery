<template>
  <div class="min-h-screen bg-[#f4f5f8] flex flex-col justify-between">
    <!-- Dukamarket Header -->
    <TheHeader />

    <main class="flex-1 pb-16 space-y-8">
      <!-- 1. Hero Slider + Value Props + 3 Promo Banners -->
      <SlideCarousel :slides="slides" />

      <!-- 2. Categories Section -->
      <CategoryGrid :categories="categories" />

      <!-- 3. Top Deals Of The Day (Flash Deals with Countdown) -->
      <FlashSaleSection :products="flashSaleProducts" />

      <!-- 4. Two Mid-page Wide Promo Banners (Image 2 style) -->
      <div class="w-full px-4 sm:px-6 lg:px-10">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
          <!-- Left Banner -->
          <div
            @click="navigateTo('/products?category_id=1')"
            class="bg-gradient-to-r from-gray-900 to-gray-800 rounded-lg p-7 text-white flex items-center justify-between cursor-pointer hover:shadow-lg transition group relative overflow-hidden"
          >
            <div class="z-10 max-w-xs space-y-2">
              <span class="text-[10px] font-bold text-[#fcbe00] uppercase tracking-wider block">Special Edition</span>
              <h3 class="text-xl font-extrabold group-hover:text-[#fcbe00] transition leading-tight">
                Workstation & Ultrabooks
              </h3>
              <p class="text-xs text-gray-300">Blazing speed for computing and creation.</p>
              <span class="inline-block pt-2 text-xs font-bold text-[#fcbe00] underline">Shop Collection &rarr;</span>
            </div>
            <div class="w-36 h-28 flex-shrink-0">
              <img
                src="https://images.unsplash.com/photo-1517336714731-489689fd1ca8?w=400&auto=format&fit=crop&q=80"
                alt="Ultrabook"
                class="w-full h-full object-contain group-hover:scale-105 transition duration-300"
              />
            </div>
          </div>

          <!-- Right Banner -->
          <div
            @click="navigateTo('/products?category_id=2')"
            class="bg-gradient-to-r from-[#991b1b] to-[#dc2626] rounded-lg p-7 text-white flex items-center justify-between cursor-pointer hover:shadow-lg transition group relative overflow-hidden"
          >
            <div class="z-10 max-w-xs space-y-2">
              <span class="text-[10px] font-bold text-[#fcbe00] uppercase tracking-wider block">Trending Now</span>
              <h3 class="text-xl font-extrabold group-hover:text-[#fcbe00] transition leading-tight">
                Flagship Smart Devices
              </h3>
              <p class="text-xs text-red-100">Crystal display and all-day battery life.</p>
              <span class="inline-block pt-2 text-xs font-bold text-[#fcbe00] underline">Explore Deals &rarr;</span>
            </div>
            <div class="w-36 h-28 flex-shrink-0">
              <img
                src="https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?w=400&auto=format&fit=crop&q=80"
                alt="Smartphone"
                class="w-full h-full object-contain group-hover:scale-105 transition duration-300"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 5. Top Selling Products with Category Filter Tabs -->
      <section class="w-full px-4 sm:px-6 lg:px-10">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between pb-4 mb-5 border-b border-gray-200 gap-3">
            <div class="flex items-center gap-3">
              <div class="w-2.5 h-6 bg-[#233a95] rounded-full"></div>
              <h2 class="text-lg font-extrabold text-gray-900 tracking-tight uppercase">
                Top Selling Products
              </h2>
            </div>

            <!-- Category Tabs -->
            <div class="flex items-center gap-2 overflow-x-auto text-xs font-semibold">
              <button
                @click="activeCategoryTab = null"
                :class="[
                  'px-3 py-1.5 rounded transition whitespace-nowrap',
                  activeCategoryTab === null ? 'bg-[#233a95] text-white' : 'text-gray-600 hover:text-gray-900 bg-gray-100'
                ]"
              >
                All Departments
              </button>
              <button
                v-for="cat in categories.slice(0, 5)"
                :key="cat.id"
                @click="activeCategoryTab = cat.id"
                :class="[
                  'px-3 py-1.5 rounded transition whitespace-nowrap',
                  activeCategoryTab === cat.id ? 'bg-[#233a95] text-white' : 'text-gray-600 hover:text-gray-900 bg-gray-100'
                ]"
              >
                {{ cat.name }}
              </button>
            </div>
          </div>

          <!-- Product Grid -->
          <div v-if="filteredTopSelling.length > 0" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4">
            <ProductCard
              v-for="product in filteredTopSelling.slice(0, 6)"
              :key="product.id"
              :product="product"
            />
          </div>
          <div v-else class="text-center py-10 text-gray-400 text-xs">
            No products found in this department.
          </div>
        </div>
      </section>

      <!-- 6. Top Featured Products (Asymmetric Section: 1 Big Featured Card + 4 Grid Cards) -->
      <section class="w-full px-4 sm:px-6 lg:px-10" v-if="products.length > 0">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <div class="flex items-center justify-between pb-4 mb-5 border-b border-gray-200">
            <div class="flex items-center gap-3">
              <div class="w-2.5 h-6 bg-[#fcbe00] rounded-full"></div>
              <h2 class="text-lg font-extrabold text-gray-900 tracking-tight uppercase">
                Top Featured Products
              </h2>
            </div>
            <NuxtLink to="/products" class="text-xs text-[#233a95] hover:underline font-bold">
              View All &rarr;
            </NuxtLink>
          </div>

          <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
            <!-- Big Featured Product Card (Left Column) -->
            <div
              v-if="featuredHeroProduct"
              @click="navigateTo(`/products/${featuredHeroProduct.id}`)"
              class="lg:col-span-4 border border-gray-200 rounded-lg p-6 flex flex-col justify-between hover:border-[#233a95] hover:shadow-md transition cursor-pointer group bg-gradient-to-b from-white to-gray-50"
            >
              <div>
                <span class="bg-[#00a651] text-white text-[10px] font-bold px-2 py-0.5 rounded-sm uppercase tracking-wider">
                  Featured Product
                </span>
                <div class="w-full aspect-[4/3] bg-white rounded my-4 overflow-hidden flex items-center justify-center p-4">
                  <img
                    :src="featuredHeroProduct.image_url"
                    :alt="featuredHeroProduct.name"
                    class="w-full h-full object-contain group-hover:scale-105 transition duration-300"
                    loading="lazy"
                  />
                </div>
                <div class="text-[10px] uppercase font-bold text-gray-400 tracking-wider">
                  {{ featuredHeroProduct.category?.name || 'Department' }}
                </div>
                <h3 class="text-base font-bold text-gray-900 group-hover:text-[#233a95] transition line-clamp-2 mt-1">
                  {{ featuredHeroProduct.name }}
                </h3>
                <p class="text-xs text-gray-500 mt-2 line-clamp-2">
                  {{ featuredHeroProduct.description || 'Premium build quality with high performance specification, crafted for seamless user experience.' }}
                </p>
              </div>

              <div class="mt-4 pt-4 border-t border-gray-200 flex items-center justify-between">
                <div>
                  <span class="text-base font-extrabold text-gray-900">
                    {{ formatRupiah(featuredHeroProduct.discount_price > 0 ? featuredHeroProduct.discount_price : featuredHeroProduct.price) }}
                  </span>
                  <span
                    v-if="featuredHeroProduct.discount_price > 0"
                    class="block text-xs text-gray-400 line-through"
                  >
                    {{ formatRupiah(featuredHeroProduct.price) }}
                  </span>
                </div>
                <button
                  @click.stop="quickAddFeatured"
                  class="bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 font-bold px-5 py-2.5 rounded-sm text-xs uppercase tracking-wider transition shadow-sm"
                >
                  ADD TO CART
                </button>
              </div>
            </div>

            <!-- Right 4 Grid Products -->
            <div class="lg:col-span-8 grid grid-cols-2 sm:grid-cols-4 gap-4">
              <ProductCard
                v-for="product in products.slice(1, 5)"
                :key="product.id"
                :product="product"
              />
            </div>
          </div>
        </div>
      </section>

      <!-- 7. Category Promo Trio (Red, Green, Blue Cards from Image 2) -->
      <section class="w-full px-4 sm:px-6 lg:px-10">
        <div class="grid grid-cols-1 md:grid-cols-3 gap-5">
          <!-- Card 1 (Red) -->
          <div
            @click="navigateTo('/products?category_id=1')"
            class="bg-[#b91c1c] text-white rounded-lg p-6 flex items-center justify-between cursor-pointer hover:shadow-lg transition group"
          >
            <div>
              <span class="bg-[#fcbe00] text-gray-950 text-[9px] font-black uppercase px-2 py-0.5 rounded-sm">Hot Deal</span>
              <h4 class="text-lg font-black mt-2 leading-tight">Sale 30% Off</h4>
              <p class="text-xs text-red-100 mt-1">Top Controller & Gear</p>
              <span class="inline-block mt-3 text-xs font-bold underline">Shop Now &rarr;</span>
            </div>
            <div class="w-24 h-24">
              <img
                src="https://images.unsplash.com/photo-1600080972464-8e5f35f63d08?w=300"
                alt="Game Controller"
                class="w-full h-full object-contain group-hover:scale-110 transition duration-300"
              />
            </div>
          </div>

          <!-- Card 2 (Green) -->
          <div
            @click="navigateTo('/products?category_id=2')"
            class="bg-[#15803d] text-white rounded-lg p-6 flex items-center justify-between cursor-pointer hover:shadow-lg transition group"
          >
            <div>
              <span class="bg-white text-green-800 text-[9px] font-black uppercase px-2 py-0.5 rounded-sm">Bestseller</span>
              <h4 class="text-lg font-black mt-2 leading-tight">Echo Dot & Audio</h4>
              <p class="text-xs text-green-100 mt-1">Starting from Rp 450.000</p>
              <span class="inline-block mt-3 text-xs font-bold underline">Discover &rarr;</span>
            </div>
            <div class="w-24 h-24">
              <img
                src="https://images.unsplash.com/photo-1543512214-318c7553f230?w=300"
                alt="Smart Speaker"
                class="w-full h-full object-contain group-hover:scale-110 transition duration-300"
              />
            </div>
          </div>

          <!-- Card 3 (Sky Blue) -->
          <div
            @click="navigateTo('/products?category_id=1')"
            class="bg-[#0284c7] text-white rounded-lg p-6 flex items-center justify-between cursor-pointer hover:shadow-lg transition group"
          >
            <div>
              <span class="bg-[#fcbe00] text-gray-950 text-[9px] font-black uppercase px-2 py-0.5 rounded-sm">Super Edition</span>
              <h4 class="text-lg font-black mt-2 leading-tight">Retro Instant Cameras</h4>
              <p class="text-xs text-sky-100 mt-1">Choice Of The Year</p>
              <span class="inline-block mt-3 text-xs font-bold underline">View All &rarr;</span>
            </div>
            <div class="w-24 h-24">
              <img
                src="https://images.unsplash.com/photo-1526170375885-4d8ecf77b99f?w=300"
                alt="Camera"
                class="w-full h-full object-contain group-hover:scale-110 transition duration-300"
              />
            </div>
          </div>
        </div>
      </section>

      <!-- 8. Recommended For You Grid -->
      <section class="w-full px-4 sm:px-6 lg:px-10">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <div class="flex items-center justify-between pb-4 mb-5 border-b border-gray-200">
            <div class="flex items-center gap-3">
              <div class="w-2.5 h-6 bg-[#233a95] rounded-full"></div>
              <h2 class="text-lg font-extrabold text-gray-900 tracking-tight uppercase">
                Recommended For You
              </h2>
            </div>
            <NuxtLink to="/products" class="text-xs text-[#233a95] hover:underline font-bold">
              Explore All Catalog &rarr;
            </NuxtLink>
          </div>

          <div v-if="products.length > 0" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 xl:grid-cols-7 2xl:grid-cols-8 gap-4">
            <ProductCard
              v-for="product in products"
              :key="product.id"
              :product="product"
            />
          </div>

          <!-- Tombol Muat Lebih Banyak -->
          <div class="text-center mt-8">
            <NuxtLink
              to="/products"
              class="inline-block bg-white hover:bg-gray-50 text-[#233a95] border-2 border-[#233a95] font-bold text-xs uppercase tracking-wider px-8 py-3 rounded transition shadow-sm"
            >
              Load More Products
            </NuxtLink>
          </div>
        </div>
      </section>

      <!-- 9. Brand Partners Logos (Image 2 style) -->
      <section class="w-full px-4 sm:px-6 lg:px-10">
        <div class="bg-white rounded-lg border border-gray-200 p-6 shadow-sm flex flex-wrap items-center justify-between gap-6 opacity-70 grayscale hover:grayscale-0 transition">
          <span class="text-sm font-extrabold tracking-widest text-emerald-700">LEADGREEN</span>
          <span class="text-sm font-extrabold tracking-widest text-blue-800">IOVIA</span>
          <span class="text-sm font-extrabold tracking-widest text-sky-600">IMPACT</span>
          <span class="text-sm font-extrabold tracking-widest text-amber-600">CREATIVE</span>
          <span class="text-sm font-extrabold tracking-widest text-orange-600">CARRENTALS</span>
          <span class="text-sm font-extrabold tracking-widest text-rose-700">CARVOODOO</span>
        </div>
      </section>
    </main>

    <!-- Dukamarket Footer -->
    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useApi } from '~/composables/useApi'
import { useFormat } from '~/composables/useFormat'
import { useCartStore } from '~/stores/cart'
import { useAuthStore } from '~/stores/auth'
import { useToast } from '~/composables/useToast'
import type { ProductItem } from '~/components/ProductCard.vue'
import type { CategoryItem } from '~/components/CategoryGrid.vue'
import type { SlideItem } from '~/components/SlideCarousel.vue'

const api = useApi()
const { formatRupiah } = useFormat()
const cartStore = useCartStore()
const authStore = useAuthStore()
const { showToast } = useToast()

const products = ref<ProductItem[]>([])
const flashSaleProducts = ref<ProductItem[]>([])
const categories = ref<CategoryItem[]>([])
const slides = ref<SlideItem[]>([])
const activeCategoryTab = ref<number | null>(null)

// Fallback slides matching modern tech store
const fallbackSlides: SlideItem[] = [
  {
    id: 1,
    title: 'Sale 30% Off Future Football Boots & Sport Gear',
    image_url: 'https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=600&auto=format&fit=crop&q=80',
    link_url: '/products',
    order_num: 1
  },
  {
    id: 2,
    title: 'Next Generation 4K Pro Audio & Studio Headphones',
    image_url: 'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=600&auto=format&fit=crop&q=80',
    link_url: '/products',
    order_num: 2
  },
  {
    id: 3,
    title: 'Smartwatches With AMOLED Display & Fitness Sensor',
    image_url: 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=600&auto=format&fit=crop&q=80',
    link_url: '/products',
    order_num: 3
  }
]

onMounted(async () => {
  try {
    const [prodRes, flashRes, catRes, slideRes]: any = await Promise.all([
      api.get('/products?limit=18'),
      api.get('/products?flash_sale=true&limit=8'),
      api.get('/categories'),
      api.get('/slides')
    ])

    if (prodRes && prodRes.data) products.value = prodRes.data
    if (flashRes && flashRes.data) flashSaleProducts.value = flashRes.data
    if (catRes && catRes.data) categories.value = catRes.data
    if (slideRes && slideRes.data && slideRes.data.length > 0) {
      slides.value = slideRes.data
    } else {
      slides.value = fallbackSlides
    }
  } catch (err) {
    console.error('Error fetching homepage data', err)
    slides.value = fallbackSlides
  }
})

const filteredTopSelling = computed(() => {
  if (activeCategoryTab.value === null) {
    return products.value
  }
  return products.value.filter(p => p.category_id === activeCategoryTab.value)
})

const featuredHeroProduct = computed(() => {
  return products.value[0] || null
})

const quickAddFeatured = async () => {
  if (!featuredHeroProduct.value) return
  if (!authStore.isAuthenticated) {
    showToast('Please sign in to add products to your cart', 'warning')
    navigateTo('/login')
    return
  }

  const success = await cartStore.addToCart(featuredHeroProduct.value.id, 1)
  if (success) {
    showToast(`${featuredHeroProduct.value.name} added to cart!`, 'success')
  }
}
</script>
