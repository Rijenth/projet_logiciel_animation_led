<template>
  <div
    class="fixed inset-0 bg-black bg-opacity-80 text-green-400 text-xs z-50 flex items-center justify-center p-4"
    @click.self="close"
  >
    <div
      class="bg-gray-900 text-green-300 rounded-lg p-4 max-w-4xl w-full max-h-[80vh] overflow-auto shadow-xl border border-green-600"
    >
      <h2 class="text-lg font-bold mb-2">Configuration Store</h2>
      <pre class="whitespace-pre-wrap break-all">{{ store.data }}</pre>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useConfigurationStore } from '@/stores/useConfigurationStore'
import { defineEmits } from 'vue'

const emit = defineEmits(['close'])
const close = () => emit('close')

const store = useConfigurationStore()
</script>
