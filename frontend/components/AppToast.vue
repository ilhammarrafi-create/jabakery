<template>
  <Teleport to="body">
    <div
      style="position: fixed; top: 90px; right: 24px; z-index: 99999; display: flex; flex-direction: column; gap: 12px; pointer-events: none; max-width: calc(100vw - 48px);"
    >
      <TransitionGroup
        enter-active-class="transition-all duration-300 ease-out"
        enter-from-class="translate-x-full opacity-0"
        enter-to-class="translate-x-0 opacity-100"
        leave-active-class="transition-all duration-200 ease-in"
        leave-from-class="translate-x-0 opacity-100"
        leave-to-class="translate-x-full opacity-0"
      >
        <div
          v-for="t in toasts"
          :key="t.id"
          :style="{
            pointerEvents: 'auto',
            background: '#ffffff',
            borderLeft: '5px solid ' + (t.type === 'success' ? '#10b981' : t.type === 'error' ? '#ef4444' : '#C87E1E'),
            borderRadius: '12px',
            padding: '14px 18px',
            boxShadow: '0 10px 30px rgba(0,0,0,0.18)',
            minWidth: '280px',
            maxWidth: '380px',
            display: 'flex',
            alignItems: 'flex-start',
            gap: '12px'
          }"
        >
          <span style="font-size: 22px; line-height: 1;">
            {{ t.type === 'success' ? '✅' : t.type === 'error' ? '❌' : 'ℹ️' }}
          </span>
          <p style="margin: 0; padding-top: 2px; font-size: 14px; font-weight: 600; color: #1f2937; flex: 1; font-family: system-ui, -apple-system, sans-serif; line-height: 1.4;">
            {{ t.message }}
          </p>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
const { toasts } = useToast()
</script>