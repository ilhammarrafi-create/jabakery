<template>
  <Teleport to="body">
    <div class="fixed top-24 right-4 sm:right-8 z-[9999] flex flex-col gap-3">
      <TransitionGroup
        enter-active-class="transform ease-out duration-300 transition"
        enter-from-class="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-4"
        enter-to-class="translate-y-0 opacity-100 sm:translate-x-0"
        leave-active-class="transition ease-in duration-200"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div 
          v-for="toast in toasts" 
          :key="toast.id" 
          class="max-w-sm w-full bg-white shadow-xl rounded-xl pointer-events-auto border-l-4 overflow-hidden"
          :class="{
            'border-green-500': toast.type === 'success',
            'border-red-500': toast.type === 'error',
            'border-bakery-caramel': toast.type === 'info'
          }"
        >
          <div class="p-4 flex items-start gap-3">
            <div class="flex-shrink-0 text-xl">
              <span v-if="toast.type === 'success'">✅</span>
              <span v-else-if="toast.type === 'error'">❌</span>
              <span v-else>☕</span>
            </div>
            <div class="flex-1 pt-0.5">
              <p class="text-sm font-bold text-gray-800">{{ toast.message }}</p>
            </div>
            <button @click="removeToast(toast.id)" class="text-gray-400 hover:text-gray-600">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
            </button>
          </div>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
const { toast } = useToast()
const { toasts } = useToast()

const removeToast = (id: number) => {
  toasts.value = toasts.value.filter(t => t.id !== id)
}
</script>