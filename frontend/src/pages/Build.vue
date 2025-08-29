<template>
  <div class="p-4 space-y-4">
    <div class="bg-white border-l-4 border-blue-500 shadow p-4 rounded-md">
      <h2 class="text-lg font-semibold text-gray-800 mb-1">
        Construire une animation
      </h2>
      <p class="text-gray-700">
        Créez, chargez et éditez votre <strong>animation LED</strong> avant de
        la visualiser.
      </p>
    </div>

    <div
      class="inline-block rounded-xl border border-slate-200 bg-white/70 backdrop-blur-sm p-4 shadow-sm w-full"
    >
      <div
        class="mb-6 rounded-lg border border-slate-200 bg-white/80 px-3 py-2 shadow-sm backdrop-blur-sm space-y-3"
      >
        <!-- Bar d’actions fichier -->
        <LedCanvasFile
          v-model:mode="builderMode"
          @rebuild-layout="canvasRef?.rebuildLayout?.()"
        />
      </div>

      <!-- Toolbar (card) -->
      <div
        v-if="builderMode !== 'select'"
        class="mb-6 rounded-lg border border-slate-200 bg-white/80 px-3 py-2 shadow-sm backdrop-blur-sm space-y-3"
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

      <!-- Canvas -->
      <div v-if="builderMode !== 'select'" class="flex justify-center">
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
import { ref } from 'vue'
import LedCanvas from '@/widgets/LedCanvas.vue'
import LedCanvasControl from '@/widgets/LedCanvasControl.vue'
import LedCanvasFile from '@/widgets/LedCanvasFile.vue'
import { BuilderMode } from '@/types/builderMode'

// Mode builder et fichier courant
const builderMode = ref<BuilderMode>('select')

// Canvas + UI
const size = ref(128)
const pixel = ref(1)
const selectedHex = ref('#ff0000')
const showGrid = ref(false)
const tool = ref<'brush' | 'eraser'>('brush')
const radius = ref(1)

const canvasRef = ref<InstanceType<typeof LedCanvas> | null>(null)
</script>
