<template>
  <div class="p-4 space-y-4">
    <LedColorEditor />

    <!-- <div class="text-sm">
      <h2 class="font-semibold mb-1">Aperçu des couleurs (JSON):</h2>
      <pre
        class="p-3 bg-slate-900 text-slate-100 rounded overflow-auto max-h-64"
        >{{ colors }}
      </pre>
    </div> -->
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import LedColorEditor from '@/widgets/LedColorEditor.vue'
import { useFrameStore } from '@/stores/useFrameStore'

// const frameStore = useFrameStore();

// const colors = computed(() => {
//   return frameStore.data.filter(led => {
//     const c = led.color
//     return !(c[0] === 255 && c[1] === 255 && c[2] === 255)
//   })
// })
</script>
