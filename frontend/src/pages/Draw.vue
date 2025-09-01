<template>
  <div class="p-4 space-y-4">
    <div class="bg-white border-l-4 border-blue-500 shadow p-4 rounded-md">
      <h2 class="text-lg font-semibold text-gray-800 mb-1">
        Dessiner librement
      </h2>
      <p class="text-gray-700">
        Créez librement votre <strong>animation LED</strong> en dessinant en
        temps réel sur l’écran connecté.
      </p>
    </div>

    <div
      class="inline-block rounded-xl border border-slate-200 bg-white/70 backdrop-blur-sm p-4 shadow-sm w-full"
    >
      <!-- Toolbar (card) -->
      <div
        class="mb-6 rounded-lg border border-slate-200 bg-white/80 px-3 py-2 shadow-sm backdrop-blur-sm"
      >
        <LedCanvasControl
          v-model:selectedHex="selectedHex"
          v-model:tool="tool"
          v-model:radius="radius"
          v-model:showGrid="showGrid"
          :onFill="() => canvasRef?.fillAll()"
          :onClear="() => canvasRef?.clearAll()"
        />
      </div>

      <div class="flex justify-center">
        <LedCanvas
          ref="canvasRef"
          :size="size"
          :pixel="pixel"
          :showGrid="showGrid"
          :selectedHex="selectedHex"
          :tool="tool"
          :radius="radius"
          class="inline-block"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import LedCanvas from '@/widgets/LedCanvas.vue'
import { useFrameStore } from '@/stores/useFrameStore'
import { useLuminaxPlayer } from '@/composables/useLuminaxPlayer'
import { SendToLuminaxRouter } from '@wailsjs/go/main/App'
import LedCanvasControl from '@/widgets/LedCanvasControl.vue'

const frameStore = useFrameStore()

const { play, stop } = useLuminaxPlayer({
  frameStore,
  send: payload => SendToLuminaxRouter(payload),
  intervalMs: 1000,
})

// État Canvas
const size = ref(128)
const pixel = ref(1)

// État UI (identique à avant)
const selectedHex = ref('#ff0000')
const showGrid = ref(false)
const tool = ref<'brush' | 'eraser'>('brush')
const radius = ref(1)

// Accès aux méthodes exposées par le canvas
const canvasRef = ref<InstanceType<typeof LedCanvas> | null>(null)

onMounted(() => {
  play()
})

onBeforeUnmount(() => {
  frameStore.setAllBlack()
  const payload = frameStore.getData()
  SendToLuminaxRouter(payload)
  stop()
})
</script>
