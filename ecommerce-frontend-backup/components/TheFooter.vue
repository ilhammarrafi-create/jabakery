<template>
  <footer class="mt-16">
    <!-- 1. Pre-Footer: Social, Newsletter, App Download -->
    <div class="bg-[#2a2e39] text-white py-10 border-b border-gray-700">
      <div class="w-full px-4 sm:px-6 lg:px-10 grid grid-cols-1 md:grid-cols-12 gap-8 items-center">
        <!-- Follow Us -->
        <div class="md:col-span-3">
          <h4 class="font-bold text-sm uppercase tracking-wider mb-1.5 text-white">Follow Us</h4>
          <p class="text-xs text-gray-400 mb-3">We make consolidating, marketing and tracking your social media website easy.</p>
          <div class="flex items-center space-x-2">
            <a href="https://facebook.com" target="_blank" rel="noopener noreferrer" class="w-8 h-8 rounded bg-[#3b5998] flex items-center justify-center hover:opacity-90 transition" title="Facebook">
              <svg class="w-4 h-4 fill-white" viewBox="0 0 24 24"><path d="M24 12.073c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.99 4.388 10.954 10.125 11.854v-8.385H7.078v-3.47h3.047V9.43c0-3.007 1.792-4.669 4.533-4.669 1.312 0 2.686.235 2.686.235v2.953H15.83c-1.491 0-1.956.925-1.956 1.874v2.25h3.328l-.532 3.47h-2.796v8.385C19.612 23.027 24 18.062 24 12.073z"/></svg>
            </a>
            <a href="https://twitter.com" target="_blank" rel="noopener noreferrer" class="w-8 h-8 rounded bg-[#1da1f2] flex items-center justify-center hover:opacity-90 transition" title="Twitter">
              <svg class="w-4 h-4 fill-white" viewBox="0 0 24 24"><path d="M23.953 4.57a10 10 0 01-2.825.775 4.958 4.958 0 002.163-2.723c-.951.555-2.005.959-3.127 1.184a4.92 4.92 0 00-8.384 4.482C7.69 8.095 4.067 6.13 1.64 3.162a4.822 4.822 0 00-.666 2.475c0 1.71.87 3.213 2.188 4.096a4.904 4.904 0 01-2.228-.616v.06a4.923 4.923 0 003.946 4.827 4.996 4.996 0 01-2.212.085 4.936 4.936 0 004.604 3.417 9.867 9.867 0 01-6.102 2.105c-.39 0-.779-.023-1.17-.067a13.995 13.995 0 007.557 2.209c9.053 0 13.998-7.496 13.998-13.985 0-.21 0-.42-.015-.63A9.936 9.936 0 0024 4.59z"/></svg>
            </a>
            <a href="https://youtube.com" target="_blank" rel="noopener noreferrer" class="w-8 h-8 rounded bg-[#cd201f] flex items-center justify-center hover:opacity-90 transition" title="YouTube">
              <svg class="w-4 h-4 fill-white" viewBox="0 0 24 24"><path d="M23.498 6.186a3.016 3.016 0 0 0-2.122-2.136C19.505 3.545 12 3.545 12 3.545s-7.505 0-9.377.505A3.017 3.017 0 0 0 .502 6.186C0 8.07 0 12 0 12s0 3.93.502 5.814a3.016 3.016 0 0 0 2.122 2.136c1.871.505 9.376.505 9.376.505s7.505 0 9.377-.505a3.015 3.015 0 0 0 2.122-2.136C24 15.93 24 12 24 12s0-3.93-.502-5.814zM9.545 15.568V8.432L15.818 12l-6.273 3.568z"/></svg>
            </a>
            <a href="https://linkedin.com" target="_blank" rel="noopener noreferrer" class="w-8 h-8 rounded bg-[#0077b5] flex items-center justify-center hover:opacity-90 transition" title="LinkedIn">
              <svg class="w-4 h-4 fill-white" viewBox="0 0 24 24"><path d="M19 0h-14c-2.761 0-5 2.239-5 5v14c0 2.761 2.239 5 5 5h14c2.762 0 5-2.239 5-5v-14c0-2.761-2.238-5-5-5zm-11 19h-3v-11h3v11zm-1.5-12.268c-.966 0-1.75-.79-1.75-1.764s.784-1.764 1.75-1.764 1.75.79 1.75 1.764-.783 1.764-1.75 1.764zm13.5 12.268h-3v-5.604c0-3.368-4-3.113-4 0v5.604h-3v-11h3v1.765c1.396-2.586 7-2.777 7 2.476v6.759z"/></svg>
            </a>
          </div>
        </div>

        <!-- Newsletter -->
        <div class="md:col-span-5">
          <h4 class="font-bold text-sm uppercase tracking-wider mb-1.5 text-white">Sign Up To Newsletter</h4>
          <p class="text-xs text-gray-400 mb-3">Join 60.000+ subscribers and get a new discount coupon on every Saturday.</p>
          <form @submit.prevent="handleSubscribe" class="flex items-center">
            <input
              v-model="newsletterEmail"
              type="email"
              placeholder="Enter your email here..."
              required
              class="flex-1 px-4 py-2.5 text-xs text-gray-800 rounded-l focus:outline-none bg-white placeholder-gray-400"
            />
            <button
              type="submit"
              class="bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 font-bold px-5 py-2.5 text-xs uppercase tracking-wider rounded-r transition"
            >
              SUBSCRIBE
            </button>
          </form>
        </div>

        <!-- Download App -->
        <div class="md:col-span-4">
          <h4 class="font-bold text-sm uppercase tracking-wider mb-1.5 text-white">Download App</h4>
          <p class="text-xs text-gray-400 mb-3">DukaMarket App is now available on App Store & Google Play. Get it now.</p>
          <div class="flex items-center gap-3">
            <a href="#" class="flex items-center gap-2 bg-[#1f2229] border border-gray-600 hover:border-gray-400 px-3 py-1.5 rounded transition text-left">
              <svg class="w-5 h-5 fill-white" viewBox="0 0 24 24"><path d="M18.71 19.5c-.83 1.24-1.71 2.45-3.05 2.47-1.34.03-1.77-.79-3.29-.79-1.53 0-2 .77-3.27.82-1.31.05-2.3-1.32-3.14-2.53C4.25 17 2.94 12.45 4.7 9.39c.87-1.52 2.43-2.48 4.12-2.51 1.28-.02 2.5.87 3.29.87.78 0 2.26-1.07 3.81-.91.65.03 2.47.26 3.64 1.98-.09.06-2.17 1.28-2.15 3.81.03 3.02 2.65 4.03 2.68 4.04-.03.07-.42 1.44-1.38 2.83M15.97 6.74c.6-.74 1.04-1.77.93-2.74-.9.04-1.99.6-2.63 1.34-.57.65-1.07 1.7-1.01 2.7.99.08 2.05-.51 2.71-1.3"/></svg>
              <div>
                <span class="block text-[8px] text-gray-400 uppercase leading-none">Download on the</span>
                <span class="block text-xs font-bold text-white leading-tight">App Store</span>
              </div>
            </a>

            <a href="#" class="flex items-center gap-2 bg-[#1f2229] border border-gray-600 hover:border-gray-400 px-3 py-1.5 rounded transition text-left">
              <svg class="w-5 h-5 fill-white" viewBox="0 0 24 24"><path d="M3.609 1.814L13.793 12 3.61 22.186c-.36-.35-.61-.88-.61-1.54V3.354c0-.66.25-1.19.61-1.54zm11.24 9.13l2.42 2.42-12.83 7.42 10.41-9.84zm0 2.112l-10.41-9.84 12.83 7.42-2.42 2.42zm1.61-1.056l3.86 2.23c.92.53.92 1.41 0 1.94l-3.86 2.23-2.14-2.14 2.14-2.26z"/></svg>
              <div>
                <span class="block text-[8px] text-gray-400 uppercase leading-none">Get it on</span>
                <span class="block text-xs font-bold text-white leading-tight">Google Play</span>
              </div>
            </a>
          </div>
        </div>
      </div>
    </div>

    <!-- 2. Main 5-Column Mega Footer -->
    <div class="bg-[#212529] text-gray-400 text-xs py-14">
      <div class="w-full px-4 sm:px-6 lg:px-10 grid grid-cols-2 md:grid-cols-5 gap-8">
        <!-- Col 1: Customer Care -->
        <div>
          <h4 class="font-bold text-white uppercase text-xs tracking-wider mb-4 border-b border-gray-700 pb-2">Customer Care</h4>
          <ul class="space-y-2.5">
            <li><NuxtLink to="/" class="hover:text-white transition">New Customers</NuxtLink></li>
            <li><NuxtLink to="/login" class="hover:text-white transition">How to use Account</NuxtLink></li>
            <li><NuxtLink to="/products" class="hover:text-white transition">Placing an Order</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Payment Methods</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Delivery & Dispatch</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Problems with Order</NuxtLink></li>
          </ul>
        </div>

        <!-- Col 2: Customer Service -->
        <div>
          <h4 class="font-bold text-white uppercase text-xs tracking-wider mb-4 border-b border-gray-700 pb-2">Customer Service</h4>
          <ul class="space-y-2.5">
            <li><NuxtLink to="/" class="hover:text-white transition">Help Center</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Contact Us</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Report Abuse</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Submit a Dispute</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Policies & Rules</NuxtLink></li>
          </ul>
        </div>

        <!-- Col 3: My Account -->
        <div>
          <h4 class="font-bold text-white uppercase text-xs tracking-wider mb-4 border-b border-gray-700 pb-2">My Account</h4>
          <ul class="space-y-2.5">
            <li><NuxtLink to="/" class="hover:text-white transition">Product Support</NuxtLink></li>
            <li><NuxtLink to="/checkout" class="hover:text-white transition">Checkout</NuxtLink></li>
            <li><NuxtLink to="/cart" class="hover:text-white transition">Shopping Cart</NuxtLink></li>
            <li><NuxtLink to="/wishlist" class="hover:text-white transition">Wishlist</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Terms & Conditions</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">Redeem Voucher</NuxtLink></li>
          </ul>
        </div>

        <!-- Col 4: Quick Links -->
        <div>
          <h4 class="font-bold text-white uppercase text-xs tracking-wider mb-4 border-b border-gray-700 pb-2">Quick Links</h4>
          <ul class="space-y-2.5">
            <li><NuxtLink to="/" class="hover:text-white transition">Store Location</NuxtLink></li>
            <li><NuxtLink to="/login" class="hover:text-white transition">My account</NuxtLink></li>
            <li><NuxtLink to="/orders" class="hover:text-white transition">Order Tracking</NuxtLink></li>
            <li><NuxtLink to="/" class="hover:text-white transition">FAQs</NuxtLink></li>
            <li><NuxtLink to="/admin" class="hover:text-[#fcbe00] font-semibold transition">Administrator Portal</NuxtLink></li>
          </ul>
        </div>

        <!-- Col 5: About The Store -->
        <div class="col-span-2 md:col-span-1">
          <h4 class="font-bold text-white uppercase text-xs tracking-wider mb-4 border-b border-gray-700 pb-2">About The Store</h4>
          <p class="text-[11px] leading-relaxed mb-4 text-gray-400">
            Our mission statement is to provide the absolute best customer experience available in the Electronic & Consumer Goods industry without exception.
          </p>

          <!-- 24/7 Hotline Badge -->
          <div class="flex items-center gap-3 p-3 bg-[#1a1d22] rounded-lg border border-gray-800 mb-3">
            <div class="w-10 h-10 rounded-full bg-[#fcbe00] text-gray-950 flex items-center justify-center font-bold flex-shrink-0">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path>
              </svg>
            </div>
            <div>
              <span class="block text-[10px] text-gray-400">Got Question? Call us 24/7</span>
              <strong class="block text-white text-xs font-extrabold tracking-wide">(+100) 123 456 7890</strong>
            </div>
          </div>
          <p class="text-[10px] text-gray-400">Add: Walls Street 68, Manhattan, New York, USA</p>
        </div>
      </div>
    </div>

    <!-- 3. Bottom Category Links & Copyright -->
    <div class="bg-[#1a1d20] text-gray-500 text-[11px] py-6 border-t border-gray-800">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex flex-col items-center space-y-4">
        <!-- Category Keywords Links -->
        <div class="flex flex-wrap justify-center gap-x-3 gap-y-1 text-gray-400">
          <NuxtLink to="/products" class="hover:text-white transition">Online Shopping</NuxtLink>
          <span>/</span>
          <NuxtLink to="/products?flash_sale=true" class="hover:text-white transition">Promotions</NuxtLink>
          <span>/</span>
          <NuxtLink to="/orders" class="hover:text-white transition">My Orders</NuxtLink>
          <span>/</span>
          <NuxtLink to="/" class="hover:text-white transition">Help</NuxtLink>
          <span>/</span>
          <NuxtLink to="/" class="hover:text-white transition">Customer Service</NuxtLink>
          <span>/</span>
          <NuxtLink to="/" class="hover:text-white transition">Support</NuxtLink>
          <span>/</span>
          <NuxtLink to="/products" class="hover:text-white transition">Most Populars</NuxtLink>
          <span>/</span>
          <NuxtLink to="/products" class="hover:text-white transition">New Arrivals</NuxtLink>
          <span>/</span>
          <NuxtLink to="/products" class="hover:text-white transition">Special Products</NuxtLink>
          <span>/</span>
          <NuxtLink to="/products" class="hover:text-white transition">Manufacturers</NuxtLink>
        </div>

        <!-- Payment Icons Row -->
        <div class="flex items-center gap-2">
          <span class="bg-white px-2 py-0.5 rounded text-[10px] font-black text-blue-800">PayPal</span>
          <span class="bg-white px-2 py-0.5 rounded text-[10px] font-black text-blue-900">VISA</span>
          <span class="bg-white px-2 py-0.5 rounded text-[10px] font-black text-red-600">MasterCard</span>
          <span class="bg-white px-2 py-0.5 rounded text-[10px] font-black text-blue-600">Maestro</span>
        </div>

        <!-- Copyright -->
        <p class="text-center text-gray-400">
          Copyright © <strong class="text-[#fcbe00]">DukaMarket</strong>. All Rights Reserved. Built with Golang Gin & Nuxt 3.
        </p>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { useToast } from '~/composables/useToast'

const { showToast } = useToast()
const newsletterEmail = ref('')

const handleSubscribe = () => {
  if (newsletterEmail.value) {
    showToast(`Thank you for subscribing to DukaMarket newsletter!`, 'success')
    newsletterEmail.value = ''
  }
}
</script>
